package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
)

// A receiver contributes no support. Its one precommitted attribution
// depends on three independently revocable records.
const applicationDDL = `
CREATE TABLE IF NOT EXISTS receiver_gaps(
 session INTEGER PRIMARY KEY
) STRICT;
CREATE TABLE IF NOT EXISTS applications(
 receiver INTEGER PRIMARY KEY, lesson INTEGER NOT NULL, evidence INTEGER NOT NULL UNIQUE,
 action TEXT NOT NULL DEFAULT 'unknown' CHECK(action IN ('unknown','matched','different'))
) STRICT;
CREATE TRIGGER IF NOT EXISTS retire_application_receiver AFTER DELETE ON first_requests BEGIN
 DELETE FROM receiver_gaps WHERE session=OLD.session;
 DELETE FROM applications WHERE receiver=OLD.session;
END;
CREATE TRIGGER IF NOT EXISTS retire_application_lesson AFTER DELETE ON lessons BEGIN
 DELETE FROM applications WHERE lesson=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS retire_application_case AFTER DELETE ON cases BEGIN
 DELETE FROM applications WHERE evidence=OLD.id;
END;`

type Application struct {
	Lesson   int64  `json:"lesson"`
	Version  int    `json:"version"`
	Receiver int64  `json:"receiver"`
	Action   string `json:"action"`
	State    string `json:"state"`
}

// Only fixed, human-approved transformations have an application detector.
// Free text, opaque references and mixed requests remain unmeasured.
const LayoutAdvice = "When formatting JSON, preserve the values and key order. Use two spaces per level, end with one newline and run the layout checks again."
const PreserveEnding = "Reindent JSON with two spaces per level, preserving all data tokens and existing trailing whitespace. Recheck the layout."

type applicationPlan struct {
	pinned           *Delivery
	receiver         Session
	lesson           int64
	expected, native [32]byte
	callbackTurn     []byte
}

// PrepareOutcome belongs to the ordered operator, after Confirm and before
// releasing the first action. Task is the original work identity, never a
// turn ID or model-provided value. The target comes from the frozen intent.
func (d Delivery) PrepareOutcome(ctx context.Context, task string) (Repair, error) {
	return d.prepareOutcome(ctx, task, nil)
}

func (d Delivery) prepareOutcome(ctx context.Context, task string, desktop *DesktopTurn) (Repair, error) {
	if d.rule == nil || len(d.versions) != 1 || d.rule.Check != JSONLayout || d.binding != "" {
		return Repair{}, ErrReview
	}
	p := RepairPlan{Client: d.session.source.Client, Task: task, Condition: d.rule.Condition, Check: d.rule.Check, Origin: "exposed"}
	plan := &applicationPlan{receiver: d.session, lesson: d.versions[0], native: d.native, callbackTurn: d.callbackTurn}
	if d.layout != nil {
		plan.pinned = &d
	}
	return d.session.parent.prepareRepair(ctx, p, plan, desktop)
}

