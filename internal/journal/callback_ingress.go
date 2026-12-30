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
// and writes one receipt in a single checkout transaction. Only ordinary
// capture can defer a tool for its prompt. Receivers must record a missing
// prefix immediately, even if a subsequent prompt might resolve the race.
func (c Checkout) AcceptCallback(ctx context.Context, src event.Source, key string, h Callback) error {
	if !validKey(key) || !validKey(h.Turn) || !src.IsLive() || c.generation == 0 || !c.options.Capture {
		return ErrDenied
	}
	tool := h.Kind == "call.started" || h.Kind == "call.returned" || h.Kind == "permission.denied"
	waitForPrompt := tool && (src == event.Live("codex-cli") || src == event.Live("claude-code")) &&
		!c.options.Handoff && !c.options.Injection && !c.options.Text
	var pinned int64
	return awaitCallback(ctx, func(missing *error) error {
		return c.access(ctx, func(tx *sql.Tx) error {
			s := Session{parent: c, source: src}
			err := s.lookupCallback(ctx, tx, "hook:"+key)
			if errors.Is(err, sql.ErrNoRows) {
				if h.Kind != "turn.started" {
					return ErrDenied
				}
				// Commit any expiry sweep even on a dispatch miss. Decide
				// whether to wait only after a successful commit.
				*missing = ErrDenied
				return nil
			}
			if err != nil {
				return err
			}
			if waitForPrompt {
				// A forgotten session cannot hand an in-flight tool to its replacement.
				if pinned != 0 && pinned != s.id {
					return ErrDenied
				}
				if _, err := s.callbackTurn(ctx, tx, h.Turn); errors.Is(err, sql.ErrNoRows) {
					pinned = s.id
					*missing = errMissingPrefix
					return nil
				} else if err != nil {
					return err
				}
			}
			return s.recordCallback(ctx, tx, h)
		})
	})
}

// Only a successful transaction that found a missing prerequisite can
// request another lookup. Never repeat a receipt or an uncertain commit.
// The original hook context still bounds the entire operation.
func awaitCallback(ctx context.Context, lookup func(missing *error) error) error {
	deadline := time.Now().Add(750 * time.Millisecond)
	for pause := 20 * time.Millisecond; ; pause = min(pause*2, 100*time.Millisecond) {
		var missing error
		err := lookup(&missing)
		if err != nil || missing == nil {
			return err
		}
		if time.Now().Add(pause).After(deadline) {
			return missing
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
			if !time.Now().Before(deadline) {
				return missing
			}
		}
	}
}
