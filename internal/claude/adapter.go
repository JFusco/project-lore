// Package claude projects complete Claude Code stream-json messages.
// Delta frames, progress updates and private reasoning supply no evidence.
package claude

import (
	"encoding/json"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/stream"
)

type Adapter struct {
	IncludeText bool
	session     string
	ended       bool
	// Permission denials have no parent ID. Join only unambiguous starts.
	uses map[string]use
}
type use struct {
	agent, name string
	ambiguous   bool
}

func (*Adapter) Source() event.Source { return event.ClaudeCode() }
func (a *Adapter) Ended() bool        { return a.ended }

func (a *Adapter) Header(f stream.Fields) (string, []stream.Projection) {
	if f.Text("type") != "system" || f.Text("subtype") != "init" {
		return "", nil
	}
	a.session = f.Text("session_id")
	a.uses = make(map[string]use)
	start := stream.Mark("turn.started")
	if a.IncludeText {
		start.Value = model(f)
	}
	return a.session, []stream.Projection{start}
}

func gap() []stream.Projection { return []stream.Projection{stream.Mark("gap")} }

func (a *Adapter) Next(f stream.Fields) ([]stream.Projection, error) {
	if f == nil {
		return gap(), nil
	}
	if f.Text("session_id") != a.session || a.ended {
		return nil, stream.ErrStream
	}
	switch f.Text("type") {
	case "system":
		switch f.Text("subtype") {
		case "init":
			return nil, stream.ErrStream
		case "hook_started":
			return []stream.Projection{stream.Mark("hook.started")}, nil
		case "hook_response":
			return []stream.Projection{stream.Mark("hook.returned")}, nil
		case "status":
			if string(f["status"]) == "null" || f.Text("status") == "compacting" {
				return nil, nil
			}
		case "thinking_tokens":
			// Only the progress envelope observed on the same session.
			// Unknown fields may carry other events and must leave a gap.
			if len(f) == 6 && f.Text("uuid") != "" && f.Count("estimated_tokens") != nil && f.Count("estimated_tokens_delta") != nil {
				return nil, nil
			}
		case "hook_progress":
			return nil, nil
		}
	case "rate_limit_event":
		switch stream.Object(f["rate_limit_info"]).Text("status") {
		case "allowed", "allowed_warning", "rejected":
			return nil, nil
		}
	case "stream_event", "tool_progress":
		return nil, nil
	case "assistant", "user":
		return a.message(f), nil
	case "result":
		return a.finish(f), nil
	}
	return gap(), nil
}

// Bound the expansion of a single envelope, including arrays of denials.
func blocks(raw json.RawMessage) ([]json.RawMessage, bool) {
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil || list == nil || len(list) > 128 {
		return nil, false
	}
	return list, true
}

func (a *Adapter) message(f stream.Fields) []stream.Projection {
	if string(f["isReplay"]) == "true" {
		return nil
	}
	if string(f["aborted"]) == "true" || f["error"] != nil {
		return gap()
	}
	parent := f.Text("parent_tool_use_id")
	if parent == "" && string(f["parent_tool_use_id"]) != "null" {
		return gap()
	}
	msg := stream.Object(f["message"])
	role := f.Text("type")
	if msg == nil || msg["role"] != nil && msg.Text("role") != role {
		return gap()
	}
	raw := msg["content"]
	if len(raw) > 0 && raw[0] == '"' {
		return nil
	}
	list, ok := blocks(raw)
	if !ok {
		return gap()
	}
	var rows []stream.Projection
	for _, raw := range list {
		b := stream.Object(raw)
		kind := b.Text("type")
		switch {
		case kind == "text" || kind == "thinking" || kind == "redacted_thinking":
			continue
		case kind == "tool_use" && role == "assistant":
			rows = append(rows, a.start(b, parent))
		case kind == "tool_result" && role == "user":
			rows = append(rows, a.result(b, parent))
		default:
			rows = append(rows, stream.Mark("gap"))
		}
	}
	return rows
}

func (a *Adapter) finish(f stream.Fields) []stream.Projection {
	sub := f.Text("subtype")
	isError := string(f["is_error"])
	if sub == "" || (isError != "false" && isError != "true") {
		return gap()
	}
	status := "turn.failed"
	if sub == "success" && isError == "false" {
		status = "turn.completed"
	}
	var rows []stream.Projection
	if raw := f["permission_denials"]; raw != nil {
		denials, ok := blocks(raw)
		if !ok {
			rows = gap()
		}
		for _, d := range denials {
			f := stream.Object(d)
			id := f.Text("tool_use_id")
			match, found := a.uses[id]
			if !found || match.ambiguous || match.name != f.Text("tool_name") {
				rows = append(rows, stream.Mark("gap"))
				continue
			}
			denied := stream.Mark("permission.denied")
			denied.Owner = 1
			denied.Ref.Item, denied.Ref.Agent = id, match.agent
			rows = append(rows, denied)
		}
	}
	end := stream.Mark(status)
	if a.IncludeText {
		end.Value = reply(f)
	}
	a.ended = true
	return append(rows, end)
}
