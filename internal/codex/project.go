// Package codex projects a bounded Codex exec JSON stream into local observations.
package codex

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/event"
)

var ErrStream = errors.New("invalid Codex stream")

type fields map[string]json.RawMessage

// Exact keys only. Reject duplicate fields before selecting values. Raw
// commands, messages and nested payloads never enter the observation type.
func object(line []byte) fields {
	if !utf8.Valid(line) || !json.Valid(line) {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(line))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	f := fields{}
	for d.More() {
		k, err := d.Token()
		key, ok := k.(string)
		if err != nil || !ok || f[key] != nil || len(f) >= 64 {
			return nil
		}
		var v json.RawMessage
		if d.Decode(&v) != nil {
			return nil
		}
		f[key] = v
	}
	return f
}

func (f fields) text(key string) string {
	var s string
	if len(f[key]) > 1024 || json.Unmarshal(f[key], &s) != nil || len(s) > 128 || strings.ContainsRune(s, utf8.RuneError) {
		return ""
	}
	return s
}

type projection struct {
	event.Event
	item string
}

func mark(kind string) projection { return projection{Event: event.Event{Kind: kind}} }

// One invocation starts one fresh thread. The exec stream supplies neither
// turn IDs nor a command-to-wrapper link, so never infer either from timing.
type turn struct{ started, ended bool }

func (t *turn) project(f fields) []projection {
	gap := []projection{mark("gap")}
	kind := f.text("type")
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
		item := object(f["item"])
		switch item.text("type") {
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
			if id := item.text("id"); id != "" {
				return command(kind, id, item)
			}
		}
	}
	return gap
}

func command(kind, id string, item fields) []projection {
	status := item.text("status")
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
