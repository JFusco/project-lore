package codex

import (
	"encoding/json"

	"github.com/JFusco/project-lore/internal/content"
)

// Codex exec does not normally echo the user's request. Accept it only when
// the input producer supplies an explicit prompt on the turn start.
func display(f fields, name string) content.Value {
	var value string
	if json.Unmarshal(f[name], &value) != nil {
		return content.Value{}
	}
	return content.Filter(value)
}

func tokens(f fields, key string) *uint32 {
	var n *uint32
	if json.Unmarshal(f[key], &n) != nil {
		return nil
	}
	return n
}

type details struct{ reply content.Value }

func (d *details) observe(f fields, t turn) {
	if !t.started || t.ended || f.text("type") != "item.completed" {
		return
	}
	item := object(f["item"])
	if item.text("type") == "agent_message" {
		d.reply = display(item, "text")
	}
}

func (d details) value(f fields, kind string) content.Value {
	switch kind {
	case "turn.started":
		v := display(f, "prompt")
		model := content.Filter(f.text("model"))
		if !model.Redacted {
			v.Model = model.Text
		}
		return v
	case "turn.completed", "turn.failed":
		v := d.reply
		usage := object(f["usage"])
		v.Input = tokens(usage, "input_tokens")
		v.Output = tokens(usage, "output_tokens")
		v.Cached = tokens(usage, "cached_input_tokens")
		return v
	case "call.started":
		return display(object(f["item"]), "command")
	case "call.returned":
		return display(object(f["item"]), "aggregated_output")
	}
	return content.Value{}
}
