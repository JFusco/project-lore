package journal

import (
	"strings"
	"testing"
)

const codexEdit = `{"type":"thread.started","thread_id":"a"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"tool_call","id":"t","tool":"exec"}}
{"type":"item.started","item":{"type":"file_change","id":"x","status":"in_progress","changes":[{"kind":"update","path":"state"}]}}
{"type":"item.completed","item":{"type":"file_change","id":"x","status":"completed","changes":[{"kind":"update","path":"state"}]}}
{"type":"item.completed","item":{"type":"tool_call","id":"t","tool":"exec"}}
{"type":"turn.completed"}`

const claudeEdit = `{"type":"system","subtype":"init","session_id":"a"}
{"type":"assistant","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"x","name":"Edit","input":{"file_path":"/work/state"}}]}}
{"type":"user","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"x","is_error":false}]}}
{"type":"result","session_id":"a","subtype":"success","is_error":false}`

func TestWitness(t *testing.T) {
	for client, valid := range map[string]string{"codex-cli": codexEdit, "claude-code": claudeEdit} {
		if !witness(client, []byte(valid), "/work", "state", testSession) {
			t.Fatal(client)
		}
		for _, other := range []string{valid + "\n{}", valid + "\n" + valid, "", valid[:len(valid)-1], strings.Replace(valid, "state", "wrong", 1)} {
			if witness(client, []byte(other), "/work", "state", testSession) {
				t.Fatal("unbound edit", client)
			}
		}
	}
	for _, swap := range [][2]string{{"in_progress", "completed"}, {"completed\"", "failed\""}, {"file_change", "command_execution"}, {"update", "delete"}, {"\"x\"", "\"y\""}, {"\"exec\"", "\"other\""}, {"\"t\"", "\"m\""}} {
		if witness("codex-cli", []byte(strings.Replace(codexEdit, swap[0], swap[1], 1)), "/work", "state", testSession) {
			t.Fatal(swap)
		}
	}
	for _, swap := range [][2]string{{"null", "\"child\""}, {"false", "true"}, {"Edit", "Bash"}, {"\"x\"", "\"y\""}, {"success", "failed"}, {"\"a\"", "\"b\""}} {
		if witness("claude-code", []byte(strings.Replace(claudeEdit, swap[0], swap[1], 1)), "/work", "state", testSession) {
			t.Fatal(swap)
		}
	}

	const hooks = `{"type":"system","subtype":"hook_started","hook_id":"prepare","session_id":"a"}
{"type":"system","subtype":"hook_response","hook_id":"prepare","session_id":"a"}`
	withHooks := strings.Replace(claudeEdit, "\n", "\n"+hooks+"\n", 1)
	if !witness("claude-code", []byte(withHooks), "/work", "state", testSession) {
		t.Fatal("hook receipts prevented a valid edit witness")
	}
	lines := strings.Split(claudeEdit, "\n")
	secondWrite := strings.ReplaceAll(strings.Join(lines[1:3], "\n"), `"x"`, `"y"`)
	for name, invalid := range map[string]string{
		"gap":          strings.Replace(withHooks, "hook_started", "unknown", 1),
		"delegated":    strings.Replace(withHooks, "null", `"child"`, 1),
		"second write": strings.Replace(withHooks, lines[3], secondWrite+"\n"+lines[3], 1),
		"foreign hook": strings.Replace(withHooks, hooks, strings.Replace(hooks, `"a"`, `"b"`, 1), 1),
	} {
		if witness("claude-code", []byte(invalid), "/work", "state", testSession) {
			t.Errorf("hook-bearing stream accepted %s", name)
		}
	}
}

func TestWitnessID(t *testing.T) {
	const end = `{"type":"turn.completed"}`
	withMessage := func(id string) string {
		return strings.TrimSuffix(codexEdit, end) + `{"type":"item.completed","item":{"type":"agent_message","id":"` + id + `"}}` + "\n" + end
	}
	if !witness("codex-cli", []byte(withMessage("m")), "/work", "state", testSession) {
		t.Fatal("distinct message rejected")
	}
	for _, conflicting := range []string{strings.ReplaceAll(codexEdit, `"t"`, `"x"`), withMessage("x"), withMessage("t")} {
		if witness("codex-cli", []byte(conflicting), "/work", "state", testSession) {
			t.Error("shared item ID accepted")
		}
	}
}

func witness(client string, raw []byte, root, target string, accepts func(string) bool) bool {
	var proof NativeEdit
	return proof.witness(client, raw, root, target, accepts)
}

func testSession(id string) bool { return id == "a" }

func TestWitnessNotice(t *testing.T) {
	const notice = `{"type":"system","subtype":"thinking_tokens","session_id":"a","uuid":"notice","estimated_tokens":12,"estimated_tokens_delta":7}`
	valid := func(frame string) bool {
		turn := strings.Replace(claudeEdit, "\n", "\n"+frame+"\n", 1)
		return witness("claude-code", []byte(turn), "/work", "state", testSession)
	}
	if !valid(notice) {
		t.Fatal("same-session token progress hid a completed edit")
	}
	for _, change := range [][2]string{
		{`"a"`, `"b"`}, {`"notice"`, "null"}, {"thinking_tokens", "unknown"},
		{`:12`, `:-1`}, {`:7`, `:null`}, {`:7`, `:"7"`}, {`:7`, `:1.5`},
		{`,"estimated_tokens_delta":7`, ""}, {`"uuid":`, `"message":{},"uuid":`},
	} {
		if valid(strings.Replace(notice, change[0], change[1], 1)) {
			t.Errorf("accepted unexpected progress frame %q", change)
		}
	}
}
