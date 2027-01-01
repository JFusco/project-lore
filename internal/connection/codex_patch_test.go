package connection

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/delivery"
)

func TestCodexPatch(t *testing.T) {
	s := session{native: "session", turn: "turn", phase: firstRequest, launch: delivery.Launch{Root: "/project", Client: "codex-cli"}}
	patch := func() *codexPatch {
		p, err := newPatch(workFile(s.launch.Root), []byte("[1]"))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	const first = `{"input":[{"role":"user"}],"tools":[{"type":"custom","name":"apply_patch"}]}`
	for _, bad := range []string{
		strings.Replace(first, `"tools":[`, `"tools":[{"type":"function","name":"list_mcp_resources"},`, 1),
		strings.Replace(first, "apply_patch", "exec_command", 1),
		strings.Replace(first, `"tools":`, `"previous_response_id":"old","tools":`, 1),
		strings.Replace(first, `"tools":[`, `"tools":[{"type":"function","name":"exec_command"},`, 1),
	} {
		w := httptest.NewRecorder()
		if patch().issue(w, []byte(bad), false) == nil || w.Body.Len() != 0 {
			t.Fatal("issued edit for incompatible profile")
		}
	}
	p := patch()
	if err := p.issue(httptest.NewRecorder(), []byte(first), false); err != nil {
		t.Fatal(err)
	}
	marshal := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	receipt := "Exit code: 0\nWall time: 0 seconds\nOutput:\nSuccess. Updated the following files:\nM " + p.path + "\n"
	hook := func(name string, extra map[string]any) []byte {
		f := map[string]any{"hook_event_name": name, "cwd": s.launch.Root, "session_id": s.native, "turn_id": s.turn, "tool_name": "apply_patch", "tool_use_id": p.call, "tool_target_is_remote": false, "tool_input": map[string]string{"command": p.patch}}
		if name == "PostToolUse" {
			f["tool_response"] = receipt
		}
		for k, v := range extra {
			f[k] = v
		}
		return marshal(f)
	}
	turn := turn{patch: p, step: writeTool}
	refuse := func(raw []byte) {
		t.Helper()
		if b, e := turn.hook(t.Context(), &s, raw); e == nil || len(b) != 0 {
			t.Fatal("accepted invalid tool evidence")
		}
	}
	refuse(hook("PostToolUse", nil))
	for _, name := range []string{"PreToolUse", "PostToolUse"} {
		for _, change := range []map[string]any{
			{"session_id": "other"}, {"turn_id": "other"}, {"agent_id": "child"}, {"tool_name": "Bash"},
			{"tool_use_id": "other"}, {"tool_target_is_remote": true}, {"tool_input": map[string]string{"command": p.patch + "\n"}},
			{"tool_response": strings.Replace(receipt, "code: 0", "code: 1", 1)}, {"tool_response": receipt + "M other\n"},
		} {
			refuse(hook(name, change))
		}
		if _, err := turn.hook(t.Context(), &s, hook(name, nil)); err != nil {
			t.Fatal(err)
		}
		refuse(hook(name, nil))
	}
	call := map[string]any{"type": "custom_tool_call", "id": "ctc_lore", "call_id": p.call, "status": "completed", "name": "apply_patch", "input": p.patch}
	result := map[string]any{"type": "custom_tool_call_output", "id": "output", "call_id": p.call, "output": receipt}
	body := string(marshal(map[string]any{"input": []any{map[string]string{"role": "user"}, call, result}}))
	if !p.returned([]byte(body), false) {
		t.Fatal("valid return missing")
	}
	for _, swap := range [][2]string{
		{"user", "other"}, {p.call, "other"}, {`"id":"ctc_lore"`, `"id":"different"`}, {"apply_patch", "other"}, {"completed", "failed"},
		{"Updated", "Failed"}, {"*** Begin Patch", "*** Abort"}, {`"type":"custom_tool_call_output"`, `"is_error":true,"type":"custom_tool_call_output"`},
	} {
		if bad := strings.Replace(body, swap[0], swap[1], 1); bad == body || p.returned([]byte(bad), false) {
			t.Errorf("false return for %q", swap[1])
		}
	}
}

func TestCodexNativeTurn(t *testing.T) {
	p := codexPatch{path: "/work/sample.json", output: "ok"}
	header := `{"type":"thread.started","thread_id":"a"}` + "\n"
	trustWarning := func(id string) string {
		return `{"type":"item.completed","item":{"id":"` + id + `","type":"error","message":"` + hookTrustWarning + `","severity":"warning"}}`
	}
	warning, secondWarning := trustWarning("w"), trustWarning("w2")
	body := `{"type":"turn.started"}
{"type":"item.started","item":{"type":"file_change","id":"x","status":"in_progress","changes":[{"kind":"update","path":"/work/sample.json"}]}}
{"type":"item.completed","item":{"type":"file_change","id":"x","status":"completed","changes":[{"kind":"update","path":"/work/sample.json"}]}}
{"type":"item.completed","item":{"type":"agent_message","id":"answer","text":"done"}}
{"type":"turn.completed","usage":{}}
`
	raw := header + warning + "\n" + secondWarning + "\n" + body
	want := strings.TrimSuffix(header+body, "\n")
	if string(p.nativeTurn([]byte(raw), "a")) != want {
		t.Fatal("missing native update")
	}
	for _, swap := range [][2]string{
		{"thread.started", "thread.resumed"}, {hookTrustWarning, "unknown warning"}, {"warning\"}", "error\"}"},
		{`"thread_id":"a"`, `"thread_id":"different"`}, {`"turn.started"`, `"turn.started","agent_id":"child"`},
		{"file_change", "command_execution"}, {"in_progress", "failed"}, {"sample.json", "other.json"},
		{`"id":"x"`, `"id":"other"`}, {`"kind":"update"`, `"kind":"add"`},
		{"turn.completed", "turn.failed"}, {body, body + body},
		{`"id":"w2"`, `"id":"w"`}, {secondWarning, secondWarning + "\n" + trustWarning("w3")},
	} {
		if bad := strings.Replace(raw, swap[0], swap[1], 1); bad == raw || p.nativeTurn([]byte(bad), "a") != nil {
			t.Errorf("false witness after changing %q", swap[0])
		}
	}

	const lineLimit = 1 << 20
	belowLimit := warning + strings.Repeat(" ", lineLimit-1-len(warning))
	if padded := strings.Replace(raw, warning, belowLimit, 1); string(p.nativeTurn([]byte(padded), "a")) != want {
		t.Error("rejected trust warning one byte below the line limit")
	}
	if padded := strings.Replace(raw, warning, belowLimit+" ", 1); p.nativeTurn([]byte(padded), "a") != nil {
		t.Error("accepted trust warning at the line limit")
	}
}
