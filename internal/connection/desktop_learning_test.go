package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// This is a test double, never evidence from the installed application.
// Exercise the real HTTP gate, enrollment, review, publication and readback.
type desktopFixture struct {
	fault                           string
	turns, edits, approvals, copies int
	failedAt                        string
}

func (f *desktopFixture) run(ctx context.Context, root, prompt, hook, provider string, beforeSend func([]byte) error) ([]byte, error) {
	f.turns++
	id, turn := fmt.Sprint("session-", f.turns), fmt.Sprint("turn-", f.turns)
	if f.fault == "replay" {
		id = "session-1"
	}
	type obj = map[string]any
	post := func(url string, body obj, stage string) []byte {
		if f.failedAt != "" {
			return nil
		}
		raw, err := json.Marshal(body)
		if err != nil {
			f.failedAt = stage
			return nil
		}
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(raw))
		if err != nil {
			f.failedAt = stage
			return nil
		}
		switch {
		case f.fault == "account" && stage == "first":
			req.Header.Set("Authorization", "test")
		case f.fault == "cookie" && stage == "UserPromptSubmit":
			req.Header.Set("Cookie", "fixture=test")
		case f.fault == "query" && stage == "first":
			req.URL.RawQuery = "extra=test"
		case f.fault == "host" && stage == "first":
			req.Host = "unrelated.invalid"
		case f.fault == "late-key" && stage == "return":
			req.Header.Set("X-Api-Key", "test")
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			f.failedAt = stage
			return nil
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != 200 {
			f.failedAt = stage
			return nil
		}
		return data
	}
	event := func(name string, fields obj) []byte {
		fields["hook_event_name"], fields["session_id"], fields["cwd"] = name, id, root
		if name != "SessionStart" {
			fields["turn_id"] = turn
		}
		frame := obj{"client": "codex-desktop", "event": fields}
		if f.fault == "unmarked" && name == "UserPromptSubmit" {
			delete(frame, "client")
		}
		if f.fault == "substitute" && name == "PreToolUse" || f.fault == "late-client" && name == "PostToolUse" {
			frame["client"] = "codex-cli"
		}
		return post(hook, frame, name)
	}
	// A separate, private observation, never a claim from the hook.
	start := obj{
		"root": root, "thread": id, "provider": "sample", "isolated": true,
		"servers": 1, "unknown_processes": 0, "profiles": 1, "threads": 1, "turns": 0, "inferences": 0, "tools": 0,
	}
	switch f.fault {
	case "already-active":
		start["turns"], start["inferences"], start["tools"] = 1, 3, 2
	case "wrong-root":
		start["root"] = root + "-other"
	case "swapped-thread":
		start["thread"] = "other"
	case "late-activity":
		if f.turns == 3 {
			start["tools"] = 1
		}
	}
	raw, err := json.Marshal(start)
	if err != nil {
		return nil, err
	}
	confirm := func() error {
		if err := beforeSend(raw); err != nil {
			f.failedAt = "startup"
			if ctx.Err() != context.Canceled {
				f.failedAt = "startup without cancellation"
			}
			return err
		}
		return nil
	}
	if f.fault != "no-start" && f.fault != "late-start" {
		if err := confirm(); err != nil {
			return nil, err
		}
	}
	if f.fault == "repeat-start" {
		if err := confirm(); err != nil {
			return nil, err
		}
	}
	event("SessionStart", obj{"source": "startup"})
	if f.fault == "late-start" {
		if beforeSend(raw) == nil {
			f.failedAt = "late start accepted"
		}
		return nil, errConnection
	}
	if f.fault == "route" && f.failedAt == "" {
		post(hook+"/stray", obj{}, "route")
		if ctx.Err() != context.Canceled {
			f.failedAt = "route without runner cancellation"
		}
		return nil, errConnection
	}
	reply := event("UserPromptSubmit", obj{"prompt": prompt})
	block := stream.Object(stream.Object(reply)["hookSpecificOutput"]).Bounded("additionalContext", 1152)
	message := func(role, text string) obj {
		return obj{"type": "message", "role": role, "content": []obj{{"type": "input_text", "text": text}}}
	}
	inputs := []obj{message("user", "<environment_context>\n<cwd>"+root+"</cwd>\n</environment_context>"), message("user", prompt)}
	if block != "" {
		if f.turns != 3 || f.approvals != 1 || strings.Count(block, journal.LayoutAdvice) != 1 {
			return nil, errConnection
		}
		if f.fault != "missing" {
			inputs = append(inputs, message("developer", block))
			f.copies++
		}
		if f.fault == "duplicate" {
			inputs = append(inputs, message("developer", block))
			f.copies++
		}
	}
	if f.fault == "early" {
		event("PreToolUse", obj{})
		return nil, errConnection
	}
	meta := obj{"originator": "Codex Desktop", "session_id": id, "thread_id": id, "turn_id": turn}
	if f.fault == "cli" {
		meta["originator"] = "codex_exec"
	}
	request := obj{"input": inputs, "client_metadata": meta, "tools": []obj{{"type": "custom", "name": "apply_patch"}}}
	if f.fault == "" || f.fault == "host" || f.fault == "shell" {
		tools := request["tools"].([]obj)
		for _, name := range []string{"list_mcp_resources", "list_mcp_resource_templates", "read_mcp_resource", "list_agent_models", "view_image"} {
			tools = append(tools, obj{"type": "function", "name": name})
		}
		if f.fault == "shell" {
			tools = append(tools, obj{"type": "function", "name": "exec_command"})
		}
		request["tools"] = append(tools, obj{"type": "tool_search"})
	}
	first := post(provider, request, "first")
	if f.fault == "host" && ctx.Err() != context.Canceled {
		f.failedAt = "first without runner cancellation"
	}
	var call json.RawMessage
	for line := range bytes.SplitSeq(first, []byte("\n")) {
		item := stream.Object(bytes.TrimPrefix(line, []byte("data: ")))
		if item.Text("type") == "response.output_item.done" {
			call = item["item"]
		}
	}
	action := stream.Object(call)
	patch, ref := action.Bounded("input", 8192), action.Text("call_id")
	target := workFile(root)
	if ref == "" || !strings.Contains(patch, "*** Update File: "+target+"\n") {
		return nil, errConnection
	}
	tool := obj{"tool_name": "apply_patch", "tool_input": obj{"command": patch}, "tool_use_id": ref, "tool_target_is_remote": false}
	if f.fault == "written" {
		if err := os.WriteFile(target, []byte("[\n  1\n]\n"), 0600); err != nil {
			return nil, err
		}
	}
	pre := event("PreToolUse", tool)
	if stream.Object(stream.Object(pre)["hookSpecificOutput"]).Text("permissionDecision") != "allow" {
		return nil, errConnection
	}
	f.edits++
	if err := os.WriteFile(target, []byte(fmt.Sprintf("[\n  %d\n]\n", f.turns)), 0600); err != nil {
		return nil, err
	}
	result := "Exit code: 0\nWall time: 0 seconds\nOutput:\nSuccess. Updated the following files:\nM " + target + "\n"
	tool["tool_response"] = result
	event("PostToolUse", tool)
	var items []any
	for _, input := range inputs {
		items = append(items, input)
	}
	request["input"] = append(items, call, obj{"type": "custom_tool_call_output", "call_id": ref, "id": "result", "output": result})
	if f.fault == "switch" {
		meta["originator"] = "Codex"
	}
	if f.fault == "contaminated" {
		request["instructions"] = journal.LayoutAdvice
	}
	if f.fault == "return-shell" {
		request["tools"] = append(request["tools"].([]obj), obj{"type": "function", "name": "exec_command"})
	}
	post(provider, request, "return")
	stop := obj{"last_assistant_message": "done", "stop_hook_active": false}
	if f.fault == "background" {
		stop["background_tasks"] = 1
	}
	if f.fault == "crons" {
		stop["session_crons"] = 1
	}
	event("Stop", stop)
	if f.failedAt != "" || f.fault == "unsettled" {
		return nil, errConnection
	}
	if f.fault == "foreign" {
		ref = "foreign"
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	for i, status := range []string{"inProgress", "completed"} {
		item := obj{"type": "fileChange", "id": ref, "status": status, "changes": []obj{{"kind": obj{"type": "update"}, "path": target}}}
		method := []string{"item/started", "item/completed"}[i]
		if err := enc.Encode(obj{"method": method, "params": obj{"threadId": id, "turnId": turn, "item": item}}); err != nil {
			return nil, err
		}
	}
	if f.fault != "incomplete" {
		if err := enc.Encode(obj{"method": "turn/completed", "params": obj{"threadId": id, "turn": obj{"id": turn, "status": "completed", "error": nil}}}); err != nil {
			return nil, err
		}
	}
	if f.fault == "options" {
		// Read the refusal even though the listener cancels the runner.
		requestCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(requestCtx, http.MethodOptions, hook, nil)
		if err != nil {
			return nil, err
		}
		req.URL.Path = "*"
		if res, err := http.DefaultClient.Do(req); err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusBadRequest && ctx.Err() == context.Canceled {
				f.failedAt = "options"
			}
		}
	}
	return out.Bytes(), nil
}

