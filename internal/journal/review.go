package journal

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

var ErrReview = errors.New("review requires current, eligible evidence")

type Lesson struct {
	ID       int64  `json:"id"`
	Group    int64  `json:"group,omitempty"`
	Revision int    `json:"revision,omitempty"`
	State    string `json:"state"`
	Client   string `json:"client,omitempty"`
	Topic    string `json:"topic,omitempty"`
	Advice   string `json:"advice,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type Decision struct{ Action, Review, Text string }

func (v Decision) Valid() bool {
	switch v.Action {
	case "approve", "replace", "reject":
	default:
		return false
	}
	token, err := hex.DecodeString(v.Review)
	return err == nil && len(token) == sha256.Size && ValidProposalText(v.Text) && visibleReview(v.Text) && strings.TrimSpace(v.Text) != ""
}

func (c Checkout) reviewable(ctx context.Context, tx *sql.Tx, d Draft) (Draft, error) {
	latest, err := scanLesson(tx.QueryRowContext(ctx, lessonSelect+" WHERE p.id=? AND p.checkout=? ORDER BY l.revision DESC LIMIT 1", d.ID, c.checkout))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Draft{}, err
	}
	if err == nil {
		if latest.State == "approved" {
			eligible := false
			if d.State == "pending" {
				eligible, err = c.reviewedEvidenceEligible(ctx, tx, d.ID, latest.ID)
				if err != nil {
					return Draft{}, err
				}
			}
			if !eligible || !visibleReview(latest.Topic, latest.Advice) {
				latest.Advice = ""
			}
		}
		d.Latest = &latest
		if d.State == "pending" {
			d.State = latest.State
		}
	}
	if d.State != "collecting" && d.State != "blocked" {
		// Hash the complete, ordered detail before producing a compact list.
		h := sha256.New()
		if c.generation != 0 {
			if err := json.NewEncoder(h).Encode(c.generation); err != nil {
				return Draft{}, err
			}
		}
		if err := json.NewEncoder(h).Encode([]any{"review-v1", c.project, c.checkout, c.identity.Revision, d}); err != nil {
			return Draft{}, err
		}
		d.Review = hex.EncodeToString(h.Sum(nil))
	}
	return d, nil
}

// Decide serializes with imports, expiry, disputes and competing reviewers.
// An exact redelivery can only return the still-current decision.
func (c Checkout) Decide(ctx context.Context, group int64, v Decision) (Lesson, error) {
	if !v.Valid() {
		return Lesson{}, ErrProposal
	}
	var result Lesson
	err := c.access(ctx, func(tx *sql.Tx) error {
		d, err := c.draft(ctx, tx, group)
		if err != nil {
			return err
		}
		if d.Review == "" || (v.Action != "reject" && !visibleReview(d.Summary, d.Reason, d.Objection, d.Suggestion)) {
			return ErrReview
		}
		if v.Review != d.Review {
			if d.Latest == nil || (d.Latest.State == "approved" && d.Latest.Advice == "") {
				return ErrReview
			}
			var same bool
			if err := tx.QueryRowContext(ctx, `SELECT review=? AND decision=? AND value=? AND state IN ('approved','rejected') FROM lessons WHERE id=?`, v.Review, v.Action, v.Text, d.Latest.ID).Scan(&same); err != nil {
				return err
			}
			if !same {
				return ErrReview
			}
			result = *d.Latest
			return nil
		}
		revision := 1
		if d.Latest != nil {
			if v.Action != "replace" {
				return ErrReview
			}
			revision = d.Latest.Revision + 1
			if revision > 64 {
				return ErrLimit
			}
			if _, err := tx.ExecContext(ctx, `UPDATE lessons SET state='superseded',value='' WHERE id=? AND state='approved'`, d.Latest.ID); err != nil {
				return err
			}
		} else if v.Action == "replace" || d.State != "pending" {
			return ErrReview
		}
		state := "approved"
		if v.Action == "reject" {
			state = "rejected"
		}
		id := alias()
		if _, err = tx.ExecContext(ctx, `INSERT INTO lessons(id,proposal,revision,review,decision,value,created,state)
			VALUES(?,?,?,?,?,?,?,?)`, id, group, revision, v.Review, v.Action, v.Text, c.registry.now().UnixMilli(), state); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO lesson_sources(lesson,evidence) SELECT ?,id FROM cases WHERE proposal=? AND NOT EXISTS (SELECT 1 FROM repair_checks WHERE evidence=cases.id AND origin='exposed')`, id, group); err != nil {
			return err
		}
		if err = trim(ctx, tx, c.registry.limit, 0); err != nil {
			return err
		}
		result, err = scanLesson(tx.QueryRowContext(ctx, lessonSelect+" WHERE l.id=? AND p.checkout=?", id, c.checkout))
		if errors.Is(err, sql.ErrNoRows) || (err == nil && result.State != state) {
			// Roll back trimming and supersession together. ErrExpired commits the transaction.
			return ErrReview
		}
		if err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return Lesson{}, err
	}
	return result, nil
}
