// Package codex projects a single Codex exec stream.
package codex

import (
	"encoding/json"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/stream"
)

type projection struct {
	event.Event
	item string
}

func mark(kind string) projection { return projection{Event: event.Event{Kind: kind}} }

// One invocation starts one fresh thread. The exec stream supplies neither
// turn IDs nor a command-to-wrapper link, so never infer either from timing.
type turn struct{ started, ended bool }

func (t *turn) project(f stream.Fields) []projection {
	gap := []projection{mark("gap")}
	kind := f.Text("type")
	if kind == "turn.started" && !t.started {
		t.started = true
		return []projection{mark(kind)}
	}
	if !t.started {
		return gap
	}
	switch kind {
	case "turn.completed", "turn.failed":
		t.ended = true
		return []projection{mark(kind)}
	case "item.started", "item.updated", "item.completed":
		if t.ended && kind != "item.completed" {
			return gap
		}
		item := stream.Object(f["item"])
		switch item.Text("type") {
		case "agent_message", "reasoning":
			return nil
		case "tool_call":
			switch kind {
			case "item.started":
				return []projection{mark("wrapper.started")}
			case "item.completed":
				return []projection{mark("wrapper.returned")}
			}
			return nil
		case "command_execution":
			if id := item.Text("id"); id != "" {
				return command(kind, id, item)
			}
		}
	}
	return gap
}

func command(kind, id string, item stream.Fields) []projection {
	status := item.Text("status")
	if status == "in_progress" && kind == "item.started" {
		return []projection{{event.Event{Kind: "call.started", Op: "shell"}, id}}
	}
	if status == "in_progress" && kind == "item.updated" {
		return nil
	}
	result := map[string]string{"completed": "ok", "failed": "error", "declined": "denied"}[status]
	if kind != "item.completed" || result == "" {
		return []projection{mark("gap")}
	}
	response := projection{event.Event{Kind: "call.returned", Owner: 1, Result: result}, id}
	rows := []projection{response}
	if raw := item["exit_code"]; raw != nil && string(raw) != "null" {
		var code int
		if json.Unmarshal(raw, &code) != nil || code < 0 || code > 255 {
			return append(rows, mark("gap"))
		}
		rows = append(rows, projection{event.Event{Kind: "process.exited", Owner: 1, Exit: &code}, id})
	}
	return rows
}
