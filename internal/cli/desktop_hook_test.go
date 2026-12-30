package cli_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func TestDesktopCallbackRecovery(t *testing.T) {
	checkout(t)
	for _, a := range [][]string{{"hooks"}, {"hook", "--binding", "DEMO_SECRET"}, {"status", "--session", "1"}, {"hooks", "--confirm", "--json"}} {
		invoke(t, 2, nil, append([]string{"desktop"}, a...)...)
	}
	for _, a := range []string{"hooks", "hook", "status"} {
		invoke(t, 0, nil, "desktop", a, "--help")
	}
	requireOK(t, os.WriteFile("lore-desktop-probe", []byte("disposable-v1\n"), 0600))
	gitStep(t, "add", "--", "lore-desktop-probe")
	gitStep(t, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "exercise")
	invoke(t, 0, nil, "enrollment", "enable", "--capture", "--conversations", "--confirm")
	settings := invoke(t, 0, nil, "desktop", "hooks", "--confirm")
	re := regexp.MustCompile(` desktop hook --binding ([a-f0-9]{64}) `)
	keys := re.FindAllStringSubmatch(settings, -1)
	if !json.Valid([]byte(settings)) || len(keys) != 6 || strings.Count(settings, `"timeout":2`) != 6 || strings.Count(settings, keys[0][1]) != 6 {
		t.Fatal("settings")
	}
	var parsed struct {
		Hooks map[string][]struct{ Hooks []struct{ Command string } }
	}
	requireOK(t, json.Unmarshal([]byte(settings), &parsed))
	checkCodexStop(t, parsed.Hooks["Stop"][0].Hooks[0].Command, " desktop hook ")
	key := keys[0][1]
	if again := invoke(t, 0, nil, "desktop", "hooks", "--confirm"); again != settings {
		t.Fatal("replaced unused binding")
	}
	requireOK(t, os.Mkdir("lore-desktop-effect", 0700))
	invoke(t, 1, nil, "desktop", "hooks", "--confirm")
	requireOK(t, os.Remove("lore-desktop-effect"))
	invoke(t, 1, nil, "desktop", "arm")
	root, err := os.Getwd()
	requireOK(t, err)
	sendHook := func(code int, name, turn string, fields map[string]any) string {
		t.Helper()
		h := map[string]any{"session_id": "DEMO_SECRET_chat", "turn_id": turn, "hook_event_name": name, "cwd": root, "transcript_path": "DEMO_SECRET_transcript"}
		for name, value := range fields {
			h[name] = value
		}
		raw, err := json.Marshal(h)
		requireOK(t, err)
		got := invoke(t, code, strings.NewReader(string(raw)), "desktop", "hook", "--binding", key)
		if code == 0 && got != "" {
			t.Fatal("unexpected reply")
		}
		return got
	}
	send := func(code int, name, turn string, fields ...string) {
		t.Helper()
		values := make(map[string]any, len(fields)/2)
		for i := 0; i < len(fields); i += 2 {
			values[fields[i]] = fields[i+1]
		}
		sendHook(code, name, turn, values)
	}
	status := func(stop bool) journal.DesktopReport {
		t.Helper()
		a := []string{"desktop", "status", "--json"}
		if stop {
			a = append(a, "--stop-reported")
		}
		var d journal.DesktopReport
		requireOK(t, json.Unmarshal([]byte(invoke(t, 0, nil, a...)), &d))
		if d.Version != 1 || d.Task == 0 || d.Session == 0 || d.DesktopRecovery == nil || d.Author != "unknown" || d.Exit != "unknown" || d.Origin != "unknown" {
			t.Fatal("invalid status")
		}
		return d
	}
	const first = "DEMO_SECRET_turn"
	const second = "DEMO_SECRET_turn2"
	send(1, "UserPromptSubmit", first, "prompt", journal.DesktopRequest)
	send(1, "SessionStart", "", "source", "resume")
	send(0, "SessionStart", "", "source", "startup")
	send(1, "SessionStart", "", "source", "startup", "session_id", "other")
	for _, key := range []string{"prompt_id", "source", "isReplay", "agent_id", "parent_tool_use_id", "tool_use_id", "cwd", "session_id"} {
		send(1, "UserPromptSubmit", first, "prompt", journal.DesktopRequest, key, "other")
	}
	before := status(false)
	if before.Bound || before.Drift || before.Trace.Cursor != 0 {
		t.Fatal(before)
	}
	invoke(t, 1, nil, "desktop", "status", "--stop-reported")
	invoke(t, 1, nil, "desktop", "recover", "--session", number(before.Session))
	send(0, "UserPromptSubmit", first, "prompt", journal.DesktopRequest)
	send(0, "UserPromptSubmit", first, "prompt", journal.DesktopRequest)
	tool := []string{"tool_name", "shell", "tool_use_id", "DEMO_SECRET_call", "tool_input", "DEMO_SECRET_args"}
	send(0, "PreToolUse", first, tool...)
	send(0, "PreToolUse", first, tool...)
	send(1, "PreToolUse", second, tool...)
	pending := status(false)
	if !pending.Bound || pending.Starts != 1 || pending.Returns != 0 || pending.Continued || pending.StopReported || pending.Trace.Cursor != 2 || len(pending.Trace.Calls) != 1 || pending.Trace.Calls[0].Response != "unknown" {
		t.Fatal(pending)
	}
	disputedTool := map[string]any{"tool_name": "mcp__fixture__tool", "tool_use_id": "DEMO_SECRET_disputed"}
	sendHook(0, "PreToolUse", first, disputedTool)
	disputedTool["tool_response"] = map[string]bool{"isError": false}
	sendHook(0, "PostToolUse", first, disputedTool)
	disputedTool["tool_response"] = map[string]bool{"isError": true}
	if diag := sendHook(1, "PostToolUse", first, disputedTool); !strings.Contains(diag, "Conflicting observation") {
		t.Fatal("contradictory return did not reach the journal")
	}

	requireOK(t, os.Mkdir("lore-desktop-effect", 0700))
	send(0, "Interrupt", first)
	stopped := status(true)
	if stopped.Interruptions != 1 || !stopped.StopReported || stopped.Resumed || stopped.Continued || !stopped.Checked || !stopped.Drift || stopped.Disputed {
		t.Fatal(stopped)
	}
	if stopped.Trace.Conflicts != 1 || len(stopped.Trace.Calls) != 2 || !stopped.Trace.Calls[1].Disputed || stopped.Trace.Calls[1].Response != "unknown" {
		t.Fatal(stopped.Trace)
	}
	send(1, "SessionStart", "", "source", "resume", "session_id", "other")
	send(0, "SessionStart", "", "source", "resume")
	send(0, "UserPromptSubmit", second, "prompt", journal.DesktopContinue)
	send(0, "PreToolUse", second, tool...)
	for range 2 {
		send(0, "PostToolUse", first, append(tool, "tool_response", "DEMO_SECRET_output")...)
	}
	send(0, "Stop", second, "last_assistant_message", "PRESENT")
	send(1, "Stop", first, "last_assistant_message", "other", "session_id", "other")
	after := status(false)
	if after.Task != before.Task || after.Session != before.Session || after.Starts != 3 || after.Returns != 2 || after.Stops != 1 || after.Interruptions != 1 || !after.Resumed || !after.Continued || !after.StopReported || !after.Drift || after.Trace.Cursor != 9 || after.Trace.Gaps != 0 {
		t.Fatal(after)
	}
	calls := after.Trace.Calls
	if len(calls) != 3 || calls[0].Turn != 1 || calls[0].Response != "ok" || calls[0].Process != "unknown" || calls[2].Turn != 2 || calls[2].Response != "unknown" {
		t.Fatal(calls)
	}
	plain := invoke(t, 0, nil, "desktop", "status")
	for _, field := range []string{"Continue callback true", "Stop callbacks 1", "Stop reported true"} {
		if !strings.Contains(plain, field) {
			t.Fatalf("status missing %q: %s", field, plain)
		}
	}
	send(1, "UserPromptSubmit", "third", "prompt", journal.DesktopContinue)
	if !status(false).Closed {
		t.Fatal("third turn kept the exercise open")
	}
	if plain := invoke(t, 0, nil, "desktop", "status"); !strings.Contains(plain, "Closed true") {
		t.Fatal("status omitted the closed exercise")
	}
	invoke(t, 0, nil, "enrollment", "pause")
	invoke(t, 1, nil, "desktop", "status")
	send(1, "Stop", first)
	invoke(t, 0, nil, "enrollment", "remove", "--confirm")
	invoke(t, 1, nil, "desktop", "status")
	send(1, "Stop", first)
}

