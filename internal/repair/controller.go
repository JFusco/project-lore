// Package repair connects an isolated operator launch to a single
// preselected verification. It never launches a model or executes a check
// from the repository. There is no import or agent-facing receipt endpoint.
package repair

import (
	"context"
	"crypto/sha256"

	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/journal"
)

// Result is witnessed by the trusted launcher in a private worker root.
// Require a fresh isolated client, confirmed exit and no remaining writer.
// The launcher must separately verify that only the selected regular file
// was touched. Neither the final message nor a quiet interval proves this.
type Result struct {
	Root    string
	Initial [32]byte
	Stream  []byte
	Content []byte
	Settled bool
}

// Launch owns the client and its descendants. Commit owns the protected
// Git checkout. It publishes the witnessed bytes with a compare-and-swap
// against the approved base and returns the digest of its own commit ID.
// Neither function accepts commands, paths or object IDs from a worker.
type Launch func(context.Context) (Result, error)
type Commit func(context.Context, []byte) ([32]byte, error)

// Run is called once by a trusted operator controller. Do not retry an
// uncertain launch or commit. A failed launch remains visible without credit.
func Run(ctx context.Context, c journal.Checkout, p journal.RepairPlan, launch Launch, commit Commit) (evidence.Outcome, error) {
	if launch == nil || commit == nil {
		return evidence.Inconclusive, journal.ErrDenied
	}
	ticket, err := c.PrepareRepair(ctx, p)
	if err != nil {
		return evidence.Inconclusive, err
	}
	return RunPrepared(ctx, ticket, launch, commit)
}

// RunPrepared finishes the original selection, including a measured
// receiver. Launch releases the waiting writer and returns its whole
// native stream. Never start a second client for an existing receipt.
func RunPrepared(ctx context.Context, ticket journal.Repair, launch Launch, commit Commit) (evidence.Outcome, error) {
	if launch == nil || commit == nil {
		return evidence.Inconclusive, journal.ErrDenied
	}
	p, err := ticket.BeginLaunch(ctx)
	if err != nil {
		return evidence.Inconclusive, err
	}
	reply, err := launch(ctx)
	var digest [32]byte
	var native journal.NativeEdit
	if err == nil && reply.Settled && reply.Content != nil {
		digest = sha256.Sum256(reply.Content)
		native, err = ticket.WitnessEdit(reply.Stream, reply.Root, digest)
	} else {
		err = journal.ErrCheck
	}
	if err != nil {
		if e := ticket.Inconclusive(ctx); e != nil {
			return evidence.Inconclusive, e
		}
		return evidence.Inconclusive, journal.ErrCheck
	}
	if err = ticket.Ready(ctx, reply.Initial); err != nil {
		if err == journal.ErrCheck {
			if closed := ticket.Inconclusive(ctx); closed != nil {
				return evidence.Inconclusive, closed
			}
		}
		return evidence.Inconclusive, err
	}
	revision, err := commit(ctx, reply.Content)
	if err != nil {
		return evidence.Inconclusive, err
	}
	return ticket.Verify(ctx, journal.Edit{
		Production: journal.Production{Session: ticket.Session(), Case: ticket.Case(), Revision: revision},
		Client:     p.Client, Task: p.Task, Target: p.Condition.Path, Digest: digest, Settled: true, Native: native,
	})
}
