package journal

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"sync/atomic"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/project"
	"github.com/JFusco/project-lore/internal/trace"
)

// Sender belongs to the trusted operator supervising one fresh root.
// It has no constructor from a task number, transcript or terminal receipt.
type Sender struct {
	session  Session
	turn     [32]byte
	progress Progress
	used     atomic.Bool
	planned  *writePlan
	pending  atomic.Pointer[terminalProof]
}

// Settlement comes from the independent writer supervisor. Count the
// complete original observation stream, including both turn boundaries,
// and sample the workspace after all writers have settled. Never derive
// these facts from the callback, a model reply or process exit alone.
type Settlement struct {
	WriteItem      string // independently observed original item, if one edit was planned
	WritersSettled bool
	Observations   int64
	Workspace      [32]byte
}

// StartHandoff records the first callback and pins the bounded description
// before the operator permits work. It cannot adopt a resumed attempt.
func (s Session) StartHandoff(ctx context.Context, initial Callback, p Progress, change *project.FileChange) (*Sender, error) {
	if !s.parent.handoffEnabled() || !s.source.IsLive() || !handoffClient(s.source.Client) ||
		!p.Valid() || initial.Kind != "turn.started" || !validKey(initial.Turn) {
		return nil, ErrDenied
	}
	var plan *writePlan
	err := s.access(ctx, func(tx *sql.Tx) error {
		var fresh bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM attempts a
 WHERE a.session=? AND a.parent=0 AND a.turn=0 AND a.high=0 AND a.declined=0 AND a.disputed=0
 AND NOT EXISTS(SELECT 1 FROM observations WHERE session=a.session)
 AND NOT EXISTS(SELECT 1 FROM receiver_gaps WHERE session=a.session)
 AND NOT EXISTS(SELECT 1 FROM first_requests WHERE session=a.session))`, s.id).Scan(&fresh)
		if err != nil {
			return err
		}
		if !fresh {
			return ErrDenied
		}
		if change != nil {
			stamp, err := project.ExpectedWorkspace(ctx, s.parent.root, s.parent.identity, *change)
			if err != nil {
				return err
			}
			plan = &writePlan{change.Path, stamp}
		}
		return s.recordCallback(ctx, tx, initial)
	})
	if err != nil {
		return nil, err
	}
	return &Sender{session: s, turn: sha256.Sum256([]byte(initial.Turn)), progress: p, planned: plan}, nil
}

type terminalProof struct {
	Settlement
	key        []byte
	planned    *writePlan
	recovering bool
	expires    int64
}

// Finish automatically saves the initial checkpoint. Commit capture first
// so a failed checkpoint cannot erase the terminal observation. Never retry
// a write to recover from missing or uncertain evidence.
func (sender *Sender) Finish(ctx context.Context, end Callback, proof Settlement) (Handoff, error) {
	if sender == nil || !sender.used.CompareAndSwap(false, true) || !validKey(end.Turn) ||
		sha256.Sum256([]byte(end.Turn)) != sender.turn ||
		(end.Kind != "turn.completed" && end.Kind != "turn.failed" && end.Kind != "turn.interrupted") {
		return Handoff{}, ErrDenied
	}
	s := sender.session
	if err := s.RecordCallback(ctx, end); err != nil {
		return Handoff{}, err
	}
	bound := terminalProof{Settlement: proof, key: s.callbackKey(end.Turn, end.Kind, "", ""), planned: sender.planned}
	h, err := s.parent.saveHandoff(ctx, s.id, 0, sender.progress, end.Kind == "turn.completed" && proof.WritersSettled, &bound)
	if err == nil && h.State == "recovery" && sender.planned != nil && end.Kind == "turn.interrupted" {
		bound.Settlement = Settlement{}
		bound.expires = h.Expires
		sender.pending.Store(&bound)
	}
	return h, err
}

// Reconcile accepts one independently witnessed late result after an
// interruption. A lost capability, failed check or stale generation leaves
// recovery in place. No observation or prior checkpoint is rewritten.
func (sender *Sender) Reconcile(ctx context.Context, proof Settlement) (Handoff, error) {
	if sender == nil {
		return Handoff{}, ErrDenied
	}
	bound := sender.pending.Swap(nil)
	if bound == nil {
		return Handoff{}, ErrDenied
	}
	bound.Settlement = proof
	bound.recovering = true
	s := sender.session
	return s.parent.saveHandoff(ctx, s.id, 1, sender.progress, proof.WritersSettled, bound)
}

type writePlan struct {
	path     string
	expected [32]byte
}

// Only one specific shape can use the planned edit exception. The source
// trace still reports its own interruption and unknown callback effect.
// Verify the start and response against the same turn, item and target.
func (b terminalProof) eligible(ctx context.Context, tx *sql.Tx, s Session, facts trace.Snapshot, high int64) (bool, error) {
	var seq int64
	err := tx.QueryRowContext(ctx, "SELECT seq FROM callback_positions WHERE session=? AND turn=1 AND identifier=?", s.id, b.key).Scan(&seq)
	if err != nil {
		return false, available(err)
	}
	if len(facts.Turns) != 1 || !b.recovering && seq != facts.Cursor {
		return false, ErrStale
	}
	if facts.Cursor != b.Observations || facts.Cursor < high || facts.Gaps != 0 || facts.Conflicts != 0 {
		return false, nil
	}
	if b.planned == nil {
		return b.WriteItem == "" && cleanHandoffFacts(facts, high), nil
	}
	if !validKey(b.WriteItem) || b.Workspace != b.planned.expected || facts.Cursor != 4 || len(facts.Calls) != 1 {
		return false, nil
	}
	if b.recovering {
		if seq != 3 || facts.Turns[0].Status != "interrupted" {
			return false, nil
		}
	} else if seq != 4 || facts.Turns[0].Status != "completed" {
		return false, nil
	}
	ref := LiveRef{Reference: Reference{Item: b.WriteItem, Target: b.planned.path}}
	e := event.Event{Turn: 1, Kind: "call.started"}
	keys, err := s.liveKeys(e, ref)
	if err != nil {
		return false, err
	}
	if err = s.resolveKeys(ctx, tx, &e, keys, true); err != nil {
		return false, err
	}
	call := facts.Calls[0]
	if call.Operation != "write" || call.ID != e.Call || call.Target != e.Target || call.Agent != 0 || call.Disputed || call.Response != "ok" || call.HasWait || call.WaitFor != 0 {
		return false, nil
	}
	entries, err := readEntries(ctx, tx, s.scope())
	if err != nil {
		return false, err
	}
	if len(entries) != 4 || entries[0].Event.Kind != "turn.started" || entries[1].Event.Kind != "call.started" {
		return false, nil
	}
	result := entries[2].Event
	if b.recovering {
		result = entries[3].Event
	}
	return result.Kind == "call.returned" && result.Owner == 1 && result.Call == e.Call, nil
}
