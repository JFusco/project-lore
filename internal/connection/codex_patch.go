package connection

import (
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/JFusco/project-lore/internal/stream"
)

// The operator builds the only possible edit from the fixed failing base.
// No command, file name or replacement is taken from the client.
type codexPatch struct {
	path, patch, call, output string
	after                     []byte
	first                     []json.RawMessage
}

func newPatch(path string, before []byte) (*codexPatch, error) {
	if !filepath.IsAbs(path) || strings.ContainsAny(path, "\r\n") ||
		!slices.Contains([]string{"[1]", "[2]", "[3]"}, string(before)) {
		return nil, errConnection
	}
	after := "[\n  " + string(before[1]) + "\n]\n"
	patch := "*** Begin Patch\n*** Update File: " + path + "\n@@\n-" + string(before) + "\n+" + strings.ReplaceAll(strings.TrimSuffix(after, "\n"), "\n", "\n+") + "\n*** End Patch"
	return &codexPatch{path: path, patch: patch, after: []byte(after), call: "call_" + token()[1:]}, nil
}

// Supply a single native edit only after the local provider has seen the
// first request and RunPrepared has started this exact launch.
func (p *codexPatch) issue(w http.ResponseWriter, raw []byte, desktop bool) error {
	f := stream.Object(raw)
	if p.first != nil || f["previous_response_id"] != nil || json.Unmarshal(f["input"], &p.first) != nil || len(p.first) == 0 ||
		!validCodexPatchTools(f["tools"], desktop, true) {
		return errConnection
	}
	type item struct {
		Type   string `json:"type"`
		ID     string `json:"id"`
		Call   string `json:"call_id"`
		Name   string `json:"name"`
		Status string `json:"status"`
		Input  string `json:"input"`
	}
	call := item{"custom_tool_call", "ctc_lore", p.call, "apply_patch", "in_progress", ""}
	start, err := json.Marshal(call)
	if err != nil {
		return err
	}
	call.Status, call.Input = "completed", p.patch
	end, err := json.Marshal(call)
	if err != nil {
		return err
	}
	return sendEvents(w, []string{
		`{"type":"response.created","response":{"id":"resp_patch","object":"response","status":"in_progress","output":[]}}`,
		`{"type":"response.output_item.added","item":` + string(start) + `}`,
		`{"type":"response.output_item.done","item":` + string(end) + `}`,
		`{"type":"response.completed","response":{"id":"resp_patch","object":"response","status":"completed","output":[` + string(end) + `]}}`,
	})
}

func validCodexPatchTools(raw json.RawMessage, desktop, requirePatch bool) bool {
	var tools []json.RawMessage
	if json.Unmarshal(raw, &tools) != nil || tools == nil {
		return false
	}
	patches := 0
	for _, tool := range tools {
		item := stream.Object(tool)
		switch item.Text("type") {
		case "custom":
			if item.Text("name") != "apply_patch" {
				return false
			}
			patches++
		case "function":
			name := item.Text("name")
			if name != "view_image" && !(desktop && desktopLookup(name)) {
				return false
			}
		case "tool_search":
		default:
			return false
		}
	}
	return patches == 1 || !requirePatch && patches == 0
}

// These are tool declarations in the isolated Desktop profile. The
// provider can still emit only the single operator-built apply_patch.
func desktopLookup(name string) bool {
	switch name {
	case "list_mcp_resources", "list_mcp_resource_templates", "read_mcp_resource", "list_agent_models":
		return true
	}
	return false
}

var patchTime = regexp.MustCompile(`^Wall time: [0-9]+(\.[0-9]+)? seconds$`)

func (p *codexPatch) hook(t *turn, s *session, f stream.Fields) ([]byte, error) {
	pre := f.Text("hook_event_name") == "PreToolUse"
	for key := range f {
		switch key {
		case "session_id", "turn_id", "cwd", "model", "permission_mode", "hook_event_name", "transcript_path", "tool_name", "tool_input", "tool_use_id", "tool_target_is_remote":
		case "tool_response":
			if pre {
				return nil, errConnection
			}
		default:
			return nil, errConnection
		}
	}
	input := stream.Object(f["tool_input"])
	if (s.launch.Client != "codex-cli" && s.launch.Client != "codex-desktop") || s.phase != firstRequest || s.native == "" || s.turn == "" || len(p.first) == 0 ||
		f.Bounded("session_id", 256) != s.native || f.Bounded("turn_id", 256) != s.turn || f.Bounded("cwd", 4096) != s.launch.Root ||
		f.Text("tool_use_id") != p.call || f.Text("tool_name") != "apply_patch" || string(f["tool_target_is_remote"]) != "false" ||
		len(input) != 1 || input.Bounded("command", 8192) != p.patch {
		return nil, errConnection
	}
	if s.launch.Client == "codex-desktop" {
		// A correct final file cannot establish when the worker wrote it.
		want := p.after
		if pre {
			want = t.before
		}
		got, err := snapshot(filepath.Dir(p.path))
		if err != nil || !bytes.Equal(got, want) {
			return nil, errConnection
		}
	}
	if pre && t.step == writeTool {
		t.step = writeResult
		return []byte(`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}`), nil
	}
	if pre || t.step != writeResult || p.output != "" || f.Text("hook_event_name") != "PostToolUse" {
		return nil, errConnection
	}
	out := f.Bounded("tool_response", 8192)
	lines := strings.Split(out, "\n")
	if len(lines) != 6 || lines[0] != "Exit code: 0" || !patchTime.MatchString(lines[1]) || lines[2] != "Output:" ||
		lines[3] != "Success. Updated the following files:" || lines[4] != "M "+p.path || lines[5] != "" {
		return nil, errConnection
	}
	p.output = out
	t.written = p.after
	return nil, nil
}

// The second request must carry the same inputs followed only by this
// call and its observed return. An echoed patch alone earns no credit.
func (p *codexPatch) returned(raw []byte, desktop bool) bool {
	f := stream.Object(raw)
	if desktop && f["tools"] != nil && !validCodexPatchTools(f["tools"], desktop, false) {
		return false
	}
	var items []json.RawMessage
	n := len(p.first)
	if n == 0 || p.output == "" || f["previous_response_id"] != nil || json.Unmarshal(f["input"], &items) != nil ||
		len(items) != n+2 || !slices.EqualFunc(items[:n], p.first, func(a, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
		return false
	}
	call, out := stream.Object(items[n]), stream.Object(items[n+1])
	return len(call) == 6 && call.Text("type") == "custom_tool_call" && call.Text("id") == "ctc_lore" && call.Text("name") == "apply_patch" &&
		call.Text("call_id") == p.call && call.Text("status") == "completed" && call.Bounded("input", 8192) == p.patch &&
		len(out) == 4 && out.Text("id") != "" && out.Text("type") == "custom_tool_call_output" && out.Text("call_id") == p.call && out.Bounded("output", 8192) == p.output
}
