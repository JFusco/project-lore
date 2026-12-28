package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func TestEnrollmentMarkerConflict(t *testing.T) {
	home := checkout(t)
	root, err := os.Getwd()
	requireOK(t, err)
	marker := filepath.Join(root, ".git", "lore-enrollment-v1")
	const foreign = "foreign marker contents"
	requireOK(t, os.WriteFile(marker, []byte(foreign), 0600))

	diag := invoke(t, 1, nil, "enrollment", "enable", "--confirm", "--json")
	if !strings.Contains(diag, "Enrollment marker conflict. Inspect ownership before enabling again.") ||
		strings.Contains(diag, root) || strings.Contains(diag, home) || strings.Contains(diag, foreign) {
		t.Fatal(diag)
	}
	got, err := os.ReadFile(marker)
	requireOK(t, err)
	if string(got) != foreign {
		t.Fatal("foreign marker changed")
	}
	invoke(t, 1, nil, "project", "status")
}

func TestEnrollmentExplicitLessonReadsWithOptionsOff(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "enrollment", "enable", "--capture", "--confirm")
	session, _ := watch(t, codexTask)
	draft := propose(t, session, "Keep price in cents.")
	approved := lessons(t, reviewBody(draft, "Keep integer amounts."), "draft", "approve", "--id", number(draft.ID))[0]
	invoke(t, 0, nil, "enrollment", "enable", "--confirm")

	id := number(approved.ID)
	if got := lessons(t, pricing, "lesson", "search"); len(got) != 1 || got[0] != approved {
		t.Fatal(got)
	}
	if got := lessons(t, "", "lesson", "show", "--id", id); len(got) != 1 || got[0] != approved {
		t.Fatal(got)
	}
	input := initMCP + `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_memory","arguments":{"id":` + id + `}}}` + "\n"
	dec := json.NewDecoder(strings.NewReader(invoke(t, 0, strings.NewReader(input), "mcp", "serve")))
	var init, reply mcpAnswer
	requireOK(t, dec.Decode(&init))
	requireOK(t, dec.Decode(&reply))
	var got struct{ Lessons []journal.Lesson }
	requireOK(t, json.Unmarshal(reply.Result.StructuredContent, &got))
	if reply.ID != 2 || reply.Result.IsError || reply.Error != nil || len(got.Lessons) != 1 || got.Lessons[0] != approved {
		t.Fatal(reply)
	}
}

func TestEnrollmentLifecycle(t *testing.T) {
	home := checkout(t)
	for _, args := range [][]string{{"enable"}, {"enable", "--confirm", "extra"}, {"remove"}, {"pause", "--text"}, {"preview", "--confirm"}} {
		invoke(t, 2, nil, append([]string{"enrollment"}, args...)...)
	}
	invoke(t, 0, nil, "enrollment", "enable", "--help")
	status := func(want string, args ...string) journal.Enrollment {
		t.Helper()
		got := invoke(t, 0, nil, append(append([]string{"enrollment"}, args...), "--json")...)
		var result struct {
			Version int
			Live    *bool
			journal.Enrollment
		}
		if json.Unmarshal([]byte(got), &result) != nil || result.Version != 1 || result.Live == nil || *result.Live || result.State != want || strings.Contains(got, home) {
			t.Fatal(got)
		}
		return result.Enrollment
	}
	status("absent", "status")
	if s := status("preview", "preview"); s.Options != (journal.Options{}) {
		t.Fatal(s)
	}
	if files, err := os.ReadDir(home); err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
	marker := ".git/lore-enrollment-v1"
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("preview installed marker")
	}
	hook := ".git/hooks/pre-commit"
	if err := os.MkdirAll(".git/hooks", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	s := status("enabled", "enable", "--capture", "--handoff", "--confirm")
	if s.Options != (journal.Options{Capture: true, Handoff: true}) || s != status("enabled", "status") {
		t.Fatal(s)
	}
	invoke(t, 1, strings.NewReader(codexTask), "watch", "--stdin", "--details", "--json")
	status("paused", "pause")
	invoke(t, 1, nil, "project", "status")
	if s = status("enabled", "enable", "--injection", "--confirm"); s.Options != (journal.Options{Injection: true}) {
		t.Fatal(s)
	}
	status("removed", "remove", "--confirm")
	invoke(t, 1, nil, "project", "status")
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("marker remains")
	}
	if b, err := os.ReadFile(hook); err != nil || string(b) != "preserve" {
		t.Fatal("unowned hook changed")
	}
}

func TestEnrollmentConversationPermission(t *testing.T) {
	checkout(t)
	check := func(want bool, args ...string) {
		t.Helper()
		got := invoke(t, 0, nil, append(append([]string{"enrollment"}, args...), "--json")...)
		var result struct {
			Live *bool
			journal.Enrollment
		}
		requireOK(t, json.Unmarshal([]byte(got), &result))
		if result.Live == nil || *result.Live || result.Options.Conversations != want || !want && strings.Contains(got, "conversations") {
			t.Fatal(got)
		}
	}
	check(true, "preview", "--capture", "--conversations")
	check(false, "status")
	check(false, "enable", "--capture", "--text", "--confirm")
	check(true, "enable", "--capture", "--conversations", "--confirm")
	check(true, "status")
	check(false, "enable", "--confirm")
}
