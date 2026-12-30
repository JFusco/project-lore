package journal

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/project"
	"github.com/JFusco/project-lore/internal/trace"
)

var ErrStale = errors.New("handoff changed or unavailable")

// Progress deliberately has no free-form model or transcript fields.
// A failure count is an operator report, never a passed verification.
type Progress struct {
	Goal     string `json:"goal"`
	Focus    string `json:"focus"`
	Failures int    `json:"reported_failures"`
}

func (p Progress) Valid() bool {
	return slices.Contains([]string{"repair", "implement", "review", "test", "document"}, p.Goal) &&
		slices.Contains([]string{"api", "build", "configuration", "data", "docs", "migration", "storage", "tests", "ui", "validation"}, p.Focus) &&
		p.Failures >= 0 && p.Failures <= 9999
}

type Handoff struct {
	Version      int       `json:"version"`
	Task         int64     `json:"task"`
	Generation   int64     `json:"generation"`
	Source       string    `json:"source"`
	Created      int64     `json:"created_ms"`
	Expires      int64     `json:"expires_ms"`
	State        string    `json:"state"`
	Turns        int       `json:"turns"`
	Calls        int       `json:"calls"`
	Progress     *Progress `json:"progress,omitempty"`
	Verification string    `json:"verification"`
	Blocker      string    `json:"blocker"`
	Next         string    `json:"outstanding"`
}

func (c Checkout) handoffEnabled() bool {
	return c.generation > 0 && c.options.Capture && c.options.Handoff
}

func handoffClient(client string) bool { return client == "codex-cli" || client == "claude-code" }

func (c Checkout) checkHandoff(ctx context.Context, tx *sql.Tx) error {
	if !c.handoffEnabled() {
		return ErrDenied
	}
	if err := c.revalidate(ctx); err != nil {
		return err
	}
	return c.checkGrant(ctx, tx)
}

// SaveHandoff requires an operator-selected callback session. The generation
// predicate and immutable insert commit in the same immediate transaction.
func (c Checkout) SaveHandoff(ctx context.Context, session, expected int64, p Progress, reconciled bool) (Handoff, error) {
	return c.saveHandoff(ctx, session, expected, p, reconciled, nil)
}

