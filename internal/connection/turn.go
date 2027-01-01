package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

type stage uint8

const (
	waiting stage = iota
	readTool
	readResult
	writeTool
	writeResult
	finished
)

type turn struct {
	desktopTask     string
	desktopStream   []byte
	step            stage
	patch           *codexPatch
	before, written []byte
	output          nativeOutput
	seen            map[string]bool
	source          journal.Repair
	ready           chan journal.Repair
	release         chan struct{}
	readID, writeID string
}

func (t *turn) admit(ctx context.Context, s *session, raw []byte) error {
	if t.step != waiting || s.phase != firstRequest || s.producer != (s.block == "") || t.seen[s.native] {
		return errConnection
	}
	if err := s.confirm(ctx, raw); err != nil {
		return err
	}
	t.seen[s.native] = true
	ticket := t.source
	if s.launch.Client == "codex-desktop" {
		if t.patch == nil {
			return errConnection
		}
		b := journal.DesktopTurn{Session: s.native, Turn: s.turn, Call: t.patch.call}
		var err error
		if s.producer {
			ticket, err = s.checkout.PrepareDesktopSource(ctx, t.desktopTask, condition(), b)
		} else {
			ticket, err = s.desktopReceipt.PrepareDesktopOutcome(ctx, "new-layout", b)
		}
		if err != nil {
			return err
		}
	} else if !s.producer {
		var err error
		ticket, err = s.receiver.PrepareOutcome(ctx, "new-layout")
		s.receiver.CloseWindow()
		if err != nil {
			return err
		}
	}
	select {
	case t.ready <- ticket:
	case <-ctx.Done():
		return errConnection
	}
	select {
	case <-t.release:
	case <-ctx.Done():
		return errConnection
	}
	t.step = readTool
	return nil
}

func (t *turn) hook(ctx context.Context, s *session, raw []byte) ([]byte, error) {
	if s.launch.Client == "codex-desktop" {
		// Only the supervising runner can label this private hook channel.
		// Native callbacks shared with the CLI cannot establish provenance.
		wrap := stream.Object(raw)
		if len(wrap) != 2 || wrap.Text("client") != s.launch.Client {
			return nil, errConnection
		}
		raw = wrap["event"]
	}
	f := stream.Object(raw)
	switch f.Text("hook_event_name") {
	case "SessionStart":
		if t.seen[f.Bounded("session_id", 256)] {
			return nil, errConnection
		}
	case "PreToolUse", "PostToolUse":
		if t.patch != nil {
			return t.patch.hook(t, s, f)
		}
		if f.Text("hook_event_name") != "PreToolUse" {
			return nil, errConnection
		}
		return t.permission(s, f)
	case "Stop":
		if t.step != finished || t.patch != nil && (string(f["stop_hook_active"]) != "false" || f.Text("last_assistant_message") != "done") {
			return nil, errConnection
		}
	}
	return s.hook(ctx, raw)
}

func (t *turn) permission(s *session, f stream.Fields) ([]byte, error) {
	for k := range f {
		switch k {
		case "session_id", "cwd", "hook_event_name", "prompt_id", "tool_name", "tool_input", "tool_use_id", "transcript_path", "permission_mode", "model", "effort", "context_window":
		default:
			return nil, errConnection
		}
	}
	id := f.Bounded("tool_use_id", 256)
	if s.phase != firstRequest || s.native == "" || id == "" || s.turn == "" || f.Bounded("session_id", 256) != s.native || f.Bounded("cwd", 4096) != s.launch.Root || f.Bounded("prompt_id", 256) != s.turn {
		return nil, errConnection
	}
	input := stream.Object(f["tool_input"])
	if input.Bounded("file_path", 4096) != workFile(s.launch.Root) {
		return nil, errConnection
	}
	switch t.step {
	case readTool:
		if f.Text("tool_name") != "Read" || len(input) != 1 || id != t.readID {
			return nil, errConnection
		}
		t.step = readResult
	case writeTool:
		if f.Text("tool_name") != "Write" || len(input) != 2 || id != t.writeID || id == t.readID {
			return nil, errConnection
		}
		text := input.Bounded("content", 65536)
		if text == "" || !json.Valid([]byte(text)) {
			return nil, errConnection
		}
		t.written = []byte(text)
		t.step = writeResult
	default:
		return nil, errConnection
	}
	return []byte(`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}`), nil
}

