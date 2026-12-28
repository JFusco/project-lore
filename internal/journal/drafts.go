package journal

import (
	"context"
	"database/sql"
	"errors"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
)

type Case struct {
	ID      int64  `json:"id"`
	Session int64  `json:"session"`
	Call    int64  `json:"call,omitempty"`
	Outcome string `json:"outcome"`
}

type Draft struct {
	ID        int64   `json:"id"`
	Client    string  `json:"client"`
	Kind      string  `json:"kind"`
	State     string  `json:"state"`
	Summary   string  `json:"summary"`
	Reason    string  `json:"reason"`
	Objection string  `json:"objection,omitempty"`
	Failures  []int64 `json:"persistent_failures"`
	Support   []int64 `json:"support"`
	Cases     []Case  `json:"cases,omitempty"`
}

func available(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDenied
	}
	return err
}

// Proposals are stored once. Derive eligibility from retained cases on
// every read so expiry, a conflict or a late dispute cannot leave stale credit.
func (c Checkout) draft(ctx context.Context, tx *sql.Tx, id int64) (Draft, error) {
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
	rows, err := tx.QueryContext(ctx, `SELECT c.id,c.session,c.call,
		CASE WHEN c.call>0 AND c.outcome<>'disputed'
		 AND NOT EXISTS(SELECT 1 FROM write_targets w WHERE w.session=c.session AND w.call=c.call)
		 AND (SELECT count(*) FROM observations o WHERE o.session=c.session AND json_extract(CAST(o.body AS TEXT),'$.op')='write')<>1
		 THEN 'inconclusive' ELSE c.outcome END,s.source,s.version,t.task,s.revision,c.destination
		FROM cases c JOIN sessions s ON s.id=c.session
		LEFT JOIN stream_tasks t ON t.session=s.id
		WHERE c.proposal=? AND s.checkout=? AND s.client=? AND s.id NOT IN (SELECT id FROM forgotten)
		ORDER BY c.ordinal`, id, c.checkout, d.Client)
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
				if d.State == "collecting" && !includeCollecting {
					continue
				}
				d.Cases = nil
			}
			result = append(result, d)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
