package journal

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func (s *Session) lookupCallback(ctx context.Context, tx *sql.Tx, dispatch string) error {
	c := s.parent
	err := tx.QueryRowContext(ctx, "SELECT session FROM attempts WHERE dispatch=?", c.dispatchKey(s.source, dispatch)).Scan(&s.id)
	if err != nil {
		return err
	}
	return s.withSession(ctx, tx, func(*sql.Tx) error { return nil })
}

// AcceptCallback resolves the native identity, validates the session grant
// and writes one receipt in a single checkout transaction. A submit can
// arrive while SessionStart is still in flight. Wait outside the writer
// lock and only before any receipt mutation. Never create a session here.
func (c Checkout) AcceptCallback(ctx context.Context, src event.Source, key string, h Callback) error {
	if !validKey(key) || !validKey(h.Turn) || !src.IsLive() || c.generation == 0 || !c.options.Capture {
		return ErrDenied
	}
	s := Session{parent: c, source: src}
	return awaitStartup(ctx, h.Kind == "turn.started", func(missing *bool) error {
		return c.access(ctx, func(tx *sql.Tx) error {
			err := s.lookupCallback(ctx, tx, "hook:"+key)
			if errors.Is(err, sql.ErrNoRows) {
				// Commit any expiry sweep even on a dispatch miss. Decide
				// whether to wait only after a successful commit.
				*missing = true
				return nil
			}
			if err != nil {
				return err
			}
			return s.recordCallback(ctx, tx, h)
		})
	})
}

// Retry only the lookup of a missing startup. No receipt was written.
// Return immediately on denial, a commit failure or an uncertain outcome.
func awaitStartup(ctx context.Context, submit bool, lookup func(*bool) error) error {
	deadline := time.Now().Add(750 * time.Millisecond)
	for pause := 20 * time.Millisecond; ; pause = min(pause*2, 100*time.Millisecond) {
		var missing bool
		err := lookup(&missing)
		if err != nil || !missing {
			return err
		}
		if !submit || time.Now().Add(pause).After(deadline) {
			return ErrDenied
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}
	}
}
