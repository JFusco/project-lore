package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

var errIncomplete = errors.New("incomplete session observations")

type Session struct {
	parent Checkout
	source event.Source
	id     int64
}

func (s Session) ID() int64 { return s.id }

func (s Session) scope() event.Scope {
	return event.Scope{Project: s.parent.project, Checkout: s.parent.checkout, Client: s.source.Client, Session: s.id}
}

func (c Checkout) Start(ctx context.Context, src event.Source) (Session, error) {
	if src != event.Fixture() {
		return Session{}, ErrDenied
	}
	s := Session{c, src, alias()}
	err := c.access(ctx, func(tx *sql.Tx) error {
		return s.create(ctx, tx)
	})
	if err != nil {
		return Session{}, err
	}
	return s, nil
}

func (s Session) create(ctx context.Context, tx *sql.Tx) error {
	c := s.parent
	if c.generation != 0 && !c.options.Capture {
		return ErrDenied
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO sessions(id,checkout,revision,client,source,version,created)
    SELECT ?,?,?,?,?,?,? WHERE NOT EXISTS(SELECT 1 FROM forgotten WHERE id=?)`,
		s.id, c.checkout, c.identity.Revision[:], s.source.Client, s.source.Transport, s.source.Version, c.registry.now().UnixMilli(), s.id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrDenied
	}
	if c.generation != 0 {
		_, err = tx.ExecContext(ctx, "INSERT INTO session_grants VALUES (?,?)", s.id, c.generation)
		return err
	}
	return nil
}

func (c Checkout) Resume(ctx context.Context, src event.Source, id int64) (Session, error) {
	s := Session{c, src, id}
	// A linked Desktop exercise has its own binder. A local alias alone
	// must never expose another writer for that exercise.
	if err := s.access(ctx, func(tx *sql.Tx) error {
		if src == event.Live("codex-desktop") {
			return authorized(ctx, tx, "SELECT 1 WHERE NOT EXISTS (SELECT 1 FROM desktop_links WHERE session=?)", []any{id}, func(*sql.Tx) error { return nil })
		}
		return nil
	}); err != nil {
		return Session{}, err
	}
	return s, nil
}

func (s Session) access(ctx context.Context, fn func(*sql.Tx) error) error {
	if !s.source.CanRecord() || s.source.IsLive() && (s.parent.generation == 0 || !s.parent.options.Capture) {
		return ErrDenied
	}
	return s.withGrant(ctx, fn)
}

// withGrant also covers operator probes which have no event producer.
func (s Session) withGrant(ctx context.Context, fn func(*sql.Tx) error) error {
	return s.parent.access(ctx, func(tx *sql.Tx) error {
		return s.withSession(ctx, tx, fn)
	})
}

// withSession requires an active checkout access transaction.
func (s Session) withSession(ctx context.Context, tx *sql.Tx, fn func(*sql.Tx) error) error {
	c := s.parent
	if c.generation != 0 {
		if err := authorized(ctx, tx, "SELECT 1 FROM session_grants WHERE session=? AND generation=?", []any{s.id, c.generation}, func(*sql.Tx) error { return nil }); err != nil {
			return err
		}
	}
	return authorized(ctx, tx, `SELECT 1 FROM sessions WHERE id=? AND checkout=? AND revision=? AND client=? AND source=? AND version=? AND id NOT IN (SELECT id FROM forgotten)`,
		[]any{s.id, c.checkout, c.identity.Revision[:], s.source.Client, s.source.Transport, s.source.Version}, fn)
}

func (s Session) checkObservationSize(ctx context.Context, tx *sql.Tx) error {
	var complete bool
	err := tx.QueryRowContext(ctx, `SELECT
    (SELECT COALESCE(SUM(LENGTH(body)),0) FROM observations WHERE `+predicate+`) = size
    FROM sessions WHERE id=?`, append(args(s.scope()), s.id)...).Scan(&complete)
	if err != nil {
		return err
	}
	if !complete {
		return errIncomplete
	}
	return nil
}

func (s Session) Read(ctx context.Context) ([]event.Entry, error) {
	var entries []event.Entry
	err := s.access(ctx, func(tx *sql.Tx) error {
		if err := s.checkObservationSize(ctx, tx); err != nil {
			return err
		}
		var err error
		entries, err = readEntries(ctx, tx, s.scope())
		return err
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func (s Session) Append(ctx context.Context, line []byte) (bool, error) {
	if s.source != event.Fixture() {
		return false, ErrDenied
	}
	e, err := event.Decode(line)
	if err != nil {
		return false, err
	}
	_, added, err := s.record(ctx, e, streamKeys{}, -1, content.Value{})
	return added, err
}

// record assigns call aliases and receipt time inside the authorized write.
// A watcher that fell behind a concurrent writer must reload the stream.
func (s Session) record(ctx context.Context, e event.Event, keys streamKeys, cursor int64, value content.Value) (event.Entry, bool, error) {
	var saved event.Entry
	err := s.access(ctx, func(tx *sql.Tx) error { return s.recordTx(ctx, tx, e, keys, cursor, value, &saved) })
	if err != nil {
		return event.Entry{}, false, err
	}
	return saved, saved.Event.Seq > 0, nil
}

func (s Session) recordTx(ctx context.Context, tx *sql.Tx, e event.Event, keys streamKeys, cursor int64, value content.Value, saved *event.Entry) error {
	if err := s.checkObservationSize(ctx, tx); err != nil {
		return err
	}
	missingPrefix := false
	if cursor >= 0 {
		var last int64
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(seq),0) FROM observations WHERE "+predicate, args(s.scope())...).Scan(&last); err != nil {
			return err
		}
		if s.source.IsLive() {
			cursor = last
			missingPrefix = e.Seq > last+1
			if !missingPrefix {
				if err := s.advanceTurn(ctx, tx, e, last); err != nil {
					return err
				}
			}
		}
		if cursor != last {
			return ErrGap
		}
	}
	// Validate a live gap candidate with temporary aliases before recording its position.
	readOnlyKeys := e.Seq <= cursor || missingPrefix
	if err := s.resolveKeys(ctx, tx, &e, keys, readOnlyKeys); err != nil {
		return err
	}
	body, err := json.Marshal(e)
	if err != nil {
		return event.ErrInvalid
	}
	if cursor >= 0 {
		if _, err = event.Decode(body); err != nil {
			return err
		}
	}
	if missingPrefix {
		return s.advanceTurn(ctx, tx, e, cursor)
	}
	r := s.parent.registry
	entry := event.Entry{Event: e, ReceivedMS: r.now().UnixMilli()}
	inserted, changed, writeErr := appendObservation(ctx, tx, s.scope(), e.Seq, body, entry.ReceivedMS)
	if !changed {
		return writeErr
	}
	// Never allow an older image to roll back a late result or a conflict.
	if _, err := tx.ExecContext(ctx, "DELETE FROM recovery.snapshot WHERE session=?", s.id); err != nil {
		return err
	}
	delta := 0
	if inserted {
		delta = len(body)
		if e.Kind == "call.started" && e.Op == "write" && s.source == event.ClaudeCode() {
			binding := "bound"
			switch {
			case keys.writeTarget == nil:
				binding = "rejected"
			case keys.writeHardlinked:
				binding = "hardlinked"
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO write_targets(session,call,digest,folded,binding)
					VALUES(?,?,coalesce(?,zeroblob(32)),coalesce(?,zeroblob(32)),?)
					ON CONFLICT(session,call) DO NOTHING`, s.id, e.Call, keys.writeTarget, keys.foldedWrite, binding); err != nil {
				return err
			}
		}
		if err := s.storeValue(ctx, tx, e.Seq, value); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE sessions SET size=size+?,digest=NULL WHERE id=?", delta, s.id); err != nil {
		return err
	}
	if writeErr != nil {
		return writeErr
	}
	*saved = entry
	return trim(ctx, tx, r.limit, s.id)
}
