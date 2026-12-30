package journal

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/JFusco/project-lore/internal/project"
)

const maxAge = 30 * 24 * time.Hour

var ErrExpired = errors.New("session expired")

// Sweep before access, including on a denied lookup. A disputed position and
// an eviction are durable outcomes even though their callers receive errors.
func (r *Registry) update(ctx context.Context, fn func(*sql.Tx) error) error {
	write, err := r.begin(ctx)
	if err != nil {
		return err
	}
	defer write.release()
	tx := write.tx
	defer tx.Rollback()
	now := r.now()
	if _, err := tx.ExecContext(ctx, "DELETE FROM checkpoints WHERE expires<=?", now.UnixMilli()); err != nil {
		return err
	}
	// An expired offer can retain a binding only for a stale warning to its
	// accepted receiver for the lifetime of its grant. The next checkpoint
	// may arrive later. Delivery still requires a current authorized snapshot.
	if _, err := tx.ExecContext(ctx, `UPDATE handoff_launches AS l SET binding=NULL,receiver=NULL,delivered=''
 WHERE l.binding IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM checkpoints WHERE task=l.task AND generation=l.generation)
 AND NOT (l.decided=1 AND EXISTS(
   SELECT 1 FROM attempts a JOIN sessions s ON s.id=a.session JOIN session_grants g ON g.session=s.id
   JOIN enrollments e ON e.checkout=s.checkout AND e.generation=g.generation
   WHERE a.session=l.session AND a.task=l.task AND a.dispatch=l.receiver AND a.declined=0 AND a.disputed=0
   AND e.state='enabled' AND e.capture=1 AND e.handoff=1 AND e.expires>?))`, now.UnixMilli()); err != nil {
		return err
	}
	cutoff := now.Add(-maxAge).UnixMilli()
	if _, err := tx.ExecContext(ctx, "DELETE FROM seed_jobs WHERE created<=?", cutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM expired_lessons WHERE expired<=?", cutoff); err != nil {
		return err
	}
	// Only age expiry leaves a short-lived explanation. Never tombstone
	// an operator's explicit forget with a new reference to their content.
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO expired_lessons(id,checkout,expired)
		SELECT l.id,p.checkout,? FROM sessions s JOIN cases c ON c.session=s.id
		JOIN lesson_sources src ON src.evidence=c.id JOIN lessons l ON l.id=src.lesson
		JOIN proposals p ON p.id=l.proposal WHERE s.created<=? AND l.state='approved'`, now.UnixMilli(), cutoff); err != nil {
		return err
	}
	if err := retire(ctx, tx, "created<=?", cutoff); err != nil {
		return err
	}
	err = fn(tx)
	if err != nil && err != ErrDenied && err != ErrConflict && err != ErrExpired && err != errMissingPrefix {
		return err
	}
	if commitErr := tx.Commit(); commitErr != nil {
		// The driver never sees Commit if database/sql already rolled back.
		if ctxErr := ctx.Err(); write.bounded && commitErr == sql.ErrTxDone && ctxErr != nil {
			return ctxErr
		}
		return commitErr
	}
	return err
}

// Only internal, constant predicates are used. Tombstones contain no data
// besides random session aliases and never enter recovery images.
func retire(ctx context.Context, tx *sql.Tx, where string, value int64) error {
	result, err := tx.ExecContext(ctx, "INSERT INTO forgotten SELECT id FROM sessions WHERE "+where, value)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	for _, table := range []string{"observations WHERE session", "recovery.snapshot WHERE session", "export_queue WHERE id", "sessions WHERE id"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" IN (SELECT id FROM sessions WHERE "+where+")", value); err != nil {
			return err
		}
	}
	return nil
}

// Forget revokes just this physical checkout, including its previous revisions.
// A new HEAD must not prevent an operator from deleting old observations.
func (r *Registry) Forget(ctx context.Context, root string) error {
	return r.update(ctx, func(tx *sql.Tx) error {
		id, err := project.Inspect(ctx, root)
		if err != nil {
			return err
		}
		var checkout int64
		err = tx.QueryRowContext(ctx, "SELECT checkout FROM grants WHERE repo=? AND root=?", id.Repository[:], id.Checkout[:]).Scan(&checkout)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		p, err := loadPermission(ctx, tx, checkout)
		if err != nil {
			return err
		}
		if p.generation != 0 && p.State != "removed" {
			if a, inspectErr := project.InspectAnchor(ctx, root); inspectErr == nil {
				_ = a.Remove(p.marker)
			}
		}
		if err := retire(ctx, tx, "checkout=?", checkout); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM grants WHERE checkout=?", checkout)
		return err
	})
}

func (s Session) Forget(ctx context.Context) error {
	return s.access(ctx, func(tx *sql.Tx) error { return retire(ctx, tx, "id=?", s.id) })
}

// Expire whole sessions, oldest first, so a retained cursor never loses its prefix.
func trim(ctx context.Context, tx *sql.Tx, limit, current int64) error {
	expired := false
	for {
		var excess int64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(sum(size),0)
       +(SELECT COALESCE(sum(length(body)),0) FROM display_values)
       +(SELECT coalesce(sum(length(context)+coalesce(length(request),0)+coalesce(length(reply),0)),0) FROM exchanges)
       +(SELECT COALESCE(sum(length(CAST(summary||reason||objection AS BLOB))),0) FROM proposals)
       +(SELECT count(*)*160 FROM repair_checks)
       +(SELECT count(*)*256 FROM first_requests)
       +(SELECT count(*)*64 FROM applications)
       +(SELECT count(*)*16 FROM receiver_gaps)
       +(SELECT count(*)*128 FROM desktop_links)
       +(SELECT COALESCE(sum(length(CAST(value AS BLOB))),0) FROM lessons)
       -? FROM sessions`, limit).Scan(&excess); err != nil {
			return err
		}
		if excess <= 0 {
			break
		}
		var id int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM sessions s WHERE size>0
    OR EXISTS(SELECT 1 FROM first_requests WHERE session=s.id)
    OR EXISTS(SELECT 1 FROM desktop_links WHERE session=s.id)
    OR EXISTS(SELECT 1 FROM cases x JOIN repair_checks r ON r.evidence=x.id WHERE x.session=s.id)
    ORDER BY created,id LIMIT 1`).Scan(&id); err != nil {
			return err
		}
		if err := retire(ctx, tx, "id=?", id); err != nil {
			return err
		}
		expired = expired || id == current
	}
	if expired {
		return ErrExpired
	}
	return nil
}
