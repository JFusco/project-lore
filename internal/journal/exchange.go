package journal

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

const maxExchanges = 128
const sonnet46 = "claude-sonnet-4-6"

// Dispatch describes a single model invocation, including a delegated CLI.
// The controller supplies the same key for both sides and a new key for
// every retry. Neither prompt similarity nor stage names identify a call.
type Dispatch struct {
	Workflow string `json:"workflow"`
	Client   string `json:"client"`
	Role     string `json:"role"`
	Stage    string `json:"stage"`
	Origin   string `json:"origin"`
}

func (d Dispatch) valid() bool {
	return slices.Contains([]string{"review-plan", "review-implementation", "conversation", "other"}, d.Workflow) &&
		slices.Contains([]string{"codex-cli", "claude-code", "codex-desktop", "other-cli"}, d.Client) &&
		slices.Contains([]string{"assistant", "reviewer", "researcher", "coordinator", "implementer"}, d.Role) &&
		slices.Contains([]string{"conversation", "research", "plan", "review", "adjudicate", "repair", "recheck"}, d.Stage) &&
		slices.Contains([]string{"interactive", "generated", "tool", "delegated", "unknown"}, d.Origin)
}

type Message struct {
	Kind  string         `json:"kind"`
	Model string         `json:"model,omitempty"`
	State string         `json:"state"`
	Value *content.Value `json:"value,omitempty"`
}

type Exchange struct {
	Dispatch
	ID       int64   `json:"id"`
	Turn     int64   `json:"turn"`
	Request  Message `json:"request"`
	Reply    Message `json:"reply"`
	Disputed bool    `json:"disputed,omitempty"`
}

// Only the actual dispatched display text or the extracted user-visible
// value belongs here. A referenced canonical packet is never dereferenced.
// Models on requests are requested, models on replies are observed.
func (s Session) message(kind, model, text, origin string) Message {
	m := Message{Kind: kind}
	switch model {
	case "", sonnet46, "claude-opus-5-6", "claude-fable-5-2", "gpt-6.3-astra", "gpt-6.2-sol":
		m.Model = model
	default:
		m.Model = "unknown"
	}
	switch {
	case kind == "unsupported":
		m.State = "unsupported"
	case text == "":
		m.State = "missing"
	case !s.parent.options.Conversations:
		m.State = "withheld"
	case len(text) > 1<<20:
		m.State = "omitted"
	case origin == "tool" && (kind == "dispatch" || kind == "prompt" || kind == "reference"):
		m.State = "redacted"
	default:
		v := content.Conversation(text)
		switch {
		case v.Redacted:
			m.State = "redacted"
		case v.Text == "":
			m.State = "missing"
		case v.Truncated:
			m.State = "truncated"
			m.Value = &v
		default:
			m.State = "available"
			m.Value = &v
		}
	}
	return m
}

// RecordMessage accepts either side first. Model messages use their own
// identity, never the tool cursor, and cannot settle an action or a turn.
func (s Session) RecordMessage(ctx context.Context, turn int64, key string, d Dispatch, side, kind, model, text string) error {
	return s.access(ctx, func(tx *sql.Tx) error {
		return s.recordMessage(ctx, tx, turn, key, d, side, kind, model, text)
	})
}

func (s Session) recordMessage(ctx context.Context, tx *sql.Tx, turn int64, key string, d Dispatch, side, kind, model, text string) error {
	if !s.source.IsLive() {
		return ErrDenied
	}
	request := side == "request"
	if !validKey(key) || turn < 1 || !d.valid() || (!request && side != "reply") ||
		!(kind == "unsupported" || request && (kind == "prompt" || kind == "dispatch" || kind == "reference") ||
			!request && (kind == "answer" || kind == "structured" || kind == "refusal")) {
		return event.ErrInvalid
	}
	m := s.message(kind, model, text, d.Origin)
	meta, _ := json.Marshal(d)
	identity := fingerprint(s.source, s.id, nil, "exchange-v1:", strconv.FormatInt(turn, 10)+":"+key)

	if err := s.checkObservationSize(ctx, tx); err != nil {
		return err
	}
	var current int64
	if err := tx.QueryRowContext(ctx, "SELECT turn FROM attempts WHERE session=? AND declined=0 AND disputed=0", s.id).Scan(&current); err != nil {
		return available(err)
	}
	if turn > current {
		return ErrGap
	}
	var id int64
	var oldMeta, req, reply []byte
	var disputed bool
	err := tx.QueryRowContext(ctx, `SELECT id,context,request,reply,disputed FROM exchanges WHERE session=? AND identity=?`, s.id, identity).Scan(&id, &oldMeta, &req, &reply, &disputed)
	if errors.Is(err, sql.ErrNoRows) {
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM exchanges WHERE session=?", s.id).Scan(&count); err != nil {
			return err
		}
		if count >= maxExchanges {
			return event.ErrInvalid
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO exchanges(session,turn,identity,context) VALUES(?,?,?,?) RETURNING id`, s.id, turn, identity, meta).Scan(&id)
		oldMeta = meta
	}
	if err != nil {
		return err
	}
	if disputed {
		return ErrConflict
	}
	old := reply
	if request {
		old = req
	}
	sameContext := bytes.Equal(oldMeta, meta)
	var previous Message
	if old != nil && sameContext {
		if m.State == "missing" {
			return nil
		}
		if err := json.Unmarshal(old, &previous); err != nil {
			previous = Message{}
		}
		// Older writers stored Sonnet as unknown. Compare the rest of
		// the message exactly and leave a matching stored side intact.
		if m.Model == sonnet46 && previous.Model == "unknown" && previous.State != "missing" {
			m.Model = previous.Model
		}
		// A replay cannot reveal text omitted by the original budget check.
		if previous.State == "omitted" && m.Value != nil {
			m.State, m.Value = "omitted", nil
		}
	}
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if !sameContext || old != nil && previous.State != "missing" {
		if sameContext && bytes.Equal(old, body) {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "UPDATE exchanges SET disputed=1,request=NULL,reply=NULL WHERE id=?", id); err != nil {
			return err
		}
		return ErrConflict
	}
	if m.Value != nil {
		var size int
		if err := tx.QueryRowContext(ctx, `SELECT coalesce(sum(coalesce(length(request),0)+coalesce(length(reply),0)),0) FROM exchanges WHERE session=?`, s.id).Scan(&size); err != nil {
			return err
		}
		if size-len(old)+len(body) > 65536 {
			m.State, m.Value = "omitted", nil
			body, err = json.Marshal(m)
			if err != nil {
				return err
			}
		}
	}
	if request {
		req = body
	} else {
		reply = body
	}
	if _, err := tx.ExecContext(ctx, "UPDATE exchanges SET request=?,reply=? WHERE id=?", req, reply, id); err != nil {
		return err
	}
	r := s.parent.registry
	if err := s.markActivity(ctx, tx); err != nil {
		return err
	}
	return trim(ctx, tx, r.limit, s.id)
}
