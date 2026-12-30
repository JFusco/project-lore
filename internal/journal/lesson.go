package journal

import (
	"context"
	"database/sql"
	"errors"
)

const lessonSelect = `SELECT l.id,l.proposal,l.revision,l.state,l.value,p.client,p.summary,p.objection
 FROM lessons l JOIN proposals p ON p.id=l.proposal`

func scanLesson(row interface{ Scan(...any) error }) (Lesson, error) {
	var l Lesson
	var text, objection string
	err := row.Scan(&l.ID, &l.Group, &l.Revision, &l.State, &text, &l.Client, &l.Topic, &objection)
	if err != nil {
		return Lesson{}, err
	}
	if !ValidProposalText(l.Topic) || (l.Client != "codex-cli" && l.Client != "claude-code" && l.Client != "supervised") {
		return Lesson{}, ErrSchema
	}
	switch l.State {
	case "approved":
		if objection != "" || !ValidProposalText(text) {
			return Lesson{}, ErrSchema
		}
		l.Advice = text
	case "rejected":
		if !ValidProposalText(text) {
			return Lesson{}, ErrSchema
		}
		l.Reason = text
	case "suspended", "contradicted", "expired", "superseded":
	default:
		return Lesson{}, ErrSchema
	}
	return l, nil
}

func (c Checkout) reviewedEvidenceEligible(ctx context.Context, tx *sql.Tx, group, lesson int64) (bool, error) {
	d, err := c.draftEvidence(ctx, tx, group, lesson)
	if errors.Is(err, ErrDenied) {
		return false, nil
	}
	return d.State == "pending", err
}

func (c Checkout) active(ctx context.Context, tx *sql.Tx, id int64) (Lesson, error) {
	l, err := scanLesson(tx.QueryRowContext(ctx, lessonSelect+" WHERE p.checkout=? AND l.id=? AND l.state='approved'", c.checkout, id))
	if err != nil {
		return Lesson{}, available(err)
	}
	eligible, err := c.reviewedEvidenceEligible(ctx, tx, l.Group, l.ID)
	if err != nil {
		return Lesson{}, err
	}
	if !eligible || !visibleReview(l.Topic, l.Advice) {
		return Lesson{}, ErrDenied
	}
	return l, nil
}

// Lesson is the direct, eligible-only read shared by the CLI and local tools.
func (c Checkout) Lesson(ctx context.Context, id int64) (Lesson, error) {
	var l Lesson
	err := c.access(ctx, func(tx *sql.Tx) error {
		var err error
		l, err = c.active(ctx, tx, id)
		if err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return Lesson{}, err
	}
	return l, nil
}

func (c Checkout) Suspend(ctx context.Context, id int64) error {
	return c.access(ctx, func(tx *sql.Tx) error {
		l, err := scanLesson(tx.QueryRowContext(ctx, lessonSelect+" WHERE p.checkout=? AND l.id=?", c.checkout, id))
		if err != nil {
			return available(err)
		}
		if l.State == "suspended" {
			return nil
		}
		if l.State != "approved" {
			return ErrReview
		}
		if _, err := tx.ExecContext(ctx, "UPDATE lessons SET state='suspended',value='' WHERE id=?", id); err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
}

// ForgetLesson requires the latest ID, so a stale request cannot erase a replacement.
func (c Checkout) ForgetLesson(ctx context.Context, id int64) error {
	return c.access(ctx, func(tx *sql.Tx) error {
		var group int64
		err := tx.QueryRowContext(ctx, `SELECT p.id FROM proposals p JOIN lessons l ON p.id=l.proposal
		WHERE l.id=? AND p.checkout=? AND l.revision=(SELECT max(revision) FROM lessons WHERE proposal=p.id)`, id, c.checkout).Scan(&group)
		if errors.Is(err, sql.ErrNoRows) {
			res, err := tx.ExecContext(ctx, `DELETE FROM expired_lessons WHERE id=? AND checkout=? AND NOT EXISTS(SELECT 1 FROM lessons WHERE id=?)`, id, c.checkout, id)
			if err != nil {
				return err
			}
			if n, err := res.RowsAffected(); err != nil || n != 1 {
				return ErrDenied
			}
			return c.revalidate(ctx)
		}
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM expired_lessons WHERE checkout=? AND id IN (SELECT id FROM lessons WHERE proposal=?)", c.checkout, group); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM proposals WHERE checkout=? AND id=?", c.checkout, group); err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
}
