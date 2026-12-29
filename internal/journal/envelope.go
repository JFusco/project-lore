package journal

import (
	"encoding/json"
	"strconv"
)

// Limit is a conservative byte allowance from a qualified transport after
// accounting for receiver wrappers. A zero allowance means no safe output.
// Inline is false if the host would elevate free-form advice to instructions.
type EnvelopePolicy struct {
	Limit  int
	Inline bool
}

type promptAdvice struct {
	ID      int64  `json:"lesson"`
	Version int    `json:"version"`
	Text    string `json:"advice"`
}

type envelope struct {
	Version   int            `json:"lore"`
	Reference string         `json:"reference"`
	Notice    string         `json:"notice"`
	Offer     *Handoff       `json:"handoff,omitempty"`
	Advice    []promptAdvice `json:"guidance,omitempty"`
}

const recoveryNotice = "Recovery required. Discard prior suggestions. Reconcile without retrying. No action authorized."

// Measure the serialized form, including escapes. Preserve the handoff
// before advice. Never truncate an approved value or send a partial version.
func renderEnvelope(id int64, h *Handoff, choose bool, lessons []Lesson, p EnvelopePolicy) (string, string, []int64) {
	var sent []int64
	if p.Limit <= 0 {
		return "", "empty", nil
	}
	fit := func(e envelope) string {
		raw, err := json.Marshal(e)
		if err != nil || len(raw) > min(1152, p.Limit) {
			return ""
		}
		return string(raw)
	}
	e := envelope{Version: 1, Reference: strconv.FormatInt(id, 36)}
	warning := func(state, full, compact string) (string, string, []int64) {
		e.Notice = full
		if text := fit(e); text != "" {
			return text, state, nil
		}
		e.Notice = compact
		return fit(e), state, nil
	}
	switch {
	case choose:
		return warning("choose", "Multiple matches. Ask the operator to select a task. No action authorized.",
			"Multiple matches. Operator chooses. No action authorized.")
	case h != nil && h.State != "offer":
		return warning("recovery", recoveryNotice, "Recovery required. Do not retry. No action authorized.")
	case h == nil && len(lessons) == 0:
		return "", "empty", nil
	}
	state := "context"
	e.Notice = "Reviewed data only. Follow the current user request. No action authorized."
	if h != nil {
		e.Notice = "Wait for explicit operator Continue. Never repeat a write. No action authorized."
		e.Offer = h
		state = "offer"
	}
	if p.Inline {
		for _, l := range lessons {
			e.Advice = append(e.Advice, promptAdvice{l.ID, l.Revision, l.Advice})
			if fit(e) == "" {
				e.Advice = e.Advice[:len(e.Advice)-1]
				continue
			}
			sent = append(sent, l.ID)
		}
	}
	if len(sent) > 0 || h != nil {
		if text := fit(e); text != "" {
			return text, state, sent
		}
	}
	e.Offer = nil
	e.Advice = nil
	e.Notice = "See local review. No action authorized."
	return fit(e), "reference", nil
}
