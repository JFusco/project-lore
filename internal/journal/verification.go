package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/project"
)

// Verification is a process-local selection made at the approved base.
// It has no wire representation and cannot be resumed after a crash.
type Verification struct {
	base         Checkout
	check        *repairCheck
	anchor       project.Anchor
	session, id  int64
	rule, before []byte
	q            Condition
}

// PrepareVerification requires an existing exact-file failure in this
// generation. The worker cannot choose either the check or the writer.
func (c Checkout) PrepareVerification(ctx context.Context, session, id int64, q Condition) (Verification, error) {
	if c.generation == 0 || !c.options.Capture || !q.Valid() {
		return Verification{}, ErrDenied
	}
	v := Verification{base: c, session: session, id: id, q: q}
	s := Session{c, event.ClaudeCode(), session}
	err := s.access(ctx, func(tx *sql.Tx) error {
		var call int64
		err := tx.QueryRowContext(ctx, `SELECT x.call,p.rule FROM cases x JOIN proposals p ON p.id=x.proposal
    WHERE x.id=? AND x.session=? AND p.checkout=? AND p.kind='recovery' AND p.version=1
    AND p.client=? AND x.outcome='baseline_failed' AND x.destination IS NULL`, id, session, c.checkout, s.source.Client).Scan(&call, &v.rule)
		if err != nil {
			return available(err)
		}
		if !bytes.HasPrefix(v.rule, q.request(c)) {
			return ErrCheck
		}
		if _, err = s.matchWrite(ctx, tx, call, q.Path); err != nil {
			return err
		}
		head, err := project.Head(ctx, c.root, c.identity)
		if err != nil {
			return err
		}
		key, err := q.key(ctx, c, head)
		if err != nil || !bytes.Equal(key, v.rule) {
			return ErrCheck
		}
		v.before, err = head.File(ctx, q.Path)
		if err != nil || bytes.Equal(v.before, []byte(q.Expected)) {
			return ErrCheck
		}
		v.anchor, err = project.InspectAnchor(ctx, c.root)
		if err != nil {
			return err
		}
		if err = c.checkGrant(ctx, tx); err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return Verification{}, err
	}
	return v, nil
}

// Production is supplied ONLY by the trusted task controller from its own
// commit operation. Never derive this receipt from HEAD, an import, a hook,
// or an agent assertion. A supervised repair also requires its bound edit receipt.
type Production struct {
	Session, Case int64
	Revision      [32]byte
}

func (v Verification) authorize(ctx context.Context, tx *sql.Tx, w Production) (project.Identity, error) {
	c := v.base
	id := c.identity
	id.Revision = w.Revision
	current, err := project.Inspect(ctx, c.root)
	if err != nil || current != id || id == c.identity {
		return project.Identity{}, ErrDenied
	}
	p, err := loadPermission(ctx, tx, c.checkout)
	if err != nil {
		return project.Identity{}, err
	}
	if p.generation != c.generation || p.State != "enabled" || !p.Capture || !bytes.Equal(p.history, v.anchor.History[:]) {
		return project.Identity{}, ErrDenied
	}
	a, err := project.InspectAnchor(ctx, c.root)
	if err != nil {
		return project.Identity{}, ErrDenied
	}
	if !a.Matches(p.marker) {
		if err = suspendEnrollment(ctx, tx, c.checkout, c.generation); err != nil {
			return project.Identity{}, err
		}
		return project.Identity{}, ErrDenied
	}
	if !p.valid(a, c.registry.now()) {
		return project.Identity{}, ErrDenied
	}
	var ok int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM grants g JOIN sessions s ON s.checkout=g.checkout
  JOIN session_grants sg ON sg.session=s.id JOIN cases x ON x.session=s.id JOIN proposals p ON p.id=x.proposal
  WHERE g.checkout=? AND g.project=? AND g.repo=? AND g.root=? AND g.revision=? AND s.revision=g.revision
  AND s.id=? AND sg.generation=? AND x.id=? AND p.checkout=g.checkout AND p.rule=?
  AND x.destination IS NULL AND s.id NOT IN (SELECT id FROM forgotten)`,
		c.checkout, c.project, id.Repository[:], id.Checkout[:], c.identity.Revision[:], v.session, c.generation, v.id, v.rule).Scan(&ok)
	return id, available(err)
}

// Claim the only possible immediate transition in a separate durable
// transaction. A crash anywhere after commit leaves an inconclusive case.
func (v Verification) claim(ctx context.Context, w Production) error {
	c := v.base
	if c.registry == nil || w.Session != v.session || w.Case != v.id || w.Revision == ([32]byte{}) {
		return ErrDenied
	}
	return c.registry.update(ctx, func(tx *sql.Tx) error {
		if _, err := v.authorize(ctx, tx, w); err != nil {
			return err
		}
		var n int
		err := tx.QueryRowContext(ctx, `UPDATE enrollments SET claimed=1 WHERE checkout=? AND generation=? AND claimed=0
    AND EXISTS(SELECT 1 FROM cases WHERE id=? AND outcome='baseline_failed') RETURNING claimed`, c.checkout, c.generation, v.id).Scan(&n)
		if err != nil {
			return available(err)
		}
		_, err = tx.ExecContext(ctx, "UPDATE cases SET outcome='inconclusive' WHERE id=?", v.id)
		return err
	})
}

// Verify returns only a verdict. Ordinary checkout access never advances.
// No second callback, including one after an I/O error, may read a blob.
func (v Verification) Verify(ctx context.Context, w Production) (evidence.Outcome, error) {
	if v.check != nil {
		return evidence.Inconclusive, ErrDenied
	}
	if err := v.claim(ctx, w); err != nil {
		return evidence.Inconclusive, err
	}
	return v.inspect(ctx, w, [32]byte{}, NativeEdit{})
}

func (v Verification) inspect(ctx context.Context, w Production, digest [32]byte, native NativeEdit) (evidence.Outcome, error) {
	c := v.base
	outcome := evidence.Inconclusive
	err := c.registry.update(ctx, func(tx *sql.Tx) error {
		id, err := v.authorize(ctx, tx, w)
		if err != nil {
			return err
		}
		var ok int
		if err = tx.QueryRowContext(ctx, "SELECT 1 FROM cases WHERE id=? AND outcome='inconclusive'", v.id).Scan(&ok); err != nil {
			return available(err)
		}
		child, err := project.InspectAnchor(ctx, c.root)
		if err != nil || !v.anchor.AdvancedOnce(child, c.identity.Revision, w.Revision) {
			return ErrDenied
		}
		head, err := project.Head(ctx, c.root, id)
		if err != nil {
			return err
		}
		if _, err = head.Parent(ctx, c.identity.Revision[:]); err != nil {
			return err
		}
		bound := v.rule
		if v.check != nil {
			bound = v.check.condition
		}
		key, err := v.q.key(ctx, c, head)
		if err != nil || !bytes.Equal(key, bound) {
			return ErrCheck
		}
		after, err := head.File(ctx, v.q.Path)
		if err != nil {
			return err
		}
		if _, err = v.authorize(ctx, tx, w); err != nil {
			return err
		}
		end, err := project.InspectAnchor(ctx, c.root)
		if err != nil || end != child {
			return ErrDenied
		}
		if v.check != nil && sha256.Sum256(after) != digest {
			return ErrCheck
		}
		if v.check != nil && v.check.suite {
			outcome = v.check.layout.Compare(v.before, after)
		} else {
			outcome = evidence.Compare(v.before, after, []byte(v.q.Expected))
		}
		_, err = tx.ExecContext(ctx, "UPDATE cases SET outcome=?,destination=? WHERE id=?", string(outcome), id.Revision[:], v.id)
		if err == nil && v.check != nil && v.check.application != nil && native.ticket == v.check && native.digest == digest {
			return v.check.application.record(ctx, tx, v.id, native, outcome)
		}
		return err
	})
	if err != nil {
		return evidence.Inconclusive, err
	}
	return outcome, nil
}
