package journal

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"

	"github.com/JFusco/project-lore/internal/event"
)

// Only local, scope-specific digests reach SQLite. Alias zero identifies
// a stream. Positive aliases identify calls, agents or targets within that stream.
func fingerprint(source event.Source, scope int64, revision []byte, role, native string) []byte {
	h := sha256.New()
	h.Write([]byte(source.Client + "/v1/" + role))
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(scope)))
	h.Write(revision)
	h.Write([]byte(native))
	return h.Sum(nil)
}

func (c Checkout) OpenStream(ctx context.Context, src event.Source, thread string) (Session, error) {
	if !src.IsStream() {
		return Session{}, ErrDenied
	}
	if len(thread) == 0 || len(thread) > 128 {
		return Session{}, event.ErrInvalid
	}
	revision := c.identity.Revision[:]
	if c.generation != 0 {
		if !c.options.Capture {
			return Session{}, ErrDenied
		}
		revision = binary.BigEndian.AppendUint64(revision, uint64(c.generation))
	}
	key := fingerprint(src, c.checkout, revision, "thread", thread)
	s := Session{c, src, 0}
	err := c.access(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "SELECT session FROM stream_keys WHERE alias=0 AND fingerprint=?", key).Scan(&s.id)
		if errors.Is(err, sql.ErrNoRows) {
			s.id = alias()
			if err := s.create(ctx, tx); err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO stream_keys VALUES (?,0,?)", s.id, key)
		}
		if err != nil || src != event.ClaudeCode() {
			return err
		}
		// A repeated native task at another revision is not independent.
		task := fingerprint(src, c.checkout, nil, "task", thread)
		_, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO stream_tasks VALUES (?,?)", s.id, task)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return c.Resume(ctx, s.source, s.id)
}

func (s Session) streamAlias(ctx context.Context, tx *sql.Tx, key []byte, replay bool) (int64, error) {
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