func TestDesktopReturnIdentity(t *testing.T) {
	checkout(t)
	requireOK(t, os.WriteFile("lore-desktop-probe", []byte("disposable-v1\n"), 0600))
	gitStep(t, "add", "--", "lore-desktop-probe")
	gitStep(t, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "exercise")
	invoke(t, 0, nil, "enrollment", "enable", "--capture", "--confirm")
	settings := invoke(t, 0, nil, "desktop", "hooks", "--confirm")
	key := regexp.MustCompile(` desktop hook --binding ([a-f0-9]{64}) `).FindStringSubmatch(settings)[1]
	root, err := os.Getwd()
	requireOK(t, err)
	send := func(name, item string) {
		t.Helper()
		fields := map[string]string{"session_id": "DEMO_SECRET_chat", "hook_event_name": name, "cwd": root}
		if name == "SessionStart" {
			fields["source"] = "startup"
		} else {
			fields["turn_id"] = "DEMO_SECRET_turn"
		}
		if name == "UserPromptSubmit" {
			fields["prompt"] = journal.DesktopRequest
		}
		if item != "" {
			fields["tool_name"], fields["tool_use_id"] = "shell", item
		}
		if name == "PostToolUse" {
			fields["tool_response"] = "DEMO_SECRET_content"
		}
		raw, err := json.Marshal(fields)
		requireOK(t, err)
		invoke(t, 0, strings.NewReader(string(raw)), "desktop", "hook", "--binding", key)
	}
	send("SessionStart", "")
	send("UserPromptSubmit", "")
	send("PreToolUse", "DEMO_SECRET_A")
	send("PostToolUse", "DEMO_SECRET_B")
	send("PostToolUse", "DEMO_SECRET_B")
	for _, reason := range []string{"missing_start", "start_received_later"} {
		if reason == "start_received_later" {
			send("PreToolUse", "DEMO_SECRET_B")
		}
		var d journal.DesktopReport
		requireOK(t, json.Unmarshal([]byte(invoke(t, 0, nil, "desktop", "status", "--json")), &d))
		if d.Returns != 1 || len(d.Trace.ReturnIssues) != 1 || d.Trace.ReturnIssues[0].Reason != reason ||
			d.Trace.ReturnIssues[0].Seq != 3 || d.Trace.Calls[0].ID == d.Trace.ReturnIssues[0].Call ||
			d.Trace.Calls[0].Response != "unknown" || d.Exit != "unknown" {
			t.Fatal(d)
		}
		plain := invoke(t, 0, nil, "desktop", "status")
		if !strings.Contains(plain, "no return observed") || !strings.Contains(plain, strings.ReplaceAll(reason, "_", " ")) {
			t.Fatal(plain)
		}
	}
}
