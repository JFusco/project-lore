package journal

import (
	"context"
	"database/sql"
)

// LayoutVersion pins a single operator-selected version. Neither field
// comes from the task, callback, model output or a search result.
type LayoutVersion struct {
	ID       int64
	Revision int
}

func (v LayoutVersion) matches(lessons []Lesson) bool {
	if len(lessons) != 1 || v.ID <= 0 || v.Revision <= 0 {
		return false
	}
	l := lessons[0]
	return l.ID == v.ID && l.Revision == v.Revision && l.Client == "supervised" && l.State == "approved" &&
		(l.Advice == LayoutAdvice || l.Advice == PreserveEnding)
}

// FirstLayout is for a single, independently fenced first request. A
// mismatch or insufficient budget suppresses the entire reply, including
// references. Keep this separate from fixture-only free-form rendering.
func (r *Receiver) FirstLayout(ctx context.Context, turn string, rule PromptRule, v LayoutVersion, limit int) (string, Delivery, error) {
	return r.first(ctx, turn, Intent{Rules: []PromptRule{rule}}, EnvelopePolicy{Limit: limit, Inline: true}, &v)
}

func (d Delivery) recheckLayout(ctx context.Context, tx *sql.Tx) error {
	if d.layout == nil {
		return nil
	}
	if d.rule == nil || len(d.versions) != 1 || d.versions[0] != d.layout.ID {
		return ErrDenied
	}
	current, err := d.session.parent.applicable(ctx, tx, []PromptRule{*d.rule})
	if err != nil {
		return err
	}
	if !d.layout.matches(current) {
		return ErrStale
	}
	return nil
}
