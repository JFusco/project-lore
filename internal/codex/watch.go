package codex

import (
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/stream"
)

type Adapter struct {
	IncludeText bool
	t           turn
	text        details
}

func (*Adapter) Source() event.Source { return event.CodexCLI() }
func (*Adapter) Header(f stream.Fields) (string, []stream.Projection) {
	if f.Text("type") != "thread.started" {
		return "", nil
	}
	return f.Text("thread_id"), nil
}
func (a *Adapter) Ended() bool { return a.t.ended }
func (a *Adapter) Next(f stream.Fields) ([]stream.Projection, error) {
	if kind := f.Text("type"); kind == "thread.started" || kind == "turn.started" && a.t.started {
		return nil, stream.ErrStream
	}
	if a.IncludeText {
		a.text.observe(f, a.t)
	}
	var rows []stream.Projection
	for _, p := range a.t.project(f) {
		r := stream.Projection{Event: p.Event}
		r.Ref.Item = p.item
		if a.IncludeText {
			r.Value = a.text.value(f, p.Kind)
		}
		rows = append(rows, r)
	}
	return rows, nil
}
