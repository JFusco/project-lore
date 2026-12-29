package journal

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"

	"github.com/JFusco/project-lore/internal/project"
)

// The manual grant is never an automation permission. An enrollment
// additionally requires an operator-controlled registry outside the worker.
type Options struct {
	Capture       bool `json:"capture"`
	Handoff       bool `json:"handoff"`
	Injection     bool `json:"injection"`
	Text          bool `json:"text"`
	Conversations bool `json:"conversations,omitempty"`
}

type Enrollment struct {
	State string `json:"state"`
	Options
}

type permission struct {
	Enrollment
	generation, expires     int64
	marker, branch, history []byte
}

const enrollmentDDL = `
CREATE TABLE IF NOT EXISTS enrollments(
 checkout INTEGER PRIMARY KEY, generation INTEGER NOT NULL CHECK(generation>0), claimed INTEGER NOT NULL DEFAULT 0,
 marker BLOB NOT NULL, branch BLOB NOT NULL, history BLOB NOT NULL,
 expires INTEGER NOT NULL, state TEXT NOT NULL,
 capture INTEGER NOT NULL,handoff INTEGER NOT NULL,injection INTEGER NOT NULL,retain_text INTEGER NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS session_grants(
 session INTEGER PRIMARY KEY, generation INTEGER NOT NULL
) STRICT;
CREATE TRIGGER IF NOT EXISTS retire_session_grant AFTER DELETE ON sessions BEGIN
 DELETE FROM session_grants WHERE session=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS retire_enrollment AFTER DELETE ON grants BEGIN
 DELETE FROM enrollments WHERE checkout=OLD.checkout;
END;`

func loadPermission(ctx context.Context, tx *sql.Tx, checkout int64) (permission, error) {
	var p permission
	err := tx.QueryRowContext(ctx, `SELECT generation,marker,branch,history,expires,state,capture,handoff,injection,retain_text,
 EXISTS(SELECT 1 FROM conversation_grants cg WHERE cg.checkout=e.checkout AND cg.generation=e.generation)
 FROM enrollments e WHERE checkout=?`, checkout).Scan(&p.generation, &p.marker, &p.branch, &p.history, &p.expires, &p.State, &p.Capture, &p.Handoff, &p.Injection, &p.Text, &p.Conversations)
	if errors.Is(err, sql.ErrNoRows) {
		return permission{}, nil
	}
	return p, err
}

func (p permission) valid(a project.Anchor, now time.Time) bool {
	return p.State == "enabled" && p.generation > 0 && now.UnixMilli() < p.expires && bytes.Equal(a.Branch[:], p.branch)
}

func suspendEnrollment(ctx context.Context, tx *sql.Tx, checkout, generation int64) error {
	_, err := tx.ExecContext(ctx, "UPDATE enrollments SET state='suspended' WHERE checkout=? AND generation=? AND state='enabled'", checkout, generation)
	return err
}

func (c Checkout) checkGrant(ctx context.Context, tx *sql.Tx) error {
	p, err := loadPermission(ctx, tx, c.checkout)
	if err != nil {
		return err
	}
	if p.generation != c.generation || p.generation != 0 && p.Options != c.options {
		return ErrDenied
	}
	if p.generation == 0 {
		return nil
	}
	a, err := project.InspectAnchor(ctx, c.root)
	if err != nil || !p.valid(a, c.registry.now()) || !bytes.Equal(a.History[:], p.history) || !a.Matches(p.marker) {
		if p.State == "enabled" {
			if err = suspendEnrollment(ctx, tx, c.checkout, p.generation); err != nil {
				return err
			}
		}
		return ErrDenied
	}
	return nil
}

// AuthorizeInput rejects an unauthorized import before its first byte or
// receipt. Session creation and each record independently enforce the grant.
func (c Checkout) AuthorizeInput(ctx context.Context, details bool) error {
	if c.generation != 0 && (!c.options.Capture || details && !c.options.Text) {
		return ErrDenied
	}
	return c.access(ctx, func(*sql.Tx) error { return nil })
}

