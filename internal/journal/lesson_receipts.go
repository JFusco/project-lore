package journal

import (
	"context"
	"database/sql"
	"errors"

	"github.com/JFusco/project-lore/internal/event"
)

// A read only records retrieval when a session was supplied. Exposure is
// an explicit delivery acknowledgement. A linked action must come later.
type Usage struct {
	Session int64  `json:"session"`
	Exposed bool   `json:"exposed"`
	Case    int64  `json:"case,omitempty"`
	Use     string `json:"use"`
	Outcome string `json:"outcome"`
}
type LessonStatus struct {
	ID       int64   `json:"id"`
	State    string  `json:"state"`
	Receipts []Usage `json:"receipts"`
}

func (c Checkout) streamSession(ctx context.Context, tx *sql.Tx, id int64) (Session, error) {
	var src event.Source
	err := tx.QueryRowContext(ctx, `SELECT client,source,version FROM sessions
	WHERE checkout=? AND revision=? AND id=? AND COALESCE((SELECT generation FROM session_grants WHERE session=sessions.id),0)=? AND size>0 AND id NOT IN (SELECT id FROM forgotten)`,
		c.checkout, c.identity.Revision[:], id, c.generation).Scan(&src.Client, &src.Transport, &src.Version)
	if err != nil {
		return Session{}, available(err)
	}
	if !src.IsStream() {
		return Session{}, ErrDenied
	}
	return Session{c, src, id}, nil
}

func (c Checkout) Expose(ctx context.Context, id, session int64) error {
	return c.access(ctx, func(tx *sql.Tx) error {
		if _, err := c.active(ctx, tx, id); err != nil {
			return err
		}
		s, err := c.streamSession(ctx, tx, session)
		if err != nil {
			return err
		}
		if err := s.checkObservationSize(ctx, tx); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE lesson_receipts
			SET exposure=coalesce(exposure,(SELECT max(seq) FROM observations WHERE session=?))
			WHERE lesson=? AND session=?`, session, id, session)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return ErrReview
		}
		return c.revalidate(ctx)
	})
}

// Link records the operator's attribution before the outcome is known.
// Require the same rule, a new task and base, and an observed, successful
// write after the exposure. Reused source tasks never become evaluation data.
func (c Checkout) Link(ctx context.Context, id, caseID int64) error {
	return c.access(ctx, func(tx *sql.Tx) error {
		l, err := c.active(ctx, tx, id)
		if err != nil {
			return err
		}
		var session, call, cursor int64
		err = tx.QueryRowContext(ctx, `SELECT x.session,x.call,r.exposure FROM cases x
		 JOIN lesson_receipts r ON r.session=x.session AND r.lesson=?
		 JOIN sessions s ON s.id=x.session JOIN stream_tasks t ON t.session=s.id
		 JOIN lessons l ON l.id=r.lesson
		 WHERE x.id=? AND x.proposal=? AND x.outcome='baseline_failed' AND x.call>0
		 AND r.exposure IS NOT NULL AND (r.evidence IS NULL OR r.evidence=x.id)
		 AND s.created>l.created
		 AND (r.evidence IS NOT NULL OR NOT EXISTS(SELECT 1 FROM stream_tasks pt JOIN sessions ps ON ps.id=pt.session
		   WHERE pt.task=t.task AND ps.id<>s.id AND ps.checkout=s.checkout))
		 AND NOT EXISTS(SELECT 1 FROM cases prior JOIN sessions ps ON ps.id=prior.session
		   WHERE prior.proposal=x.proposal AND prior.id<>x.id AND ps.revision=s.revision
		   AND (prior.ordinal<x.ordinal OR (r.evidence IS NULL AND prior.destination IS NOT NULL)))
		 AND NOT EXISTS(SELECT 1 FROM lesson_receipts other WHERE other.evidence=x.id AND other.lesson<>l.id)`,
			id, caseID, l.Group).Scan(&session, &call, &cursor)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrReview
		}
		if err != nil {
			return err
		}
		s, err := c.streamSession(ctx, tx, session)
		if err != nil {
			return err
		}
		if s.source != event.ClaudeCode() {
			return ErrReview
		}
		if err := s.checkObservationSize(ctx, tx); err != nil {
			return err
		}
		if _, err := writeBinding(ctx, tx, session, call); err != nil {
			if errors.Is(err, ErrCheck) {
				return ErrReview
			}
			return err
		}
		entries, err := readEntries(ctx, tx, s.scope())
		if err != nil {
			return err
		}
		for _, row := range entries {
			e := row.Event
			if e.Call != call {
				continue
			}
			if e.Seq <= cursor {
				if e.Kind == "call.returned" {
					return ErrReview
				}
				continue
			}
			if e.Kind == "call.started" && e.Op == "write" && !row.Conflicted {
				if _, err := tx.ExecContext(ctx, "UPDATE lesson_receipts SET evidence=? WHERE lesson=? AND session=?", caseID, id, session); err != nil {
					return err
				}
				return c.revalidate(ctx)
			}
		}
		return ErrReview
	})
}

func (c Checkout) Status(ctx context.Context, id int64) (LessonStatus, error) {
	report := LessonStatus{ID: id, Receipts: []Usage{}}
	err := c.access(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT l.state FROM lessons l JOIN proposals p ON p.id=l.proposal WHERE l.id=? AND p.checkout=?`, id, c.checkout).Scan(&report.State)
		if errors.Is(err, sql.ErrNoRows) {
			return available(tx.QueryRowContext(ctx, "SELECT 'expired' FROM expired_lessons WHERE id=? AND checkout=?", id, c.checkout).Scan(&report.State))
		}
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `SELECT r.session,r.exposure IS NOT NULL,coalesce(r.evidence,0),coalesce(x.outcome,'unknown')
			FROM lesson_receipts r JOIN sessions s ON s.id=r.session
			LEFT JOIN cases x ON x.id=r.evidence AND x.session=r.session
			WHERE r.lesson=? AND s.checkout=? AND r.session NOT IN (SELECT id FROM forgotten)
			ORDER BY s.created,s.id`, id, c.checkout)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			u := Usage{Use: "unknown"}
			if err := rows.Scan(&u.Session, &u.Exposed, &u.Case, &u.Outcome); err != nil {
				return err
			}
			switch u.Outcome {
			case "verified_recovery", "failure_persisted":
				u.Use = "observed"
			case "baseline_failed":
				u.Outcome = "pending"
			}
			report.Receipts = append(report.Receipts, u)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return LessonStatus{}, err
	}
	return report, nil
}
