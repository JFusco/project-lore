package repair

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
		if !witness(client, []byte(valid), "/work", "state") {
			t.Fatal(client)
		}
		for _, other := range []string{valid + "\n{}", valid + "\n" + valid, "", valid[:len(valid)-1], strings.Replace(valid, "state", "wrong", 1)} {
			if witness(client, []byte(other), "/work", "state") {
				t.Fatal("unbound edit", client)
			}
		}
	}
	for _, swap := range [][2]string{{"in_progress", "completed"}, {"completed\"", "failed\""}, {"file_change", "command_execution"}, {"update", "delete"}, {"\"x\"", "\"y\""}, {"\"exec\"", "\"other\""}, {"\"t\"", "\"m\""}} {
		if witness("codex-cli", []byte(strings.Replace(codexEdit, swap[0], swap[1], 1)), "/work", "state") {
			t.Fatal(swap)
		}
	}
	for _, swap := range [][2]string{{"null", "\"child\""}, {"false", "true"}, {"Edit", "Bash"}, {"\"x\"", "\"y\""}, {"success", "failed"}, {"\"a\"", "\"b\""}} {
		if witness("claude-code", []byte(strings.Replace(claudeEdit, swap[0], swap[1], 1)), "/work", "state") {
			t.Fatal(swap)
		}
	}
}

func TestWitnessID(t *testing.T) {
	const end = `{"type":"turn.completed"}`
	withMessage := func(id string) string {
		return strings.TrimSuffix(codexEdit, end) + `{"type":"item.completed","item":{"type":"agent_message","id":"` + id + `"}}` + "\n" + end
	}
	if !witness("codex-cli", []byte(withMessage("m")), "/work", "state") {
		t.Fatal("distinct message rejected")
	}
	for _, conflicting := range []string{strings.ReplaceAll(codexEdit, `"t"`, `"x"`), withMessage("x"), withMessage("t")} {
		if witness("codex-cli", []byte(conflicting), "/work", "state") {
			t.Error("shared item ID accepted")
		}
	}
}
