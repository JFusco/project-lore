package journal

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/JFusco/project-lore/internal/event"
)

// Attempt is an operator projection, never execution or evidence authority.
type Attempt struct {
	Prompt       *PromptStatus    `json:"prompt,omitempty"`
	Desktop      *DesktopRecovery `json:"desktop,omitempty"`
	Task         int64            `json:"task"`
	ID           int64            `json:"id"`
	Parent       int64            `json:"parent,omitempty"`
	Disputed     bool             `json:"disputed,omitempty"`
	Gap          bool             `json:"gap,omitempty"`
	Declined     bool             `json:"declined,omitempty"`
	OmittedTurns int64            `json:"omitted_turns,omitempty"`
	Exchanges    []Exchange       `json:"exchanges,omitempty"`
}

func (s Session) attempt(ctx context.Context, tx *sql.Tx, entries []event.Entry) (*Attempt, error) {
	if s.source == desktopSource() {
		return s.desktopAttempt(ctx, tx)
	}
	if !s.source.IsLive() {
		return nil, nil
	}
	if s.parent.generation == 0 || !s.parent.options.Capture {
		return nil, ErrDenied
	}
	var a Attempt
	var last, high int64
	err := tx.QueryRowContext(ctx, `SELECT a.task,a.attempt,a.parent,a.declined,a.turn,a.disputed,a.high,
 EXISTS(SELECT 1 FROM receiver_gaps WHERE session=a.session) FROM attempts a
 JOIN tasks t ON t.id=a.task WHERE a.session=? AND t.checkout=?`, s.id, s.parent.checkout).Scan(&a.Task, &a.ID, &a.Parent, &a.Declined, &last, &a.Disputed, &high, &a.Gap)
	if err != nil {
		return nil, available(err)
	}
	a.Prompt, err = s.promptStatus(ctx, tx)
	if err != nil {
		return nil, err
	}
	a.Gap = a.Gap || high > int64(len(entries))
	if last > maxExchanges {
		var callbacks bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM callback_positions WHERE session=?)", s.id).Scan(&callbacks); err != nil {
			return nil, err
		}
		if callbacks {
			a.OmittedTurns = last - maxExchanges
		}
	}
	var turn int64
	conflicts := make(map[int64]bool)
	for _, r := range entries {
		if r.Event.Kind == "turn.started" {
			turn++
			if turn != r.Event.Turn {
				return nil, errIncomplete
			}
			conflicts[turn] = r.Conflicted
		}
	}
	if turn != last || (a.Declined && turn > 0) {
		return nil, errIncomplete
	}
	rows, err := tx.QueryContext(ctx, `SELECT turn,context,request,reply,disputed FROM exchanges WHERE session=? ORDER BY id`, s.id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		x := Exchange{ID: int64(len(a.Exchanges) + 1)}
		var meta, req, reply []byte
		if err := rows.Scan(&x.Turn, &meta, &req, &reply, &x.Disputed); err != nil {
			return nil, err
		}
		if x.Turn < 1 || x.Turn > last || json.Unmarshal(meta, &x.Dispatch) != nil || !x.Dispatch.valid() {
			return nil, errIncomplete
		}
		x.Disputed = a.Disputed || x.Disputed || conflicts[x.Turn]
		for _, part := range []struct {
			body []byte
			m    *Message
		}{{req, &x.Request}, {reply, &x.Reply}} {
			switch {
			case x.Disputed:
				part.m.State = "disputed"
			case part.body == nil:
				part.m.State = "missing"
			case json.Unmarshal(part.body, part.m) != nil:
				return nil, errIncomplete
			case !s.parent.options.Conversations && part.m.Value != nil:
				return nil, ErrDenied
			}
		}
		a.Exchanges = append(a.Exchanges, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &a, nil
}
