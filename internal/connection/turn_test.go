package connection

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/delivery"
	"github.com/JFusco/project-lore/internal/stream"
)

func TestToolFence(t *testing.T) {
	root := t.TempDir()
	s := session{phase: firstRequest, native: "original", turn: "prompt", launch: delivery.Launch{Root: root}}
	raw := func(name, path string, change func(map[string]any)) []byte {
		input := map[string]string{"file_path": path}
		if name == "Write" {
			input["content"] = "[3]\n"
		}
		f := map[string]any{"session_id": "original", "prompt_id": "prompt", "cwd": root, "hook_event_name": "PreToolUse", "tool_input": input, "tool_use_id": name, "tool_name": name}
		if change != nil {
			change(f)
		}
		b, err := json.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	file := workFile(root)
	read, write := raw("Read", file, nil), raw("Write", file, nil)
	for _, tc := range []struct {
		name    string
		step    stage
		request []byte
	}{
		{"early", waiting, read}, {"wrong order", readTool, write}, {"repeat", readResult, read},
		{"wrong checkout target", readTool, raw("Read", filepath.Join(root, condition().Path), nil)},
		{"wrong writer", writeTool, raw("Write", file, func(m map[string]any) { m["session_id"] = "other" })},
		{"changed turn", writeTool, raw("Write", file, func(m map[string]any) { m["prompt_id"] = "later" })},
		{"wrong call", writeTool, raw("Write", file, func(m map[string]any) { m["tool_use_id"] = "unbound" })},
		{"delegated", readTool, raw("Read", file, func(m map[string]any) { m["agent_id"] = "nested" })},
		{"shell", writeTool, raw("Bash", file, nil)}, {"after write", writeResult, write},
		{"premature stop", readResult, []byte(`{"hook_event_name":"Stop"}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := turn{step: tc.step, readID: "Read", writeID: "Write"}
			if b, err := w.hook(t.Context(), &s, tc.request); err == nil || len(b) != 0 || w.step != tc.step || w.written != nil {
				t.Fatal("unexpected tool permission")
			}
		})
	}
	w := turn{step: readTool, readID: "Read", writeID: "Write"}
	for _, b := range [][]byte{read, write} {
		reply, err := w.hook(t.Context(), &s, b)
		if err != nil || stream.Object(stream.Object(reply)["hookSpecificOutput"]).Text("permissionDecision") != "allow" {
			t.Fatal("missing permission")
		}
		if b, err := w.hook(t.Context(), &s, b); err == nil || len(b) != 0 {
			t.Fatal("reused permission")
		}
		if w.step == readResult {
			w.step = writeTool
		}
	}
}

func TestProviderReturns(t *testing.T) {
	const (
		prompt     = `{"role":"user","content":"Check the JSON layout."}`
		read       = `{"type":"tool_result","tool_use_id":"r","content":"[3]"}`
		failedRead = `{"type":"tool_result","tool_use_id":"r","content":"failed","is_error":true}`
		write      = `{"type":"tool_result","tool_use_id":"w","content":"ok","is_error":false}`
		text       = `{"type":"text","text":"Continue."}`
	)
	user := func(parts ...string) string {
		return `{"role":"user","content":[` + strings.Join(parts, ",") + "]}"
	}
	for _, tc := range []struct {
		name       string
		step, want stage
		messages   []string
	}{
		{"Read return", readResult, writeTool, []string{prompt, user(read)}},
		{"Write return with Read history and trailing text", writeResult, finished, []string{prompt, user(read), user(write, text)}},
		{"duplicate earlier Read", readResult, readResult, []string{prompt, user(read), user(read)}},
		{"failed earlier Read before successful Read", readResult, readResult, []string{prompt, user(failedRead), user(read)}},
		{"duplicate Read in last message", readResult, readResult, []string{prompt, user(read, read)}},
		{"duplicate earlier Write", writeResult, writeResult, []string{prompt, user(read), user(write), user(write)}},
		{"failed earlier Read before successful Write", writeResult, writeResult, []string{prompt, user(failedRead), user(write, text)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := turn{step: tc.step, readID: "r", writeID: "w", before: []byte("[3]")}
			s := session{phase: firstRequest, launch: delivery.Launch{Client: "claude-code"}}
			reply := httptest.NewRecorder()
			raw := []byte(`{"messages":[` + strings.Join(tc.messages, ",") + "]}")
			err := w.provider(t.Context(), &s, reply, raw)
			wantPhase := firstRequest
			if tc.want == finished {
				wantPhase = stop
			}
			if w.step != tc.want || s.phase != wantPhase {
				t.Fatalf("step = %v, phase = %v, want step %v and phase %v", w.step, s.phase, tc.want, wantPhase)
			}
			if tc.want == tc.step {
				if err != errConnection || reply.Body.Len() != 0 {
					t.Fatal("invalid tool history received a provider response")
				}
			} else if err != nil || !strings.Contains(reply.Body.String(), "event: message_stop\n") {
				t.Fatal("valid tool history did not receive a complete provider response")
			}
		})
	}
}

func TestNativeTurn(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, condition().Path)
	if err := os.WriteFile(path, []byte("[3]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	name, _ := json.Marshal(path)
	const (
		start       = `{"type":"system","subtype":"hook_started","session_id":"a","hook_id":"hook","hook_event":"SessionStart"}` + "\n"
		response    = `{"type":"system","subtype":"hook_response","session_id":"a","hook_id":"hook","hook_event":"SessionStart","outcome":"success","exit_code":0}` + "\n"
		init        = `{"type":"system","subtype":"init","session_id":"a"}` + "\n"
		readReturn  = `{"type":"user","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"r","content":"[3]","is_error":false}]}}` + "\n"
		writeReturn = `{"type":"user","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"w","content":"ok"}]}}` + "\n"
		result      = `{"type":"result","session_id":"a","subtype":"success","is_error":false}` + "\n"
	)
	readStart := `{"type":"assistant","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","name":"Read","id":"r","input":{"file_path":` + string(name) + `}}]}}` + "\n"
	writeStart := `{"type":"assistant","session_id":"a","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","name":"Write","id":"w","input":{"file_path":` + string(name) + `,"content":"[3]\n"}}]}}` + "\n"
	body := init + readStart + readReturn + writeStart + writeReturn + result
	raw := start + response + body
	withField := func(record, field string) string { return "{" + field + "," + record[1:] }
	padding := `"padding":"` + strings.Repeat("x", 1<<20) + `"`
	for _, v := range []struct{ name, from, to string }{
		{"failed preamble", `"exit_code":0`, `"exit_code":1`},
		{"wrong hook", `"hook_id":"hook"`, `"hook_id":"other"`},
		{"wrong session", `"session_id":"a"`, `"session_id":"b"`},
		{"wrong Read ID", `"id":"r"`, `"id":"x"`},
		{"wrong Write ID", `"id":"w"`, `"id":"r"`},
		{"changed Write content", `"content":"[3]\n"`, `"content":"[4]\n"`},
		{"Write before Read return", readReturn + writeStart, writeStart + readReturn},
		{"failed Read return", readReturn, strings.Replace(readReturn, `"is_error":false`, `"is_error":true`, 1)},
		{"preamble agent type", start, withField(start, `"agent_type":"nested"`)},
		{"preamble parent", response, withField(response, `"parent_tool_use_id":"parent"`)},
		{"body parent", init, withField(init, `"parent_tool_use_id":"parent"`)},
		{"replayed SessionStart start", init, init + start},
		{"replayed SessionStart response", init, init + response},
		{"oversized hook start", start, withField(start, padding)},
		{"oversized hook response", response, withField(response, padding)},
	} {
		t.Run(v.name, func(t *testing.T) {
			w := turn{step: finished, readID: "r", writeID: "w", written: []byte("[3]\n")}
			altered := strings.Replace(raw, v.from, v.to, 1)
			w.output.Write([]byte(altered))
			if altered == raw || w.output.overflow {
				t.Fatal("invalid test mutation")
			}
			if w.nativeTurn(dir, "a") != nil {
				t.Fatal("unrelated native evidence accepted")
			}
		})
	}
	t.Run("null preamble parent", func(t *testing.T) {
		w := turn{step: finished, readID: "r", writeID: "w", written: []byte("[3]\n")}
		w.output.Write([]byte(withField(start, `"parent_tool_use_id":null`) + response + body))
		if got := w.nativeTurn(dir, "a"); string(got) != body {
			t.Fatal("missing native turn with null preamble parent")
		}
	})
	w := turn{step: finished, readID: "r", writeID: "w", written: []byte("[3]\n")}
	w.output.Write([]byte(raw))
	if got := w.nativeTurn(dir, "a"); string(got) != body {
		t.Fatal("missing native turn")
	}
	if err := os.WriteFile(filepath.Join(dir, "extra"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.result(dir, "a"); err == nil {
		t.Fatal("second file accepted")
	}
}
