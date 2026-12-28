package capture

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
)

// Do not open a transcript or deserialize tool arguments and output into
// persistence types. Hook provenance alone does not identify human input.
type hook struct {
	Session                    string `json:"session_id"`
	Turn                       string `json:"turn_id"`
	PromptID                   string `json:"prompt_id"`
	Name                       string `json:"hook_event_name"`
	CWD, Source, Model, Prompt string
	Answer                     string          `json:"last_assistant_message"`
	Tool                       string          `json:"tool_name"`
	Item                       string          `json:"tool_use_id"`
	Agent                      string          `json:"agent_id"`
	AgentType                  string          `json:"agent_type"`
	Response                   json.RawMessage `json:"tool_response"`
	Interrupted                bool            `json:"is_interrupt"`
}

// Hook accepts one stdin delivery. It deliberately produces no hook reply.
func Hook(ctx context.Context, c journal.Checkout, project string, src event.Source, binding string, in io.Reader) error {
	expected, err := c.CallbackBinding(ctx, src)
	if err != nil || binding != expected || c.AuthorizeCapture(ctx, project, false) != nil {
		return journal.ErrDenied
	}
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil {
		return err
	}
	var h hook
	if len(raw) > limit || json.Unmarshal(raw, &h) != nil || h.Session == "" || h.CWD != project {
		return event.ErrInvalid
	}
	if h.Name == "SessionStart" {
		if h.Agent != "" || h.AgentType != "" || h.Source != "startup" && h.Source != "resume" {
			return journal.ErrDenied
		}
		_, err := c.OpenCallback(ctx, src, h.Session, h.Source == "startup")
		return err
	}
	record, err := h.project(src)
	if err != nil {
		return err
	}
	s, err := c.OpenCallback(ctx, src, h.Session, false)
	if err != nil {
		return err
	}
	return s.RecordCallback(ctx, record)
}

func (h hook) project(src event.Source) (journal.Callback, error) {
	var e journal.Callback
	if src == event.Live("codex-cli") && h.PromptID == "" {
		e.Turn = h.Turn
	}
	if src == event.Live("claude-code") && h.Turn == "" {
		e.Turn = h.PromptID
	}
	if e.Turn == "" {
		return e, event.ErrInvalid
	}
	switch h.Name {
	case "PreToolUse", "PostToolUse", "PostToolUseFailure", "PermissionDenied":
		if h.Item == "" || h.Tool == "" || h.AgentType != "" && h.Agent == "" {
			return e, event.ErrInvalid
		}
		e.Ref.Item, e.Ref.Agent = h.Item, h.Agent
		switch h.Name {
		case "PreToolUse":
			e.Kind = "call.started"
			e.Op, e.Ref.Target = operation(h.Tool)
		case "PermissionDenied":
			e.Kind = "permission.denied"
		case "PostToolUseFailure":
			e.Kind, e.Result = "call.returned", "error"
			if h.Interrupted {
				e.Result = "interrupted"
			}
		default:
			if len(h.Response) == 0 || bytes.Equal(bytes.TrimSpace(h.Response), []byte("null")) {
				return e, event.ErrInvalid
			}
			e.Kind, e.Result = "call.returned", "ok"
			// A successful callback can still carry a failed MCP response.
			var result struct {
				IsError bool `json:"isError"`
				Failed  bool `json:"is_error"`
			}
			if bytes.HasPrefix(bytes.TrimSpace(h.Response), []byte("{")) {
				if json.Unmarshal(h.Response, &result) != nil {
					return e, event.ErrInvalid
				}
				if result.IsError || result.Failed {
					e.Result = "error"
				}
			}
		}
		return e, nil
	}
	if h.Agent != "" || h.AgentType != "" || h.Item != "" {
		return e, journal.ErrDenied
	}
	switch h.Name {
	case "UserPromptSubmit":
		e.Kind, e.Model, e.Text = "turn.started", h.Model, h.Prompt
	case "Stop":
		e.Kind, e.Text = "turn.completed", h.Answer
	case "StopFailure":
		e.Kind = "turn.failed"
	case "Interrupt":
		e.Kind = "turn.interrupted"
	default:
		return e, event.ErrInvalid
	}
	return e, nil
}

// Never derive a write target, process exit or checked effect from tool prose.
func operation(name string) (string, string) {
	switch name {
	case "Bash", "shell", "exec_command", "Shell", "shell_command":
		return "shell", ""
	case "Agent", "Task", "spawn_agent":
		return "agent", ""
	}
	if strings.HasPrefix(name, "mcp__") {
		return "mcp", name
	}
	return "unsupported", ""
}
