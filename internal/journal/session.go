package journal

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/JFusco/project-lore/internal/event"
)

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
	if !src.CanRecord() {
		return Session{}, ErrDenied
	}
	s := Session{c, src, alias()}
	err := c.access(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO sessions(id,checkout,revision,client,source,version,created)
    SELECT ?,?,?,?,?,?,? WHERE NOT EXISTS(SELECT 1 FROM forgotten WHERE id=?)`,
			s.id, c.checkout, c.identity.Revision[:], src.Client, src.Transport, src.Version, c.registry.now().UnixMilli(), s.id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return ErrDenied
		}
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	return s, nil
}

func (c Checkout) Resume(ctx context.Context, src event.Source, id int64) (Session, error) {
	s := Session{c, src, id}
	if err := s.access(ctx, func(*sql.Tx) error { return nil }); err != nil {
		return Session{}, err
	}
	return s, nil
}

func (s Session) access(ctx context.Context, fn func(*sql.Tx) error) error {
	if !s.source.CanRecord() {
		return ErrDenied
	}
	c := s.parent
	return c.access(ctx, func(tx *sql.Tx) error {
		return authorized(ctx, tx, `SELECT 1 FROM sessions WHERE id=? AND checkout=? AND revision=? AND client=? AND source=? AND version=? AND id NOT IN (SELECT id FROM forgotten)`,
			[]any{s.id, c.checkout, c.identity.Revision[:], s.source.Client, s.source.Transport, s.source.Version}, fn)
	})
}

func (s Session) Read(ctx context.Context) ([]event.Entry, error) {
	var entries []event.Entry
	err := s.access(ctx, func(tx *sql.Tx) error {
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
	e, err := event.Decode(line)
	if err != nil {
		return false, err
	}
	body, err := json.Marshal(e)
	if err != nil {
		return false, event.ErrInvalid
	}
	added := false
	err = s.access(ctx, func(tx *sql.Tx) error {
		r := s.parent.registry
		inserted, writeErr := appendObservation(ctx, tx, s.scope(), e.Seq, body, r.now().UnixMilli())
		if !inserted && writeErr != ErrConflict {
			return writeErr
		}
		// Never allow an older image to roll back a late result or a conflict.
		if _, err := tx.ExecContext(ctx, "DELETE FROM recovery.snapshot WHERE session=?", s.id); err != nil {
			return err
		}
		delta := 0
		if inserted {
			delta = len(body)
		}
		if _, err := tx.ExecContext(ctx, "UPDATE sessions SET size=size+?,digest=NULL WHERE id=?", delta, s.id); err != nil {
			return err
		}
		if writeErr != nil {
			return writeErr
		}
		added = true
		return trim(ctx, tx, r.limit, s.id)
	})
	return added && err == nil, err
}
