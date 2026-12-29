package journal

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

// LiveRef is provided by the trusted recorder. Native identifiers never
// enter the observation. Owner and turn are local ordinal numbers.
type LiveRef struct {
	Reference
	WaitFor string
}

// RecordLive has no input pipe, hooks or automatic retry. The adapter must
// give the same receipt its original sequence across collector restarts.
func (s Session) RecordLive(ctx context.Context, e event.Event, ref LiveRef) (bool, error) {
	if !s.source.IsLive() || s.parent.generation == 0 || !s.parent.options.Capture {
		return false, ErrDenied
	}
	keys, err := s.liveKeys(e, ref)
	if err != nil {
		return false, err
	}
	_, inserted, err := s.record(ctx, e, keys, 0, content.Value{})
	return inserted, err
}

func (s Session) liveKeys(e event.Event, ref LiveRef) (streamKeys, error) {
	if e.Call != 0 || e.Agent != 0 || e.WaitFor != 0 || e.Target != 0 || e.Kind == "check.finished" {
		return streamKeys{}, event.ErrInvalid
	}
	for _, v := range []string{ref.Item, ref.Agent, ref.WaitFor} {
		if v != "" && !validKey(v) {
			return streamKeys{}, event.ErrInvalid
		}
	}
	if len(ref.Target) > 4096 || ref.Agent != "" && ref.Item == "" {
		return streamKeys{}, event.ErrInvalid
	}
	turn := e.Turn
	if e.Owner != 0 {
		turn = e.Owner
	}
	var keys streamKeys
	if ref.Item != "" {
		// Length prefix the parent identity. Parallel child calls and reused
		// item IDs on a later turn live in different namespaces.
		name := strconv.FormatInt(turn, 10) + ":" + strconv.Itoa(len(ref.Agent)) + ":" + ref.Agent
		key := func(item string) []byte { return fingerprint(s.source, s.id, nil, "live-item:", name+item) }
		keys.call = key(ref.Item)
		if ref.WaitFor != "" {
			keys.wait = key(ref.WaitFor)
		}
		if ref.Agent != "" && e.Kind == "call.started" {
			keys.agent = fingerprint(s.source, s.id, nil, "live-agent:", ref.Agent)
		}
	} else if ref.WaitFor != "" {
		return streamKeys{}, event.ErrInvalid
	}
	if ref.Target != "" {
		keys.target = fingerprint(s.source, s.id, nil, "live-target:", ref.Target)
	}
	return keys, nil
}

var errMissingPrefix = fmt.Errorf("missing live prefix: %w", ErrGap)

// recordingTurn gates both position assignment and direct live writes.
// A held receiver must not allocate a position or invalidate the checkpoint
// on a missing prefix before the operator has decided.
func (s Session) recordingTurn(ctx context.Context, tx *sql.Tx) (int64, error) {
	var turn int64
	var undecided bool
	err := tx.QueryRowContext(ctx, `SELECT a.turn, EXISTS(SELECT 1 FROM handoff_launches l WHERE l.session=a.session AND l.decided=0)
 FROM attempts a WHERE a.session=? AND a.declined=0 AND a.disputed=0`, s.id).Scan(&turn, &undecided)
	if err != nil {
		return 0, available(err)
	}
	if undecided {
		return 0, fmt.Errorf("handoff awaiting Continue: %w", ErrDenied)
	}
	return turn, nil
}

// A turn must be staged before its first tool action. A receipt for a
// previous sequence is compared with its original, never staged again.
func (s Session) advanceTurn(ctx context.Context, tx *sql.Tx, e event.Event, last int64) error {
	turn, err := s.recordingTurn(ctx, tx)
	if err != nil {
		return err
	}
	if e.Seq <= last {
		return nil
	}
	if e.Seq != last+1 {
		// The missing prefix may arrive later. Preserve a warning without
		// accepting this payload, moving the cursor or assigning any aliases.
		if _, err := tx.ExecContext(ctx, "UPDATE attempts SET high=max(high,?) WHERE session=?", e.Seq, s.id); err != nil {
			return err
		}
		return errMissingPrefix
	}
	if e.Kind == "turn.started" {
		if e.Turn != turn+1 {
			return ErrGap
		}
		_, err = tx.ExecContext(ctx, "UPDATE attempts SET turn=? WHERE session=?", e.Turn, s.id)
		return err
	}
	if turn == 0 || e.Turn > turn {
		return ErrGap
	}
	return nil
}
