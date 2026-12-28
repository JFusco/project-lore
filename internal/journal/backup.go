package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/JFusco/project-lore/internal/event"
)

var ErrSnapshot = errors.New("no current recovery image")

// A queued export is only a reference. No outside delivery is enabled.
func (s Session) QueueExport(ctx context.Context) error {
	if s.source.IsLive() {
		return ErrDenied
	}
	return s.access(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO export_queue VALUES (?)", s.id)
		return err
	})
}

func digest(rows []event.Entry) ([]byte, error) {
	h := sha256.New()
	enc := json.NewEncoder(h)
	for _, row := range rows {
		if err := enc.Encode(row); err != nil {
			return nil, err
		}
	}
	return h.Sum(nil), nil
}

// Backup saves a private per-session image. The digest stays with the grant,
// outside the image, so replacing the recovery file cannot supply authority.
func (s Session) Backup(ctx context.Context) error {
	if s.source.IsLive() {
		return ErrDenied
	}
	return s.access(ctx, func(tx *sql.Tx) error {
		if err := s.checkObservationSize(ctx, tx); err != nil {
			return err
		}
		rows, err := readEntries(ctx, tx, s.scope())
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrSnapshot
		}
		sum, err := digest(rows)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM recovery.snapshot WHERE session=?", s.id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery.snapshot SELECT session,seq,received_ms,body,conflict FROM observations WHERE `+predicate, args(s.scope())...); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE sessions SET digest=? WHERE id=?", sum, s.id)
		return err
	})
}

// Restore replaces only matching, authorized observations. Read back through
// the normal schema and cursor checks before committing the replacement.
func (s Session) Restore(ctx context.Context) error {
	if s.source.IsLive() {
		return ErrDenied
	}
	return s.access(ctx, func(tx *sql.Tx) error {
		var want []byte
		if err := tx.QueryRowContext(ctx, "SELECT digest FROM sessions WHERE id=?", s.id).Scan(&want); err != nil {
			return err
		}
		if want == nil {
			return ErrSnapshot
		}
		params := args(s.scope())
		if _, err := tx.ExecContext(ctx, "DELETE FROM observations WHERE "+predicate, params...); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO observations SELECT ?,?,?,session,seq,received_ms,body,conflict FROM recovery.snapshot WHERE session=?`, params...); err != nil {
			return err
		}
		rows, err := readEntries(ctx, tx, s.scope())
		if err != nil {
			return err
		}
		got, err := digest(rows)
		if err != nil || !bytes.Equal(got, want) {
			return ErrSnapshot
		}
		return nil
	})
}
