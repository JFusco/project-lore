package capture

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// Do not open a transcript or deserialize tool arguments and output into
// persistence types. Hook provenance alone does not identify human input.
type hook struct {
	Session     string          `json:"session_id"`
	Turn        string          `json:"turn_id,omitempty"`
	PromptID    string          `json:"prompt_id,omitempty"`
	Name        string          `json:"hook_event_name"`
	CWD         string          `json:"cwd"`
	Source      string          `json:"source,omitempty"`
	Model       string          `json:"model,omitempty"`
	Prompt      string          `json:"prompt,omitempty"`
	Answer      string          `json:"last_assistant_message"`
	Tool        string          `json:"tool_name"`
	Item        string          `json:"tool_use_id,omitempty"`
	Agent       string          `json:"agent_id,omitempty"`
	AgentType   string          `json:"agent_type,omitempty"`
	Response    json.RawMessage `json:"tool_response"`
	Interrupted bool            `json:"is_interrupt"`
}

// Hook accepts one stdin delivery. It deliberately produces no hook reply.
func Hook(ctx context.Context, c journal.Checkout, project string, src event.Source, binding string, in io.Reader) error {
	expected, err := c.CallbackBinding(ctx, project, src)
	if err != nil || binding != expected {
		return journal.ErrDenied
	}
	h, err := readHook(in, project)
	if err != nil {
		return err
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
	return c.AcceptCallback(ctx, src, h.Session, record)
}

func readHook(in io.Reader, project string) (hook, error) {
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil {
		return hook{}, err
	}
	if len(raw) > limit {
		return hook{}, event.ErrInvalid
	}
	h, err := decodeHook(raw)
	if err != nil {
		return hook{}, err
	}
	if h.Session == "" || h.CWD != project {
		return hook{}, event.ErrInvalid
	}
	return h, nil
}

// Read exact keys. A case-insensitive struct decode could collapse two
// identities into one, including on a repeated or delegated submission.
func decodeHook(raw []byte) (hook, error) {
	f := stream.Object(raw)
	if f == nil {
		return hook{}, event.ErrInvalid
	}
	for k := range f {
		switch strings.ToLower(k) {
		case "isreplay", "is_replay", "parent_tool_use_id":
			return hook{}, journal.ErrDenied
		case "agent_id", "agent_type", "session_id", "turn_id", "prompt_id", "tool_use_id":
			if k != strings.ToLower(k) {
				return hook{}, event.ErrInvalid
			}
		}
	}
	var h hook
	for k, dst := range map[string]*string{
		"session_id": &h.Session, "turn_id": &h.Turn, "prompt_id": &h.PromptID,
		"hook_event_name": &h.Name, "cwd": &h.CWD, "source": &h.Source,
		"tool_use_id": &h.Item, "agent_id": &h.Agent, "agent_type": &h.AgentType, "tool_name": &h.Tool,
		"model": &h.Model, "prompt": &h.Prompt, "last_assistant_message": &h.Answer,
	} {
		if v := f[k]; v != nil && json.Unmarshal(v, dst) != nil {
			return hook{}, event.ErrInvalid
		}
	}
	// Unpaired surrogate escapes decode to the same replacement rune.
	// Reject lossy identity values before deriving any position keys.
	for _, id := range []string{h.Session, h.Turn, h.PromptID, h.Item, h.Agent, h.AgentType, h.Tool} {
		if strings.ContainsRune(id, utf8.RuneError) {
			return hook{}, event.ErrInvalid
		}
	}
	if v := f["is_interrupt"]; v != nil && json.Unmarshal(v, &h.Interrupted) != nil {
		return hook{}, event.ErrInvalid
	}
	h.Response = f["tool_response"]
	if h.Agent == "" && (f["agent_id"] != nil || f["agent_type"] != nil) {
		return hook{}, journal.ErrDenied
	}
	if h.Name == "SessionStart" && f["tool_use_id"] != nil {
		return hook{}, journal.ErrDenied
	}
	return h, nil
}

func (h hook) project(src event.Source) (journal.Callback, error) {
	var e journal.Callback
	if (src == event.Live("codex-cli") || src == event.Live("codex-desktop")) && h.PromptID == "" {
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
			if bytes.HasPrefix(bytes.TrimSpace(h.Response), []byte("{")) {
				failed, err := toolError(h.Response)
				if err != nil {
					return e, err
				}
				if failed {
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

// Inspect only the direct error flags. Do not project the remainder of a
// potentially large provider response or impose the hook field count on it.
func toolError(raw []byte) (bool, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	if _, err := d.Token(); err != nil {
		return false, event.ErrInvalid
	}
	seen := false
	failed := false
	for d.More() {
		key, err := d.Token()
		var value json.RawMessage
		if err != nil || d.Decode(&value) != nil {
			return false, event.ErrInvalid
		}
		k, ok := key.(string)
		if !ok {
			return false, event.ErrInvalid
		}
		if !strings.EqualFold(k, "isError") && !strings.EqualFold(k, "is_error") {
			continue
		}
		if seen || (k != "isError" && k != "is_error") {
			return false, event.ErrInvalid
		}
		seen = true
		switch string(value) {
		case "true":
			failed = true
		case "false":
		default:
			return false, event.ErrInvalid
		}
	}
	return failed, nil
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