func (a *applicationPlan) bind(ctx context.Context, tx *sql.Tx, v Verification, group int64) error {
	c := v.base
	if a.pinned != nil {
		if err := a.pinned.recheckLayout(ctx, tx); err != nil {
			return err
		}
	}
	l, err := c.active(ctx, tx, a.lesson)
	if err != nil && err != ErrDenied {
		return err
	}
	if err != nil || l.Group != group {
		return ErrReview
	}
	// Compute the predicted edit on the failing base, never from the result.
	var expected bytes.Buffer
	switch l.Advice {
	case LayoutAdvice:
		var compact bytes.Buffer
		if json.Compact(&compact, v.before) != nil || json.Indent(&expected, compact.Bytes(), "", "  ") != nil {
			return ErrReview
		}
		expected.WriteByte('\n')
	case PreserveEnding:
		if json.Indent(&expected, v.before, "", "  ") != nil {
			return ErrReview
		}
	default:
		return ErrReview
	}
	if bytes.Equal(expected.Bytes(), v.before) {
		return ErrReview
	}
	a.expected = sha256.Sum256(expected.Bytes())
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO applications(receiver,lesson,evidence)
 SELECT f.session,p.lesson,x.id FROM first_requests f
 JOIN prompt_lessons p ON p.session=f.session
 JOIN attempts a ON a.session=f.session AND a.dispatch=f.dispatch
 JOIN sessions s ON s.id=f.session JOIN session_grants g ON g.session=s.id
 JOIN cases x ON x.id=? JOIN repair_checks r ON r.evidence=x.id
 JOIN sessions t ON t.id=x.session
 WHERE f.session=? AND f.confirmed=1 AND f.state='context' AND p.lesson=? AND p.sent=1
 AND a.parent=0 AND a.disputed=0 AND a.declined=0 AND a.turn=0 AND a.high=0
 AND s.checkout=t.checkout AND s.revision=t.revision AND s.client=t.client AND g.generation=?
 AND NOT EXISTS(SELECT 1 FROM applications WHERE receiver=f.session)
 AND NOT EXISTS(SELECT 1 FROM receiver_gaps WHERE session=f.session)
 AND NOT EXISTS(SELECT 1 FROM observations WHERE session=f.session)
 AND NOT EXISTS(SELECT 1 FROM attempts WHERE task=a.task AND session<>f.session)
 AND NOT EXISTS(SELECT 1 FROM cases y JOIN repair_checks prior ON prior.evidence=y.id
 JOIN sessions old ON old.id=y.session WHERE y.id<>x.id AND old.checkout=t.checkout
 AND (prior.task=r.task OR old.revision=t.revision OR (prior.target=r.target AND prior.initial=r.initial)))
 RETURNING receiver`, v.id, a.receiver.id, a.lesson, c.generation).Scan(&id)
	if err == sql.ErrNoRows {
		return ErrReview
	}
	return err
}

// Recheck authority after the single-use child read. Resolve disposition
// in the same transaction as the verdict. Never suspend a replacement.
func (a *applicationPlan) record(ctx context.Context, tx *sql.Tx, id int64, proof NativeEdit, outcome evidence.Outcome) error {
	if outcome == evidence.Inconclusive || outcome == evidence.Unchanged {
		return nil
	}
	var high int64
	err := tx.QueryRowContext(ctx, `SELECT a.high FROM applications u
 JOIN lessons l ON l.id=u.lesson JOIN attempts a ON a.session=u.receiver
 WHERE u.receiver=? AND u.lesson=? AND u.evidence=? AND u.action='unknown' AND l.state='approved'
 AND a.parent=0 AND a.disputed=0 AND a.declined=0
 AND NOT EXISTS(SELECT 1 FROM receiver_gaps WHERE session=u.receiver)
 AND NOT EXISTS(SELECT 1 FROM exchanges WHERE session=u.receiver AND disputed=1)
 AND (NOT EXISTS(SELECT 1 FROM callback_positions WHERE session=u.receiver)
      OR EXISTS(SELECT 1 FROM callback_positions WHERE session=u.receiver AND identifier=? AND seq=1 AND turn=1))
 AND NOT EXISTS(SELECT 1 FROM attempts child WHERE child.task=a.task AND child.session<>a.session)`,
		a.receiver.id, a.lesson, id, a.callbackTurn).Scan(&high)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	// Read only the bound receiver's facts within the verdict transaction.
	facts, err := a.receiver.handoffFacts(ctx, tx)
	if errors.Is(err, errIncomplete) || errors.Is(err, event.ErrInvalid) {
		return nil
	}
	if err != nil {
		return err
	}
	if facts.Cursor < high || facts.Gaps != 0 || facts.Conflicts != 0 {
		return nil
	}
	// A failed or interrupted receiver turn conflicts with the completed native witness.
	for _, turn := range facts.Turns {
		if turn.Status == "failed" || turn.Status == "interrupted" {
			return nil
		}
	}
	// Missing optional callbacks leave the settled native witness intact.
	// Adverse responses and unsettled or failed processes conflict even on a completed turn.
	if len(facts.Turns) > 1 {
		return nil
	}
	// The ordering of observed starts must be a subsequence of the
	// witnessed operations. A hook may omit the operation name but
	// cannot add another call or establish an edit on its own.
	remaining := proof.operations
	for _, call := range facts.Calls {
		if call.Agent != 0 || call.Disputed || call.Response != "ok" && call.Response != "unknown" ||
			call.Process != "unknown" && (call.Exit == nil || *call.Exit != 0) {
			return nil
		}
		if call.Target != 0 {
			var matches bool
			err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM stream_keys
 WHERE session=? AND alias=? AND fingerprint IN (?,?))`, a.receiver.id, call.Target, proof.relative, proof.absolute).Scan(&matches)
			if err != nil || !matches {
				return err
			}
		}
		for len(remaining) > 0 && call.Operation != "unsupported" && call.Operation != remaining[0] {
			remaining = remaining[1:]
		}
		if len(remaining) == 0 {
			return nil
		}
		remaining = remaining[1:]
	}
	action := "different"
	if proof.digest == a.expected {
		action = "matched"
	}
	_, err = tx.ExecContext(ctx, "UPDATE applications SET action=? WHERE evidence=?", action, id)
	if err != nil || action != "matched" || outcome != evidence.Persisted {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE lessons SET state='contradicted',value='' WHERE id=? AND state='approved'", a.lesson)
	return err
}
