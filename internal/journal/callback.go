package journal

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"strconv"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

// CallbackBinding pins the command to an enrollment generation and client.
// This is a stale-delivery guard, never proof of a human caller.
func (c Checkout) CallbackBinding(ctx context.Context, root string, src event.Source) (string, error) {
	if src != event.Live("codex-cli") && src != event.Live("claude-code") {
		return "", ErrDenied
	}
	if err := c.AuthorizeCapture(ctx, root, false); err != nil {
		return "", err
	}
	return hex.EncodeToString(c.rule("callback-v1", src.Client, strconv.FormatInt(c.generation, 10))), nil
}

// OpenCallback stages only a fresh session start. A late or resumed
// callback cannot allocate a replacement for a forgotten session.
func (c Checkout) OpenCallback(ctx context.Context, src event.Source, key string, start bool) (Session, error) {
	if !validKey(key) || !src.IsLive() || c.generation == 0 || !c.options.Capture {
		return Session{}, ErrDenied
	}
	dispatch := "hook:" + key
	if start {
		return c.reserveAttempt(ctx, src, dispatch, reservation{callbackStart: true})
	}
	s := Session{parent: c, source: src}
	err := c.access(ctx, func(tx *sql.Tx) error {
		return available(s.lookupCallback(ctx, tx, dispatch))
	})
	if err != nil {
		return Session{}, err
	}
	return s, nil
}

// Callback carries an ephemeral native identity and only the selected
// display field. The caller cannot choose sequence, owner or local aliases.
type Callback struct {
	Turn, Kind, Op, Result string
	Ref                    LiveRef
	Model, Text            string
}

// RecordCallback allocates a contiguous position and stores its optional
// exchange in the same transaction. Replays compare at the original seq.
func (s Session) RecordCallback(ctx context.Context, h Callback) error {
	if !s.source.IsLive() || !validKey(h.Turn) {
		return ErrDenied
	}
	return s.access(ctx, func(tx *sql.Tx) error {
		return s.recordCallback(ctx, tx, h)
	})
}

func (s Session) recordCallback(ctx context.Context, tx *sql.Tx, h Callback) error {
	e, err := s.position(ctx, tx, h)
	if err != nil {
		return err
	}
	keys, err := s.liveKeys(e, h.Ref)
	if err != nil {
		return err
	}
	var added event.Entry
	if err = s.recordTx(ctx, tx, e, keys, 0, content.Value{}, &added); err != nil {
		return err
	}
	// One optional exchange per callback turn. Its display limit must
	// never roll back an observation or block subsequent tool receipts.
	if e.Turn > maxExchanges {
		return nil
	}
	d := Dispatch{Client: s.source.Client, Workflow: "conversation", Role: "assistant", Stage: "conversation", Origin: "unknown"}
	switch h.Kind {
	case "turn.started":
		return s.recordMessage(ctx, tx, e.Turn, "main", d, "request", "prompt", h.Model, h.Text)
	case "turn.completed":
		return s.recordMessage(ctx, tx, e.Turn, "main", d, "reply", "answer", h.Model, h.Text)
	}
	return nil
}

func (s Session) callbackKey(turn, kind, agent, item string) []byte {
	return s.parent.rule("callback-position-v1", strconv.FormatInt(s.id, 10), turn, kind, agent, item)
}

func (s Session) callbackTurn(ctx context.Context, tx *sql.Tx, turn string) (int64, error) {
	var owner int64
	err := tx.QueryRowContext(ctx, "SELECT turn FROM callback_positions WHERE session=? AND identifier=?",
		s.id, s.callbackKey(turn, "turn.started", "", "")).Scan(&owner)
	return owner, err
}

func (s Session) position(ctx context.Context, tx *sql.Tx, h Callback) (event.Event, error) {
	e := event.Event{Version: 1, Kind: h.Kind, Op: h.Op, Result: h.Result}
	switch h.Kind {
	case "turn.started", "turn.completed", "turn.interrupted", "turn.failed":
		if h.Ref != (LiveRef{}) {
			return e, event.ErrInvalid
		}
	case "call.started", "call.returned", "permission.denied":
		if !validKey(h.Ref.Item) {
			return e, event.ErrInvalid
		}
	default:
		return e, event.ErrInvalid
	}
	current, err := s.recordingTurn(ctx, tx)
	if err != nil {
		return e, err
	}
	key := func(kind, agent, item string) []byte {
		return s.callbackKey(h.Turn, kind, agent, item)
	}
	identifier := key(h.Kind, h.Ref.Agent, h.Ref.Item)
	err = tx.QueryRowContext(ctx, `SELECT seq,turn FROM callback_positions WHERE session=? AND identifier=?`, s.id, identifier).Scan(&e.Seq, &e.Turn)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return e, err
	}
	replay := err == nil
	if !replay {
		var next, high int64
		err := tx.QueryRowContext(ctx, `SELECT
 (SELECT coalesce(max(seq),0)+1 FROM observations WHERE `+predicate+`),
 coalesce((SELECT a.high FROM attempts a JOIN first_requests f ON f.session=a.session WHERE a.session=?),0)`,
			append(args(s.scope()), s.id)...).Scan(&next, &high)
		if err != nil {
			return e, err
		}
		// Only numbered receipts can fill this prefix. Keep the gap reconcilable.
		if next <= high {
			return e, s.missingCallback(ctx, tx)
		}
		e.Seq = next
	}
	var owner int64
	if h.Kind != "turn.started" {
		owner, err = s.callbackTurn(ctx, tx, h.Turn)
		if errors.Is(err, sql.ErrNoRows) {
			return e, s.missingCallback(ctx, tx)
		}
		if err != nil {
			return e, err
		}
		if h.Ref.Item != "" && h.Kind != "call.started" {
			e.Owner = owner
		}
	}
	if replay {
		return e, nil
	}
	e.Turn = owner
	if h.Kind == "turn.started" {
		e.Turn = current + 1
	}
	if e.Owner != 0 {
		e.Turn = current
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO callback_positions VALUES(?,?,?,?)", s.id, identifier, e.Seq, e.Turn)
	return e, err
}

// A refused callback has no sequence that a numbered replay can restore.
// Keep one marker per receiver without advancing its cursor.
func (s Session) missingCallback(ctx context.Context, tx *sql.Tx) error {
	inserted, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO receiver_gaps(session)
 SELECT session FROM first_requests WHERE session=?`, s.id)
	if err != nil {
		return err
	}
	if n, err := inserted.RowsAffected(); err != nil {
		return err
	} else if n != 0 {
		if err := trim(ctx, tx, s.parent.registry.limit, s.id); err != nil {
			return err
		}
	}
	if s.parent.handoffEnabled() {
		if _, err = tx.ExecContext(ctx, "UPDATE handoff_heads SET dirty=1 WHERE task=(SELECT task FROM attempts WHERE session=?)", s.id); err != nil {
			return err
		}
	}
	return errMissingPrefix
}
