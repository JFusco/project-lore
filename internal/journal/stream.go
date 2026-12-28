package journal

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

// Only local, scope-specific digests reach SQLite. Alias zero identifies
// a stream. Positive aliases identify commands within that stream.
func fingerprint(scope int64, revision []byte, native string) []byte {
	h := sha256.New()
	if revision == nil {
		h.Write([]byte("codex-cli/v1/command"))
	} else {
		h.Write([]byte("codex-cli/v1/thread"))
	}
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(scope)))
	h.Write(revision)
	h.Write([]byte(native))
	return h.Sum(nil)
}

func (c Checkout) CodexStream(ctx context.Context, thread string) (Session, error) {
	if len(thread) == 0 || len(thread) > 128 {
		return Session{}, event.ErrInvalid
	}
	key := fingerprint(c.checkout, c.identity.Revision[:], thread)
	s := Session{c, event.CodexCLI(), 0}
	err := c.access(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "SELECT session FROM stream_keys WHERE alias=0 AND fingerprint=?", key).Scan(&s.id)
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		s.id = alias()
		if err := s.create(ctx, tx); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO stream_keys VALUES (?,0,?)", s.id, key)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return c.Resume(ctx, s.source, s.id)
}

func (s Session) callAlias(ctx context.Context, tx *sql.Tx, key []byte, replay bool) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT alias FROM stream_keys WHERE session=? AND fingerprint=? AND alias>0", s.id, key).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	// Never create more aliases by resubmitting a disputed position.
	// An unseen key cannot match any alias already assigned in this stream.
	if replay {
		err = tx.QueryRowContext(ctx, "SELECT MAX(alias)+1 FROM stream_keys WHERE session=?", s.id).Scan(&id)
		return id, err
	}
	err = tx.QueryRowContext(ctx, "INSERT INTO stream_keys SELECT ?,MAX(alias)+1,? FROM stream_keys WHERE session=? RETURNING alias", s.id, key, s.id).Scan(&id)
	return id, err
}

// RecordCodex takes a projected event, never a raw JSON record. The item
// identifier is used only to resolve a private alias on command events.
func (s Session) RecordCodex(ctx context.Context, e event.Event, item string, cursor int64, value content.Value) (event.Entry, bool, error) {
	if s.source != event.CodexCLI() || cursor < 0 || e.Turn != 1 || e.Call != 0 || len(item) > 128 {
		return event.Entry{}, false, ErrDenied
	}
	var key []byte
	switch e.Kind {
	case "call.started", "call.returned", "process.exited":
		if item == "" || (e.Kind == "call.started" && e.Op != "shell") {
			return event.Entry{}, false, event.ErrInvalid
		}
		key = fingerprint(s.id, nil, item)
	case "turn.started", "turn.completed", "turn.failed", "gap", "stream.lost", "wrapper.started", "wrapper.returned":
		if item != "" {
			return event.Entry{}, false, event.ErrInvalid
		}
	default:
		return event.Entry{}, false, event.ErrInvalid
	}
	return s.record(ctx, e, key, cursor, value)
}
