package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/trace"
)

func checkout(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "test", "--allow-empty"}} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	return home
}

type saved struct {
	Session  int64
	Entries  []event.Entry
	Snapshot trace.Snapshot
}

func inspect(t *testing.T, id string) saved {
	t.Helper()
	var report saved
	if err := json.Unmarshal([]byte(invoke(t, 0, nil, "session", id, "--json")), &report); err != nil {
		t.Fatal(err)
	}
	return report
}

func watch(t *testing.T, data string) (string, int) {
	t.Helper()
	out := invoke(t, 0, strings.NewReader(data), "watch", "--stdin", "--json")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var header struct{ Session int64 }
	if len(lines) < 2 || json.Unmarshal([]byte(lines[0]), &header) != nil || header.Session <= 0 {
		t.Fatal(out)
	}
	return strconv.FormatInt(header.Session, 10), len(lines) - 2
}

func TestWatchRepairsPartialTailWithoutRetry(t *testing.T) {
	data, err := os.ReadFile("testdata/codex.events")
	if err != nil {
		t.Fatal(err)
	}
	home := checkout(t)
	invoke(t, 2, nil, "watch")
	invoke(t, 1, nil, "watch", "--stdin")
	invoke(t, 0, nil, "project", "approve")
	invoke(t, 2, strings.NewReader("DEMO_SECRET\n"), "watch", "--stdin")
	stream := string(data)
	cut := strings.Index(stream, "aggregated_output")
	id, _ := watch(t, stream[:cut])
	first := inspect(t, id)
	s := first.Snapshot
	if len(s.Turns) != 1 || len(s.Calls) != 1 || s.Calls[0].Exit != nil || s.UnresolvedCalls != 1 || s.Disconnects != 1 || s.Turns[0].Status != "open" {
		t.Fatal(s)
	}
	if same, n := watch(t, stream); same != id || n != 3 {
		t.Fatal(same, n)
	}
	if same, n := watch(t, stream); same != id || n != 0 {
		t.Fatal(same, n)
	}
	result := inspect(t, id)
	s = result.Snapshot
	if s.Gaps != 1 || s.Disconnects != 1 || s.UnresolvedCalls != 0 || len(s.Calls) != 1 || s.Calls[0].Exit == nil || *s.Calls[0].Exit != 7 || s.Calls[0].Response != "error" || s.Calls[0].Check != "unknown" || s.Turns[0].Status != "completed" {
		t.Fatal(s)
	}
	if first.Entries[2].ReceivedMS <= 0 || first.Entries[2].ReceivedMS != result.Entries[2].ReceivedMS {
		t.Fatal("replay changed receipt time")
	}
	err = filepath.WalkDir(home, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if bytes.Contains(b, []byte("DEMO_SECRET")) {
			t.Error("private input reached disk")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	conflict := strings.Replace(stream, "exit_code\":7", "exit_code\":0", 1)
	if code := cli.Run(t.Context(), []string{"watch", "--stdin"}, strings.NewReader(conflict), &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "Conflicting") {
		t.Fatal(code, stderr.String())
	}
	if s := inspect(t, id).Snapshot; s.Conflicts != 1 || s.Calls[0].Exit != nil || !s.Calls[0].Disputed {
		t.Fatal(s)
	}
	invoke(t, 0, nil, "project", "forget", "--confirm")
	invoke(t, 0, nil, "project", "approve")
	invoke(t, 1, nil, "session", id)
	if other, _ := watch(t, stream); other == id {
		t.Fatal("reused a forgotten session")
	}
}

func TestWatchNeverInfersExitFromCompletion(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	id, _ := watch(t, `{"type":"thread.started","thread_id":"t"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"command_execution","id":"a","status":"in_progress"}}
{"type":"item.completed","item":{"type":"command_execution","id":"a","status":"completed","exit_code":null}}
{"type":"other"}
{"type":"turn.failed","type":"turn.completed"}
`+strings.Repeat("x", 70<<10)+"\n"+`{"type":"turn.completed"}
`)
	s := inspect(t, id).Snapshot
	if len(s.Turns) != 1 || len(s.Calls) != 1 || s.Gaps != 3 || s.Turns[0].Status != "completed" || s.UnresolvedCalls != 1 || s.Calls[0].Exit != nil {
		t.Fatal(s)
	}
}