func (c Checkout) saveHandoff(ctx context.Context, session, expected int64, p Progress, reconciled bool, terminal *terminalProof) (Handoff, error) {
	if !c.handoffEnabled() || !p.Valid() || expected < 0 || session <= 0 {
		return Handoff{}, ErrDenied
	}
	var result Handoff
	err := c.access(ctx, func(tx *sql.Tx) error {
		s := Session{parent: c, id: session}
		var task, current, high int64
		var client string
		var missing bool
		err := tx.QueryRowContext(ctx, `SELECT a.task,s.client,COALESCE(h.generation,0),a.high,
 EXISTS(SELECT 1 FROM attempts peer JOIN receiver_gaps gap ON gap.session=peer.session WHERE peer.task=a.task)
 FROM attempts a JOIN sessions s ON s.id=a.session JOIN tasks t ON t.id=a.task
 JOIN session_grants g ON g.session=s.id LEFT JOIN handoff_heads h ON h.task=a.task
 WHERE s.id=? AND g.generation=? AND s.checkout=? AND s.revision=? AND t.checkout=s.checkout AND t.base=s.revision
 AND s.source='live' AND s.version=1 AND a.turn>0 AND a.declined=0 AND a.disputed=0
 AND NOT EXISTS(SELECT 1 FROM forgotten WHERE id=s.id)
 AND EXISTS(SELECT 1 FROM callback_positions WHERE session=s.id)
 AND NOT EXISTS(SELECT 1 FROM attempts child WHERE child.parent=a.attempt
 AND (child.declined=0 OR child.turn>0 OR child.disputed=1)
 AND NOT EXISTS(SELECT 1 FROM handoff_launches l WHERE l.session=child.session AND l.decided=0 AND child.turn=0 AND child.disputed=0))`, session, c.generation, c.checkout, c.identity.Revision[:]).Scan(&task, &client, &current, &high, &missing)
		if err != nil {
			return available(err)
		}
		if !handoffClient(client) {
			return ErrDenied
		}
		if current != expected {
			return ErrStale
		}
		if terminal != nil && terminal.recovering {
			var pending bool
			err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM handoff_heads h JOIN checkpoints k
 ON h.task=k.task AND h.generation=k.generation WHERE h.task=? AND k.session=? AND k.grant_id=?
 AND h.consumed=0 AND k.state='recovery' AND k.expires>?
 AND NOT EXISTS(SELECT 1 FROM handoff_launches l WHERE l.task=h.task AND l.generation=h.generation))`,
				task, session, c.generation, c.registry.now().UnixMilli()).Scan(&pending)
			if err != nil {
				return err
			}
			if !pending {
				return ErrStale
			}
		}
		s.source = event.Live(client)
		facts, err := s.handoffFacts(ctx, tx)
		if err != nil {
			return err
		}
		if len(facts.Turns) == 0 {
			return ErrDenied
		}
		eligible := cleanHandoffFacts(facts, high)
		if terminal != nil {
			eligible, err = terminal.eligible(ctx, tx, s, facts, high)
			if err != nil {
				return err
			}
		}
		state := "recovery"
		var digest []byte
		// Unnumbered losses have no position that a later replay can fill.
		if reconciled && !missing && eligible {
			clean, err := c.otherHandoffAttemptsClean(ctx, tx, task, session)
			if err != nil {
				return err
			}
			if clean {
				if stamp, err := project.Workspace(ctx, c.root, c.identity); err == nil && (terminal == nil || terminal.Workspace == stamp) {
					digest = stamp[:]
					state = "offer"
				}
			}
		}
		if err = c.checkHandoff(ctx, tx); err != nil {
			return err
		}
		// Newer uncertain work suppresses the last offer without
		// advancing the pointer over a committed checkpoint.
		if state == "recovery" && current > 0 {
			if _, err = tx.ExecContext(ctx, "UPDATE handoff_heads SET dirty=1 WHERE task=?", task); err != nil {
				return err
			}
			result = Handoff{Version: 1, Task: task, Generation: current, Source: client,
				Turns: len(facts.Turns), Calls: len(facts.Calls), Verification: "unverified"}
			result.requireRecovery()
			return nil
		}
		now := c.registry.now()
		if _, err = tx.ExecContext(ctx, `INSERT INTO checkpoints(task,generation,session,grant_id,created,expires,goal,focus,failures,turns,calls,state,workspace)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, task, current+1, session, c.generation, now.UnixMilli(), now.Add(time.Hour).UnixMilli(), p.Goal, p.Focus, p.Failures, len(facts.Turns), len(facts.Calls), state, digest); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO handoff_heads(task,generation) VALUES(?,?)
 ON CONFLICT(task) DO UPDATE SET generation=excluded.generation,dirty=0,consumed=0 WHERE generation=?`, task, current+1, expected)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return ErrStale
		}
		result, err = c.preview(ctx, tx, task)
		// A failed post-write authorization must roll back both rows.
		if err != nil {
			return errors.Join(ErrStale, err)
		}
		if terminal != nil && terminal.recovering && c.registry.now().UnixMilli() >= terminal.expires {
			return ErrStale
		}
		return nil
	})
	if err != nil {
		return Handoff{}, err
	}
	return result, nil
}

func (s Session) handoffFacts(ctx context.Context, tx *sql.Tx) (trace.Snapshot, error) {
	if err := s.checkObservationSize(ctx, tx); err != nil {
		return trace.Snapshot{}, err
	}
	entries, err := readEntries(ctx, tx, s.scope())
	if err != nil {
		return trace.Snapshot{}, err
	}
	return trace.Build(entries), nil
}

func cleanHandoffFacts(facts trace.Snapshot, high int64) bool {
	return facts.Cursor >= high && facts.Gaps == 0 && facts.Conflicts == 0 && facts.UnresolvedCalls == 0 &&
		!slices.ContainsFunc(facts.Turns, func(t trace.Turn) bool { return t.Status != "completed" }) &&
		!slices.ContainsFunc(facts.Calls, func(x trace.Call) bool {
			return x.Operation == "unsupported" || x.Disputed || x.Response != "ok"
		})
}

func (c Checkout) otherHandoffAttemptsClean(ctx context.Context, tx *sql.Tx, task, selected int64) (bool, error) {
	// A missing parent leaves the task history incomplete after deletion.
	var missingParent bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM attempts child
 WHERE child.task=? AND child.parent<>0 AND NOT EXISTS(
 SELECT 1 FROM attempts parent WHERE parent.task=child.task AND parent.attempt=child.parent))`, task).Scan(&missingParent)
	if err != nil || missingParent {
		return false, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT a.session,s.client,a.high,a.disputed
 FROM attempts a JOIN sessions s ON s.id=a.session
 WHERE a.task=? AND a.session<>? AND (a.disputed=1 OR a.high>0 OR s.size>0)`, task, selected)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		s := Session{parent: c}
		var client string
		var high int64
		var disputed bool
		if err := rows.Scan(&s.id, &client, &high, &disputed); err != nil {
			return false, err
		}
		if disputed {
			return false, nil
		}
		s.source = event.Live(client)
		facts, err := s.handoffFacts(ctx, tx)
		if err != nil || !cleanHandoffFacts(facts, high) {
			return false, err
		}
	}
	err = rows.Err()
	return err == nil, err
}

// Handoff returns the same read-only projection to the CLI and MCP.
func (c Checkout) Handoff(ctx context.Context, task int64) (Handoff, error) {
	if !c.handoffEnabled() {
		return Handoff{}, ErrDenied
	}
	var result Handoff
	err := c.access(ctx, func(tx *sql.Tx) error {
		var err error
		result, err = c.preview(ctx, tx, task)
		return err
	})
	if err != nil {
		return Handoff{}, err
	}
	return result, nil
}

func (c Checkout) preview(ctx context.Context, tx *sql.Tx, task int64) (Handoff, error) {
	h := Handoff{Version: 1, Task: task, Verification: "unverified"}
	var p Progress
	var workspace []byte
	var dirty, consumed bool
	err := tx.QueryRowContext(ctx, `SELECT h.generation,h.dirty,h.consumed,s.client,k.created,k.expires,k.goal,k.focus,k.failures,k.turns,k.calls,k.state,k.workspace
 FROM handoff_heads h JOIN checkpoints k ON k.task=h.task AND k.generation=h.generation
 JOIN sessions s ON s.id=k.session JOIN session_grants g ON g.session=s.id AND g.generation=k.grant_id
 JOIN attempts a ON a.session=s.id AND a.task=h.task
 WHERE h.task=? AND s.checkout=? AND s.revision=? AND g.generation=? AND s.source='live' AND s.version=1
 AND NOT EXISTS(SELECT 1 FROM forgotten WHERE id=s.id)`, task, c.checkout, c.identity.Revision[:], c.generation).Scan(
		&h.Generation, &dirty, &consumed, &h.Source, &h.Created, &h.Expires, &p.Goal, &p.Focus, &p.Failures, &h.Turns, &h.Calls, &h.State, &workspace)
	if err != nil {
		return Handoff{}, available(err)
	}
	if !handoffClient(h.Source) || !p.Valid() || h.Expires <= c.registry.now().UnixMilli() {
		return Handoff{}, ErrDenied
	}
	switch {
	case consumed:
		h.State = "consumed"
		h.Blocker = "Decision already recorded"
		h.Next = "Check the receiving attempt"
	case dirty || h.State != "offer" || !c.unchanged(ctx, workspace):
		// Once observed, drift invalidates this generation even if bytes
		// later return to their previous values.
		if !dirty && h.State == "offer" {
			if _, err = tx.ExecContext(ctx, "UPDATE handoff_heads SET dirty=1 WHERE task=?", task); err != nil {
				return Handoff{}, err
			}
		}
		h.requireRecovery()
	default:
		h.Progress = &p
		h.Next = "Review outstanding verification"
		if p.Failures > 0 {
			h.Verification = "reported failure"
			h.Blocker = "Failing checks"
			h.Next = "Inspect failed checks"
		}
	}
	if err = c.checkHandoff(ctx, tx); err != nil {
		return Handoff{}, err
	}
	if c.registry.now().UnixMilli() >= h.Expires {
		return Handoff{}, ErrDenied
	}
	return h, nil
}

func (h *Handoff) requireRecovery() {
	h.State = "recovery"
	h.Blocker = "Work changed, unfinished or not reconciled"
	h.Next = "Inspect current work without retrying"
}

func (c Checkout) unchanged(ctx context.Context, want []byte) bool {
	got, err := project.Workspace(ctx, c.root, c.identity)
	return err == nil && bytes.Equal(got[:], want)
}

// HandoffSource is a selector, not an offer. Disclosure of progress
// requires a separate, current preview for the selected task.
type HandoffSource struct {
	Task       int64  `json:"task"`
	Session    int64  `json:"session"`
	Reconcile  bool   `json:"reconcile"`
	Client     string `json:"client"`
	Generation int64  `json:"generation"`
}

func (c Checkout) HandoffSources(ctx context.Context) ([]HandoffSource, error) {
	if !c.handoffEnabled() {
		return nil, ErrDenied
	}
	items := []HandoffSource{}
	err := c.access(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT a.task,s.id,s.client,COALESCE(h.generation,0),
 ((COALESCE(h.dirty,1)=1 OR h.consumed=1 OR COALESCE(k.state,'')<>'offer')
 AND EXISTS(SELECT 1 FROM observations o WHERE o.session=s.id
 AND json_extract(CAST(o.body AS TEXT),'$.turn')=a.turn
 AND json_extract(CAST(o.body AS TEXT),'$.kind') IN ('turn.completed','turn.interrupted','turn.failed')))
 FROM sessions s JOIN session_grants g ON g.session=s.id JOIN attempts a ON a.session=s.id
 LEFT JOIN handoff_heads h ON h.task=a.task
 LEFT JOIN checkpoints k ON k.task=h.task AND k.generation=h.generation
 AND k.session=s.id AND k.grant_id=g.generation AND k.expires>?
 WHERE s.checkout=? AND s.revision=? AND g.generation=? AND s.source='live' AND s.version=1
 AND s.client IN ('codex-cli','claude-code') AND a.declined=0 AND a.disputed=0 AND a.turn>0
 AND NOT EXISTS(SELECT 1 FROM forgotten WHERE id=s.id)
 AND EXISTS(SELECT 1 FROM callback_positions WHERE session=s.id)
 AND NOT EXISTS(SELECT 1 FROM attempts child WHERE child.parent=a.attempt
 AND (child.declined=0 OR child.turn>0 OR child.disputed=1)
 AND NOT EXISTS(SELECT 1 FROM handoff_launches l WHERE l.session=child.session AND l.decided=0 AND child.turn=0 AND child.disputed=0))
 ORDER BY s.created DESC,s.id DESC LIMIT 25`, c.registry.now().UnixMilli(), c.checkout, c.identity.Revision[:], c.generation)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item HandoffSource
			if err := rows.Scan(&item.Task, &item.Session, &item.Client, &item.Generation, &item.Reconcile); err != nil {
				return err
			}
			items = append(items, item)
		}
		if err = rows.Err(); err != nil {
			return err
		}
		return c.checkHandoff(ctx, tx)
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

// Summary renders fixed vocabulary only, including for the startup hook.
func (h Handoff) Summary() string {
	goal := ""
	if p := h.Progress; p != nil {
		goal = fmt.Sprintf(" · goal %s %s · reported failures %d", p.Goal, p.Focus, p.Failures)
	}
	blocker := ""
	if h.Blocker != "" {
		blocker = h.Blocker + ". "
	}
	return fmt.Sprintf("Task %d · generation %d · %s · status %s%s\n%d turns · %d calls · %s. %s%s.", h.Task, h.Generation, h.Source, h.State, goal, h.Turns, h.Calls, h.Verification, blocker, h.Next)
}