// A later provider call must return the sole expected tool result. It
// also cannot contradict an already accepted Read during the Write step.
func returned(raw []byte, id, priorReadID string) bool {
	var messages []json.RawMessage
	if id == "" || json.Unmarshal(stream.Object(raw)["messages"], &messages) != nil || len(messages) == 0 {
		return false
	}
	last := stream.Object(messages[len(messages)-1])
	var parts []json.RawMessage
	if last.Text("role") != "user" || json.Unmarshal(last["content"], &parts) != nil || len(parts) == 0 {
		return false
	}
	result := stream.Object(parts[0])
	if result.Text("type") != "tool_result" || result.Bounded("tool_use_id", 256) != id || (result["content"] == nil || string(result["content"]) == "null") || result["is_error"] != nil && string(result["is_error"]) != "false" {
		return false
	}
	for _, part := range parts[1:] {
		text := stream.Object(part)
		if text.Text("type") != "text" || text.Bounded("text", 1<<16) == "" {
			return false
		}
	}
	for _, message := range messages[:len(messages)-1] {
		var history []json.RawMessage
		if json.Unmarshal(stream.Object(message)["content"], &history) != nil {
			continue
		}
		for _, part := range history {
			result := stream.Object(part)
			if result.Text("type") != "tool_result" {
				continue
			}
			call := result.Bounded("tool_use_id", 256)
			if call == id || priorReadID != "" && call == priorReadID && string(result["is_error"]) == "true" {
				return false
			}
		}
	}
	return true
}

// A fixed local script exercises the real tools. It supplies the edits
// explicitly, so it cannot show that a model learned a rule.
func (t *turn) provider(ctx context.Context, s *session, w http.ResponseWriter, raw []byte) error {
	desktop := s.launch.Client == "codex-desktop"
	switch t.step {
	case waiting:
		if err := t.admit(ctx, s, raw); err != nil {
			return err
		}
		if t.patch != nil {
			t.step = writeTool
			return t.patch.issue(w, raw, desktop)
		}
		t.readID = "toolu_read"
		return toolReply(w, t.readID, "Read", workFile(s.launch.Root), "")
	case readResult:
		if !returned(raw, t.readID, "") {
			return errConnection
		}
		var formatted bytes.Buffer
		if json.Indent(&formatted, t.before, "", "  ") != nil {
			return errConnection
		}
		t.step = writeTool
		t.writeID = "toolu_write"
		return toolReply(w, t.writeID, "Write", workFile(s.launch.Root), formatted.String()+"\n")
	case writeResult:
		if t.patch != nil {
			if !s.codexRequest(raw) || !t.patch.returned(raw, desktop) || desktop && !countRequest(raw, s.launch.Prompt, s.block) {
				return errConnection
			}
		} else if !returned(raw, t.writeID, t.readID) {
			return errConnection
		}
		t.step = finished
		s.phase = stop
		return respond(w, s.launch.Client)
	default:
		return errConnection
	}
}

func toolReply(w http.ResponseWriter, id, name, path, content string) error {
	args := map[string]string{"file_path": path}
	if content != "" {
		args["content"] = content
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return err
	}

	partial, err := json.Marshal(string(raw))
	if err != nil {
		return err
	}
	events := []string{
		fmt.Sprintf(`{"type":"message_start","message":{"id":"msg_%s","type":"message","role":"assistant","content":[],"model":"claude-sonnet-4-6","stop_reason":null,"usage":{"input_tokens":5,"output_tokens":1}}}`, id),
		fmt.Sprintf(`{"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"%s","name":"%s","input":{}}}`, id, name),
		fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":%s}}`, partial),
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"tool_use","stop_sequence":null},"usage":{"output_tokens":1}}`,
		`{"type":"message_stop"}`,
	}
	return sendEvents(w, events)
}