func TestDesktopLearning(t *testing.T) {
	for _, tc := range []struct {
		fault                           string
		turns, edits, approvals, copies int
		stop                            string
	}{
		{"", 3, 3, 1, 1, ""},
		{"refuse", 2, 2, 1, 0, ""},
		{"replay", 2, 1, 0, 0, "startup"},
		{"no-start", 1, 0, 0, 0, "SessionStart"},
		{"late-start", 1, 0, 0, 0, "SessionStart"},
		{"repeat-start", 1, 0, 0, 0, "startup"},
		{"wrong-root", 1, 0, 0, 0, "startup"},
		{"swapped-thread", 1, 0, 0, 0, "SessionStart"},
		{"already-active", 1, 0, 0, 0, "startup"},
		{"late-activity", 3, 2, 1, 0, "startup"},
		{"written", 1, 0, 0, 0, "PreToolUse"},
		{"early", 1, 0, 0, 0, "PreToolUse"},
		{"cli", 1, 0, 0, 0, "first"},
		{"shell", 1, 0, 0, 0, "first"},
		{"account", 1, 0, 0, 0, "first"},
		{"cookie", 1, 0, 0, 0, "UserPromptSubmit"},
		{"query", 1, 0, 0, 0, "first"},
		{"host", 1, 0, 0, 0, "first"},
		{"route", 1, 0, 0, 0, "route"},
		{"late-key", 1, 1, 0, 0, "return"},
		{"return-shell", 1, 1, 0, 0, "return"},
		{"unmarked", 1, 0, 0, 0, "UserPromptSubmit"},
		{"substitute", 1, 0, 0, 0, "PreToolUse"},
		{"late-client", 1, 1, 0, 0, "PostToolUse"},
		{"switch", 1, 1, 0, 0, "return"},
		{"contaminated", 1, 1, 0, 0, "return"},
		{"background", 1, 1, 0, 0, "Stop"},
		{"crons", 1, 1, 0, 0, "Stop"},
		{"options", 1, 1, 0, 0, "options"},
		{"foreign", 1, 1, 0, 0, ""},
		{"incomplete", 1, 1, 0, 0, ""},
		{"unsettled", 1, 1, 0, 0, ""},
		{"missing", 3, 2, 1, 0, "first"},
		{"duplicate", 3, 2, 1, 2, "first"},
	} {
		name := tc.fault
		if name == "" {
			name = "approved"
		}
		t.Run("fixture-"+name, func(t *testing.T) {
			f := desktopFixture{fault: tc.fault}
			err := LearnDesktop(t.Context(), f.run, func() bool {
				if f.edits != 2 || f.copies != 0 {
					t.Error("approval before two unexposed edits")
				}
				f.approvals++
				return f.fault != "refuse"
			})
			if (err == nil) != (tc.fault == "") || f.turns != tc.turns || f.edits != tc.edits || f.approvals != tc.approvals || f.copies != tc.copies || f.failedAt != tc.stop {
				t.Errorf("unexpected result %+v, error %v", f, err)
			}
		})
	}
	if _, err := findClient("codex-desktop"); err == nil {
		t.Error("ordinary Desktop route is open")
	}
}
