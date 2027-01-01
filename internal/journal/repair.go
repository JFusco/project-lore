package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"path/filepath"
	"sync/atomic"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/project"
)

const (
	ExactFile  = "exact-v1"
	JSONLayout = "json-layout-v1"
)

// RepairPlan belongs to a trusted controller. Task is the original work ID
// across attempts and client switches. Never derive it from a response.
type RepairPlan struct {
	Client, Task, Check string
	Condition           Condition
	// Only a new, isolated task with no advice can supply independent support.
	Origin string
}

// Repair is bound before dispatch. It cannot be reconstituted from SQLite.
type Repair struct {
	v    Verification
	plan RepairPlan
}

func (r Repair) Session() int64 { return r.v.session }
func (r Repair) Case() int64    { return r.v.id }

// Edit is a trusted writer receipt, never accepted from a model, import,
// callback, command line or review. Bind the bytes before publishing the
// writer's own commit. The writer must have exclusive control of the target.
type Edit struct {
	Production
	Client, Task, Target string
	Digest               [32]byte
	Settled              bool
	Native               NativeEdit
}

// NativeEdit is a process-local witness bound to one ticket and edit digest.
// Only the native stream validator can issue it.
type NativeEdit struct {
	ticket             *repairCheck
	digest             [32]byte
	operations         []string
	relative, absolute []byte
}

// WitnessEdit checks the launched writer's stream before publication.
func (r Repair) WitnessEdit(raw []byte, root string, digest [32]byte) (NativeEdit, error) {
	var proof NativeEdit
	if r.v.check == nil || !r.v.check.launched.Load() || !filepath.IsAbs(root) ||
		digest == ([32]byte{}) {
		return NativeEdit{}, ErrCheck
	}
	if d := r.v.check.desktop; d != nil {
		if !d.witness(raw, filepath.Join(root, r.plan.Condition.Path)) {
			return NativeEdit{}, ErrCheck
		}
		proof.operations = []string{"write"}
	} else if !proof.witness(r.plan.Client, raw, root, r.plan.Condition.Path, r.acceptsSession) {
		return NativeEdit{}, ErrCheck
	}
	proof.ticket, proof.digest = r.v.check, digest
	if a := r.v.check.application; a != nil {
		s := a.receiver
		key := func(path string) []byte {
			return fingerprint(s.source, s.id, nil, "live-target:", path)
		}
		proof.relative = key(r.plan.Condition.Path)
		proof.absolute = key(filepath.Join(root, r.plan.Condition.Path))
	}
	return proof, nil
}

// BeginLaunch admits a single supervised writer across all copies of a
// prepared ticket. The plan is a value copy of the original selection.
func (r Repair) BeginLaunch(ctx context.Context) (RepairPlan, error) {
	if r.v.check == nil || r.v.check.launchAttempted.Swap(true) {
		return RepairPlan{}, ErrDenied
	}
	if err := r.Ready(ctx, sha256.Sum256(r.v.before)); err != nil {
		return RepairPlan{}, err
	}
	r.v.check.launched.Store(true)
	return r.plan, nil
}

// acceptsSession binds measured edits to the native session which
// actually received the lesson. Ordinary repairs have no prior receiver.
func (r Repair) acceptsSession(id string) bool {
	if id == "" || r.v.check == nil {
		return false
	}
	a := r.v.check.application
	return a == nil || sha256.Sum256([]byte(id)) == a.native
}

type repairCheck struct {
	desktop         *DesktopTurn
	launchAttempted atomic.Bool
	launched        atomic.Bool
	condition       []byte
	layout          evidence.Layout
	suite           bool
	application     *applicationPlan
}

func (p RepairPlan) valid() bool {
	q := p.Condition
	if (p.Client != "codex-cli" && p.Client != "claude-code") || !validKey(p.Task) || !q.Valid() || !utf8.ValidString(q.Expected) {
		return false
	}
	switch p.Origin {
	case "independent", "handoff", "exposed", "unknown":
	default:
		return false
	}
	return p.Check == ExactFile || p.Check == JSONLayout && q.Expected == ""
}

// PrepareRepair freezes a failing observation and its prerequisites before
// allowing a writer to run. The proof and the group have different keys:
// the proof always binds a literal target, even for a cross-file suite.
func (c Checkout) PrepareRepair(ctx context.Context, p RepairPlan) (Repair, error) {
	return c.prepareRepair(ctx, p, nil, nil)
}

