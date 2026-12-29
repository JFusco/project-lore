package journal

import (
	"context"
	"database/sql"
	"errors"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
)

type Case struct {
	Application *Application `json:"application,omitempty"`
	Client      string       `json:"client,omitempty"`
	Check       string       `json:"check,omitempty"`
	Origin      string       `json:"origin,omitempty"`
	ID          int64        `json:"id"`
	Session     int64        `json:"session"`
	Call        int64        `json:"call,omitempty"`
	Outcome     string       `json:"outcome"`
}

type Draft struct {
	Producers  []string `json:"producers,omitempty"`
	Suggestion string   `json:"suggestion,omitempty"`
	ID         int64    `json:"id"`
	Client     string   `json:"client"`
	Kind       string   `json:"kind"`
	State      string   `json:"state"`
	Summary    string   `json:"summary"`
	Reason     string   `json:"reason"`
	Objection  string   `json:"objection,omitempty"`
	Failures   []int64  `json:"persistent_failures"`
	Support    []int64  `json:"support"`
	Cases      []Case   `json:"cases,omitempty"`
	Review     string   `json:"review,omitempty"`
	Latest     *Lesson  `json:"latest,omitempty"`
}

func available(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDenied
	}
	return err
}

func (c Checkout) draft(ctx context.Context, tx *sql.Tx, id int64) (Draft, error) {
	d, err := c.draftEvidence(ctx, tx, id, 0)
	if err != nil {
		return Draft{}, err
	}
	return c.reviewable(ctx, tx, d)
}

// Derive eligibility from retained cases on every read. For an approved
// version, count only the cases available when it was reviewed.
func (c Checkout) draftEvidence(ctx context.Context, tx *sql.Tx, id, lesson int64) (Draft, error) {
	d := Draft{ID: id, State: "collecting", Support: []int64{}}
	var version int
	err := tx.QueryRowContext(ctx, `SELECT version,client,kind,summary,reason,objection FROM proposals
		WHERE id=? AND checkout=?`, id, c.checkout).Scan(&version, &d.Client, &d.Kind, &d.Summary, &d.Reason, &d.Objection)
	if err != nil {
		return Draft{}, available(err)
	}
	if version != 1 || !ValidProposalText(d.Summary) || !ValidProposalText(d.Reason) ||
		(d.Objection != "" && !ValidProposalText(d.Objection)) {
		return Draft{}, ErrSchema
	}
	if d.Client == "supervised" && d.Kind == "recovery" {
		return c.repairEvidence(ctx, tx, d, lesson)
	}
	rows, err := tx.QueryContext(ctx, `SELECT c.id,c.session,c.call,c.outcome,s.source,s.version,t.task,s.revision,c.destination
		FROM cases c JOIN sessions s ON s.id=c.session
		LEFT JOIN stream_tasks t ON t.session=s.id
		WHERE c.proposal=? AND s.checkout=? AND s.client=? AND s.id NOT IN (SELECT id FROM forgotten)
		AND (?4=0 OR c.id IN (SELECT evidence FROM lesson_sources WHERE lesson=?4))
		ORDER BY c.ordinal`, id, c.checkout, d.Client, lesson)
	if err != nil {
		return Draft{}, err
	}
	defer rows.Close()
	var records []evidence.Record
	disputed := d.Objection != ""
	for rows.Next() {
		var item Case
		var task, base, dest []byte
		src := event.Source{Client: d.Client}
		if err := rows.Scan(&item.ID, &item.Session, &item.Call, &item.Outcome, &src.Transport, &src.Version, &task, &base, &dest); err != nil {
			return Draft{}, err
		}
		if !src.IsStream() || len(base) != 32 {
			return Draft{}, ErrSchema
		}
		if item.Call > 0 && item.Outcome != "disputed" {
			s := Session{c, src, item.Session}
			err := s.checkObservationSize(ctx, tx)
			if err == nil {
				_, err = writeBinding(ctx, tx, item.Session, item.Call)
			}
			if errors.Is(err, errIncomplete) || errors.Is(err, ErrCheck) {
				item.Outcome = "inconclusive"
			} else if err != nil {
				return Draft{}, err
			}
		}
		d.Cases = append(d.Cases, item)
		if d.Kind != "recovery" {
			if item.Outcome != "submitted" || item.Call != 0 {
				return Draft{}, ErrSchema
			}
			continue
		}
		if src != event.ClaudeCode() || len(task) != 32 || item.Call <= 0 {
			return Draft{}, ErrSchema
		}
		if item.Outcome == "disputed" {
			disputed = true
		}
		key := ""
		if len(dest) == 32 {
			key = string(base) + string(dest)
		}
		records = append(records, evidence.Record{ID: item.ID, Task: string(task), Transition: key, Outcome: evidence.Outcome(item.Outcome), Disputed: item.Outcome == "disputed"})
	}
	if err := rows.Err(); err != nil {
		return Draft{}, err
	}
	if len(d.Cases) == 0 {
		return Draft{}, ErrDenied
	}
	d.Support = evidence.Contributors(records, evidence.Recovered)
	d.Failures = evidence.Contributors(records, evidence.Persisted)
	if d.Kind != "recovery" || evidence.Eligible(len(d.Support)) {
		d.State = "pending"
	}
	if disputed {
		d.State = "blocked"
	}
	return d, nil
}

// Drafts returns compact rows for the queue, or a single scoped detail
// with provenance. A collecting group is accessible through its receipt.
func (c Checkout) Drafts(ctx context.Context, id int64, includeCollecting bool) ([]Draft, error) {
	result := []Draft{}
	err := c.access(ctx, func(tx *sql.Tx) error {
		ids := []int64{id}
		if id == 0 {
			rows, err := tx.QueryContext(ctx, "SELECT p.id FROM proposals p JOIN cases x ON x.proposal=p.id WHERE p.checkout=? GROUP BY p.id ORDER BY max(x.ordinal) DESC", c.checkout)
			if err != nil {
				return err
			}
			defer rows.Close()
			ids = nil
			for rows.Next() {
				var n int64
				if err = rows.Scan(&n); err != nil {
					return err
				}
				ids = append(ids, n)
			}
			if err := rows.Err(); err != nil {
				return err
			}
		}
		for _, n := range ids {
			d, err := c.draft(ctx, tx, n)
			if err != nil {
				return err
			}
			if id == 0 {
				if d.State != "pending" && d.State != "blocked" && !includeCollecting {
					continue
				}
				d.Cases = nil
				d.Review = ""
				d.Latest = nil
			}
			result = append(result, d)
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
