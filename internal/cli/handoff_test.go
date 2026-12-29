package cli_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func handoffSource(t *testing.T) journal.HandoffSource {
	t.Helper()
	checkout(t)
	invoke(t, 0, nil, "enrollment", "enable", "--handoff", "--capture", "--confirm")
	config := invoke(t, 0, nil, "capture", "hooks", "--client", "codex-cli")
	binding := regexp.MustCompile("--binding ([a-f0-9]+)").FindStringSubmatch(config)
	if len(binding) != 2 {
		t.Fatal("binding unavailable")
	}
	wd, err := os.Getwd()
	requireOK(t, err)
	for _, name := range []string{"SessionStart", "UserPromptSubmit", "Stop"} {
		raw := fmt.Sprintf(`{"cwd":%q,"source":"startup","session_id":"sender","turn_id":"first","hook_event_name":%q,"prompt":"DEMO_SECRET","last_assistant_message":"DEMO_SECRET"}`, wd, name)
		invoke(t, 0, strings.NewReader(raw), "capture", "hook", "--client", "codex-cli", "--binding", binding[1])
	}
	var result struct{ Sources []journal.HandoffSource }
	requireOK(t, json.Unmarshal([]byte(invoke(t, 0, nil, "handoff", "list", "--json")), &result))
	if len(result.Sources) != 1 {
		t.Fatal(result)
	}
	return result.Sources[0]
}

func TestHandoffReadOnly(t *testing.T) {
	invoke(t, 0, nil, "handoff", "save", "--help")
	invoke(t, 2, nil, "handoff", "preview", "--task", "0")
	s := handoffSource(t)
	save := []string{"handoff", "save", "--session", number(s.Session), "--expected", "0", "--focus", "tests", "--failures", "2", "--reconciled", "--goal"}
	invoke(t, 2, nil, append(save, "repair")...)
	invoke(t, 2, nil, append(save, "DEMO_SECRET", "--confirm")...)
	invoke(t, 0, nil, append(save, "repair", "--confirm")...)
	invoke(t, 1, nil, append(save, "repair", "--confirm")...)
	preview := invoke(t, 0, nil, "handoff", "preview", "--task", number(s.Task), "--json")
	input := initMCP + fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"handoff_get","arguments":{"task":%d}}}`+"\n", s.Task)
	result := invoke(t, 0, strings.NewReader(input), "mcp", "serve")
	var a mcpAnswer
	d := json.NewDecoder(strings.NewReader(result))
	requireOK(t, d.Decode(&a))
	requireOK(t, d.Decode(&a))
	if a.ID != 2 || a.Result.IsError || len(a.Result.Content) != 1 || strings.TrimSpace(preview) != string(a.Result.StructuredContent) || a.Result.Content[0].Text != strings.TrimSpace(preview) || !strings.Contains(preview, "reported failure") {
		t.Fatal(result)
	}
	invoke(t, 0, nil, "enrollment", "pause")
	invoke(t, 1, nil, "handoff", "preview", "--task", number(s.Task))
}

func TestHandoffLaunch(t *testing.T) {
	s := handoffSource(t)
	if !s.Reconcile {
		t.Fatal("Stop should request reconciliation")
	}
	invoke(t, 0, nil, "handoff", "save", "--session", number(s.Session), "--expected", "0", "--focus", "storage", "--goal", "repair", "--reconciled", "--confirm")
	args := []string{"--task", number(s.Task), "--generation", "1", "--client", "claude-code", "--confirm"}
	launch := func(code int, command string) string {
		return invoke(t, code, nil, append([]string{"handoff", command}, args...)...)
	}
	invoke(t, 2, nil, "handoff", "prepare", "--task", number(s.Task), "--client", "claude-code", "--generation", "1")
	launch(1, "continue")
	settings := launch(0, "prepare")
	match := regexp.MustCompile("--binding ([a-f0-9]+)").FindStringSubmatch(settings)
	if len(match) != 2 {
		t.Fatal("no launch settings")
	}
	wd, err := os.Getwd()
	requireOK(t, err)
	call := func(code int, fields string) string {
		input := fmt.Sprintf(`{"cwd":%q,"session_id":"receiver",%s}`, wd, fields)
		return invoke(t, code, strings.NewReader(input), "handoff", "hook", "--client", "claude-code", "--binding", match[1])
	}
	startup := `"hook_event_name":"SessionStart","source":"startup"`
	call(1, startup+`,"agent_id":"child"`)
	call(1, startup+`,"agent_type":"review"`)
	call(1, startup+`,"cwd":"DEMO_SECRET"`)
	call(1, `"hook_event_name":"SessionStart","source":"resume"`)
	result := call(0, startup)
	if !strings.Contains(result, "repair storage") || len(result) > 900 {
		t.Fatal(result)
	}
	for _, fields := range []string{startup, `"hook_event_name":"SessionStart","source":"resume"`, `"hook_event_name":"SessionStart","source":"compact"`, `"hook_event_name":"UserPromptSubmit","prompt":"DEMO_SECRET"`} {
		if msg := call(0, fields); msg != "" {
			t.Fatal("replayed", msg)
		}
	}
	requireOK(t, os.WriteFile("late", []byte("data"), 0600))
	notice := call(0, `"hook_event_name":"UserPromptSubmit","prompt":"Continue"`)
	if !strings.Contains(notice, "recovery") || strings.Contains(notice, "storage") {
		t.Fatal(notice)
	}
	launch(1, "continue")
	launch(0, "decline")
	launch(1, "continue")
}
