package codex

import (
	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/stream"
)

type details struct{ reply content.Value }

func (d *details) observe(f stream.Fields, t turn) {
	if !t.started || t.ended || f.Text("type") != "item.completed" {
		return
	}
	item := stream.Object(f["item"])
	if item.Text("type") == "agent_message" {
		d.reply = item.Display("text")
	}
}

func (d details) value(f stream.Fields, kind string) content.Value {
	switch kind {
	case "turn.started":
		// Exec normally omits the prompt. Never infer it from other events.
		v := f.Display("prompt")
		model := content.Filter(f.Text("model"))
		if !model.Redacted {
			v.Model = model.Text
		}
		return v
	case "turn.completed", "turn.failed":
		v := d.reply
		usage := stream.Object(f["usage"])
		v.Input = usage.Count("input_tokens")
		v.Output = usage.Count("output_tokens")
		v.Cached = usage.Count("cached_input_tokens")
		return v
	case "call.started":
		return stream.Object(f["item"]).Display("command")
	case "call.returned":
		return stream.Object(f["item"]).Display("aggregated_output")
	}
	return content.Value{}
}