// Enroll runs in the trusted operator process after an explicit decision.
// Never expose this operation through a worker, project file or MCP request.
// A failed installation is inert. A foreign marker is never replaced.
func (r *Registry) Enroll(ctx context.Context, root string, options Options) (Checkout, error) {
	c := Checkout{registry: r, root: root, options: options, generation: alias()}
	var conflict bool
	err := r.update(ctx, func(tx *sql.Tx) error {
		id, err := project.Inspect(ctx, root)
		if err != nil {
			return err
		}
		c.identity = id
		a, err := project.InspectAnchor(ctx, root)
		if err != nil {
			return err
		}
		err = tx.QueryRowContext(ctx, "SELECT checkout FROM grants WHERE repo=? AND root=?", id.Repository[:], id.Checkout[:]).Scan(&c.checkout)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		p, err := loadPermission(ctx, tx, c.checkout)
		if err != nil {
			return err
		}
		if err = c.revalidate(ctx); err != nil {
			return err
		}
		b, err := project.InspectAnchor(ctx, root)
		if err != nil || b != a {
			return project.ErrCheckout
		}
		if p.generation == 0 || p.State == "removed" {
			p.marker = make([]byte, 32)
			rand.Read(p.marker)
			if err = b.Install(p.marker); err != nil {
				return err
			}
		}
		if !b.Matches(p.marker) {
			if p.State != "enabled" {
				return project.ErrMarkerConflict
			}
			// Commit the suspension before reporting the conflict. No grant has changed yet.
			conflict = true
			return suspendEnrollment(ctx, tx, c.checkout, p.generation)
		}
		if _, err = tx.ExecContext(ctx, "PRAGMA user_version=3"); err != nil {
			return err
		}
		if err = c.grant(ctx, tx); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO enrollments
   (checkout,generation,marker,branch,history,expires,state,capture,handoff,injection,retain_text)
   VALUES(?,?,?,?,?,?,'enabled',?,?,?,?)`, c.checkout, c.generation, p.marker, a.Branch[:], a.History[:], r.now().Add(24*time.Hour).UnixMilli(), options.Capture, options.Handoff, options.Injection, options.Text)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM conversation_grants WHERE checkout=?", c.checkout); err != nil {
			return err
		}
		if options.Conversations {
			_, err = tx.ExecContext(ctx, "INSERT INTO conversation_grants VALUES (?,?)", c.checkout, c.generation)
		}
		return err
	})
	if err != nil {
		return Checkout{}, err
	}
	if conflict {
		return Checkout{}, project.ErrMarkerConflict
	}
	return c, nil
}

func (r *Registry) Enrollment(ctx context.Context, root string) (Enrollment, error) {
	var result Enrollment
	err := r.update(ctx, func(tx *sql.Tx) error {
		id, err := project.Inspect(ctx, root)
		if err != nil {
			return err
		}
		var checkout int64
		var base []byte
		err = tx.QueryRowContext(ctx, "SELECT checkout,revision FROM grants WHERE repo=? AND root=?", id.Repository[:], id.Checkout[:]).Scan(&checkout, &base)
		if errors.Is(err, sql.ErrNoRows) {
			result.State = "absent"
			return nil
		}
		if err != nil {
			return err
		}
		p, err := loadPermission(ctx, tx, checkout)
		if err != nil {
			return err
		}
		if p.generation == 0 {
			result.State = "absent"
			return nil
		}
		result.State = p.State
		if p.State != "enabled" {
			return nil
		}
		if !bytes.Equal(base, id.Revision[:]) {
			result.State = "revision-changed"
			return nil
		}
		c := Checkout{registry: r, root: root, checkout: checkout, generation: p.generation, options: p.Options}
		if err = c.checkGrant(ctx, tx); err == ErrDenied {
			result.State = "suspended"
			return nil
		} else if err != nil {
			return err
		}
		result = p.Enrollment
		return nil
	})
	return result, err
}

// Disable commits revocation even when a conflicting file prevents removal.
// Removal keeps the journal and a disabled row. Forgetting purges both.
func (r *Registry) Disable(ctx context.Context, root string, remove bool) error {
	return r.update(ctx, func(tx *sql.Tx) error {
		id, err := project.Inspect(ctx, root)
		if err != nil {
			return err
		}
		var checkout int64
		err = tx.QueryRowContext(ctx, "SELECT checkout FROM grants WHERE repo=? AND root=?", id.Repository[:], id.Checkout[:]).Scan(&checkout)
		if err != nil {
			return available(err)
		}
		p, err := loadPermission(ctx, tx, checkout)
		if err != nil {
			return err
		}
		if p.generation == 0 {
			return ErrDenied
		}
		if p.State == "removed" {
			return nil
		}
		if _, err = tx.ExecContext(ctx, "UPDATE enrollments SET state='paused',generation=? WHERE checkout=?", alias(), checkout); err != nil {
			return err
		}
		if !remove {
			return nil
		}
		a, err := project.InspectAnchor(ctx, root)
		if err != nil || a.Remove(p.marker) != nil {
			return ErrDenied
		}
		_, err = tx.ExecContext(ctx, "UPDATE enrollments SET state='removed',marker=x'' WHERE checkout=?", checkout)
		return err
	})
}

// AuthorizeCapture checks the live producer permission before reading
// input. Every subsequent mutation still validates the same generation.
func (c Checkout) AuthorizeCapture(ctx context.Context, root string, conversations bool) error {
	if root != c.root || c.generation == 0 || !c.options.Capture || conversations && !c.options.Conversations {
		return ErrDenied
	}
	return c.access(ctx, func(*sql.Tx) error { return nil })
}

// finishSelection publishes under the same permission that opened the
// selection savepoint. Keep a late suspension even when work rolls back.
func (c Checkout) finishSelection(ctx context.Context, tx *sql.Tx) error {
	var err error
	if err = c.revalidate(ctx); err != nil {
		return err
	}
	if err = c.checkGrant(ctx, tx); err != nil {
		if err == ErrDenied {
			// Discard the selection and any evictions, then restore only
			// the suspension that was rolled back with them.
			if _, e := tx.ExecContext(ctx, "ROLLBACK TO selection"); e != nil {
				return e
			}
			if e := suspendEnrollment(ctx, tx, c.checkout, c.generation); e != nil {
				return e
			}
		}
		return err
	}
	if _, err = tx.ExecContext(ctx, "RELEASE selection"); err != nil {
		return err
	}
	return ctx.Err()
}
