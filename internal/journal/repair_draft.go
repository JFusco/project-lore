package journal

import (
	"context"
	"database/sql"
	"slices"

	"github.com/JFusco/project-lore/internal/evidence"
)

// Only the case projection survives across revisions. Never reopen a
// previous generation's session, observations or model messages here.
func (c Checkout) repairEvidence(ctx context.Context, tx *sql.Tx, d Draft, lesson int64) (Draft, error) {
	rows, err := tx.QueryContext(ctx, `SELECT x.id,s.id,s.client,x.outcome,r.kind,r.origin,r.task,r.target,r.initial,s.revision,x.destination,r.prior_recovery,
 coalesce(l.id,0),coalesce(l.revision,0),coalesce(u.receiver,0),coalesce(u.action,''),coalesce(l.state,'')
 FROM cases x JOIN sessions s ON s.id=x.session LEFT JOIN repair_checks r ON r.evidence=x.id
 LEFT JOIN applications u ON u.evidence=x.id LEFT JOIN lessons l ON l.id=u.lesson AND l.proposal=x.proposal
 WHERE x.proposal=? AND s.checkout=? AND s.source='repair' AND s.version=1 AND x.call=0
 AND s.id NOT IN (SELECT id FROM forgotten)
 AND (?3=0 OR x.id IN (SELECT evidence FROM lesson_sources WHERE lesson=?3))
 ORDER BY x.ordinal`, d.ID, c.checkout, lesson)
	if err != nil {
		return Draft{}, err
	}
	defer rows.Close()
	var records []evidence.Repair
	disputed := d.Objection != ""
	var kind string
	for rows.Next() {
		var item Case
		var a Application
		var priorRecovery bool
		var task, target, initial, base, dest []byte
		if err = rows.Scan(&item.ID, &item.Session, &item.Client, &item.Outcome, &item.Check, &item.Origin, &task, &target, &initial, &base, &dest, &priorRecovery, &a.Lesson, &a.Version, &a.Receiver, &a.Action, &a.State); err != nil {
			return Draft{}, err
		}
		if len(task) != 32 || len(target) != 32 || len(initial) != 32 || len(base) != 32 ||
			(item.Client != "codex-cli" && item.Client != "claude-code" && !(item.Client == "codex-desktop" && item.Check == JSONLayout)) ||
			(item.Check != ExactFile && item.Check != JSONLayout) || kind != "" && kind != item.Check {
			return Draft{}, ErrSchema
		}
		kind = item.Check
		if item.Outcome == "disputed" {
			disputed = true
		}
		if a.Lesson != 0 {
			item.Application = &a
		}
		if item.Origin != "exposed" && !slices.Contains(d.Producers, item.Client) {
			d.Producers = append(d.Producers, item.Client)
		}
		d.Cases = append(d.Cases, item)
		if item.Origin != "independent" || priorRecovery && item.Outcome == string(evidence.Recovered) {
			task = nil
		}
		if len(dest) == 32 && string(base) != string(dest) {
			// An exact condition or the canonical layout fixes the successful
			// destination bytes. Repeating the same failing file is one change.
			records = append(records, evidence.Repair{ID: item.ID, Task: string(task), Base: string(base), Change: string(target) + string(initial), Outcome: evidence.Outcome(item.Outcome)})
		}
	}
	if err = rows.Err(); err != nil {
		return Draft{}, err
	}
	if len(d.Cases) == 0 {
		return Draft{}, ErrDenied
	}
	d.Support = evidence.Independent(records, evidence.Recovered)
	d.Failures = evidence.Independent(records, evidence.Persisted)
	if disputed {
		d.State = "blocked"
	} else if evidence.Eligible(len(d.Support)) {
		d.State = "pending"
		d.Reason += " On independent tasks the target changed and the same check then passed. This does not establish the cause."
		if kind == JSONLayout {
			d.Suggestion = LayoutAdvice
		} else {
			d.Suggestion = "After editing this file, compare its committed bytes with the agreed value under the same prerequisites before marking the repair complete."
		}
	}
	return d, nil
}

type RepairDetail struct {
	Application *Application `json:"application,omitempty"`
	Group       int64        `json:"group"`
	Case        int64        `json:"case"`
	Check       string       `json:"check"`
	Outcome     string       `json:"outcome"`
	State       string       `json:"state"`
	Explanation string       `json:"explanation"`
	Support     int          `json:"support"`
}

func explainRepair(d Draft, item Case) string {
	switch item.Origin {
	case "handoff":
		return "This is a continuation of an existing task. It cannot add independent support."
	case "exposed":
		return "The receiver already saw advice. This result cannot support a new draft."
	case "unknown":
		return "The origin of this work could not be verified."
	}
	switch item.Outcome {
	case "baseline_failed":
		return "The baseline failed. No completed verification has been received."
	case "unchanged":
		return "The checked file did not change. A retry cannot add support."
	case "failure_persisted":
		return "The file changed but the same check still failed. This is conflicting evidence."
	case "verified_recovery":
		if !slices.Contains(d.Support, item.ID) {
			return "This task, failing base or change overlaps another case. It adds no independent support."
		}
		if d.State == "collecting" {
			return "One independent repair passed. A second independent recovery is needed before review."
		}
		if d.State == "blocked" {
			return "A dispute blocks this group. Review the conflicting evidence."
		}
		return "The file changed and the original check passed. This recovery contributes to the review."
	default:
		return "The writer, target or complete check could not be verified. No credit was given."
	}
}

func (s Session) repairDetail(ctx context.Context, tx *sql.Tx) (*RepairDetail, error) {
	var group int64
	if err := tx.QueryRowContext(ctx, "SELECT proposal FROM cases WHERE session=?", s.id).Scan(&group); err != nil {
		return nil, err
	}
	d, err := s.parent.draft(ctx, tx, group)
	if err != nil {
		return nil, err
	}
	for _, item := range d.Cases {
		if item.Session == s.id && item.Client == s.source.Client {
			return &RepairDetail{Application: item.Application, Group: d.ID, Case: item.ID, Check: item.Check, Outcome: item.Outcome, State: d.State, Explanation: explainRepair(d, item), Support: len(d.Support)}, nil
		}
	}
	return nil, ErrSchema
}