func (c Checkout) prepareRepair(ctx context.Context, p RepairPlan, a *applicationPlan, desktop *DesktopTurn) (Repair, error) {
	if desktop != nil {
		if !desktop.valid(c, p, a) {
			return Repair{}, ErrDenied
		}
	} else if !p.valid() {
		return Repair{}, ErrDenied
	}
	if c.generation == 0 || !c.options.Capture {
		return Repair{}, ErrDenied
	}
	q := p.Condition
	check := &repairCheck{desktop: desktop, suite: p.Check == JSONLayout}
	v := Verification{base: c, session: alias(), q: q, check: check}
	err := c.access(ctx, func(tx *sql.Tx) error {
		var available int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM enrollments WHERE checkout=? AND generation=? AND claimed=0", c.checkout, c.generation).Scan(&available); err != nil {
			return ErrDenied
		}
		head, err := project.Head(ctx, c.root, c.identity)
		if err != nil {
			return err
		}
		v.anchor, err = project.InspectAnchor(ctx, c.root)
		if err != nil {
			return err
		}
		check.condition, err = q.key(ctx, c, head)
		if err != nil {
			return err
		}
		v.before, err = head.File(ctx, q.Path)
		if err != nil {
			return err
		}
		// Exact checks retain the full target, goal and expected bytes. Layout
		// has one immutable inventory and ignores human labels and filenames.
		v.rule = c.supervisedRule(q, check.condition, check.suite)
		summary, reason := q.Goal, "The committed file differed from the expected content before the edit."
		if check.suite {
			var failed bool
			check.layout, failed = evidence.FailedLayout(v.before)
			if !failed {
				return ErrCheck
			}
			summary, reason = "Keep JSON formatting consistent", "The original JSON failed the layout suite. The check compares the data tokens, two-space indentation and final newline."
		} else if bytes.Equal(v.before, []byte(q.Expected)) {
			return ErrCheck
		}
		// Grant denials commit so that suspension survives. Check again
		// after Git I/O, before inserting evidence or evicting older sessions.
		if err = c.checkGrant(ctx, tx); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "SAVEPOINT selection"); err != nil {
			return err
		}
		s := Session{c, event.Source{Client: p.Client, Transport: "repair", Version: 1}, v.session}
		if err = s.create(ctx, tx); err != nil {
			return err
		}
		group, err := c.propose(ctx, tx, "supervised", "recovery", summary, reason, v.rule)
		if err != nil {
			return err
		}
		v.id, err = addCase(ctx, tx, group, v.session, 0, 0, "baseline_failed")
		if err != nil {
			return err
		}
		before := sha256.Sum256(v.before)
		// Remember overlap before trim can retire the first recovery. The
		// flag dies with this receipt and retains no link to an older session.
		_, err = tx.ExecContext(ctx, `INSERT INTO repair_checks(evidence,kind,task,target,initial,origin,prior_recovery)
   SELECT ?,?,?,?,?,?,EXISTS(SELECT 1 FROM cases x JOIN repair_checks r ON r.evidence=x.id
   WHERE x.proposal=? AND r.target=?4 AND r.initial=?5 AND x.outcome='verified_recovery')`,
			v.id, p.Check, c.rule("repair-task-v1", p.Task), c.rule("repair-target-v1", q.Path), before[:], p.Origin, group)
		if err != nil {
			return err
		}
		if a != nil {
			check.application = a
			if err = a.bind(ctx, tx, v, group); err != nil {
				return err
			}
		}
		trimErr := trim(ctx, tx, c.registry.limit, v.session)
		if trimErr != nil && trimErr != ErrExpired {
			return trimErr
		}
		if err = c.finishSelection(ctx, tx); err != nil {
			return err
		}
		if a != nil && trimErr == nil {
			var retained int
			if err = tx.QueryRowContext(ctx, "SELECT 1 FROM applications u JOIN lessons l ON l.id=u.lesson WHERE u.evidence=? AND l.state='approved'", v.id).Scan(&retained); err != nil {
				return ErrReview
			}
		}
		return trimErr
	})
	if err != nil {
		return Repair{}, err
	}
	return Repair{v, p}, nil
}

// Verify spends even a failed direct-child check. A wrong or unsettled
// writer cannot trigger a blob read. No result can be repaired by replay.
func (r Repair) Verify(ctx context.Context, w Edit) (evidence.Outcome, error) {
	v := r.v
	if err := v.claim(ctx, w.Production); err != nil {
		return evidence.Inconclusive, err
	}
	if !w.Settled || w.Client != r.plan.Client || w.Task != r.plan.Task || w.Target != v.q.Path || w.Digest == ([32]byte{}) {
		return evidence.Inconclusive, ErrCheck
	}
	if v.check.desktop != nil && (w.Native.ticket != v.check || w.Native.digest != w.Digest) {
		return evidence.Inconclusive, ErrCheck
	}
	return v.inspect(ctx, w.Production, w.Digest, w.Native)
}

// Inconclusive closes a launch with no qualified edit on the original
// grant. Never move the grant or attempt a child read for this operation.
func (r Repair) Inconclusive(ctx context.Context) error {
	v := r.v
	return v.base.access(ctx, func(tx *sql.Tx) error {
		var n int
		return available(tx.QueryRowContext(ctx, `UPDATE cases SET outcome='inconclusive'
   WHERE id=? AND session=? AND outcome='baseline_failed' AND destination IS NULL RETURNING id`, v.id, v.session).Scan(&n))
	})
}

// Ready checks the private worker's starting bytes and the retained
// selection immediately before the controller publishes an edit. The
// controller still owns the exclusive writer and the atomic ref update.
func (r Repair) Ready(ctx context.Context, initial [32]byte) error {
	v := r.v
	if initial != sha256.Sum256(v.before) {
		return ErrCheck
	}
	return v.base.access(ctx, func(tx *sql.Tx) error {
		var n int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM cases x JOIN sessions s ON s.id=x.session
   JOIN repair_checks r ON r.evidence=x.id JOIN session_grants g ON g.session=s.id
   JOIN enrollments e ON e.checkout=s.checkout AND g.generation=e.generation
   WHERE x.id=? AND s.id=? AND s.checkout=? AND e.generation=? AND e.claimed=0
   AND x.outcome='baseline_failed' AND x.destination IS NULL AND r.initial=?
   AND s.id NOT IN (SELECT id FROM forgotten)`, v.id, v.session, v.base.checkout, v.base.generation, initial[:]).Scan(&n)
		if err != nil {
			return available(err)
		}
		if a := v.check.application; a != nil {
			err = tx.QueryRowContext(ctx, `SELECT 1 FROM applications a JOIN lessons l ON l.id=a.lesson
 WHERE a.evidence=? AND a.receiver=? AND a.lesson=? AND l.state='approved'`, v.id, a.receiver.id, a.lesson).Scan(&n)
		}
		return available(err)
	})
}
