package cli_test

import (
	"bytes"
	"encoding/json"
	"io"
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
		cmd := exec.Command("git", args...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		if b, err := cmd.CombinedOutput(); err != nil {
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

type failingWatchOutput struct {
	bytes.Buffer
	failOn       string
	failedWrites int
}

func (w *failingWatchOutput) Write(p []byte) (int, error) {
	if w.failedWrites > 0 || bytes.Contains(p, []byte(w.failOn)) {
		w.failedWrites++
		return 0, io.ErrClosedPipe
	}
	return w.Buffer.Write(p)
}

func TestWatchRecoversAfterOutputFailure(t *testing.T) {
	const stream = `{"type":"thread.started","thread_id":"test"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"command_execution","id":"a","status":"in_progress"}}
{"type":"item.completed","item":{"type":"command_execution","id":"a","status":"completed","exit_code":0}}
{"type":"turn.completed"}
`
	for _, tc := range []struct {
		name, failOn   string
		replayReceipts int
	}{
		{"header", `"client":"codex-cli"`, 5},
		{"call receipt", `"kind":"call.started"`, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkout(t)
			invoke(t, 0, nil, "project", "approve")
			out := &failingWatchOutput{failOn: tc.failOn}
			var stderr bytes.Buffer
			if code := cli.Run(t.Context(), []string{"watch", "--stdin", "--json"}, strings.NewReader(stream), out, &stderr); code != 1 || out.failedWrites == 0 {
				t.Fatalf("exit %d, failed writes %d, stderr %q", code, out.failedWrites, stderr.String())
			}
			var partialID string
			if tc.name == "header" {
				if out.failedWrites != 1 || out.Len() != 0 {
					t.Fatal("wrote to the failed header sink again")
				}
			} else {
				var header saved
				if err := json.NewDecoder(out).Decode(&header); err != nil || header.Session <= 0 {
					t.Fatalf("missing session header: %v", err)
				}
				partialID = strconv.FormatInt(header.Session, 10)
				s := inspect(t, partialID).Snapshot
				if s.Disconnects != 1 || s.UnresolvedCalls != 1 || len(s.Calls) != 1 || s.Calls[0].Operation != "shell" || s.Calls[0].Exit != nil || s.Calls[0].Response != "unknown" {
					t.Fatal(s)
				}
			}
			id, receipts := watch(t, stream)
			if receipts != tc.replayReceipts || partialID != "" && id != partialID {
				t.Fatal(id, receipts)
			}
			report := inspect(t, id)
			s := report.Snapshot
			if len(report.Entries) != 6 || s.Disconnects != 1 || s.Conflicts != 0 || len(s.Turns) != 1 || s.Turns[0].Status != "completed" || len(s.Calls) != 1 || s.Calls[0].Exit == nil || *s.Calls[0].Exit != 0 || s.UnresolvedCalls != 0 {
				t.Fatal(s)
			}
		})
	}
}

func TestWatchRejectsSecondTurnOnReplay(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	const stream = `{"type":"thread.started","thread_id":"test"}
{"type":"turn.started"}
{"type":"turn.completed"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"command_execution","id":"a","status":"in_progress"}}
`
	var id int64
	for _, wantReceipts := range []int{3, 0} {
		var out, stderr bytes.Buffer
		if code := cli.Run(t.Context(), []string{"watch", "--stdin", "--json"}, strings.NewReader(stream), &out, &stderr); code != 2 {
			t.Fatalf("exit %d, stderr %q", code, stderr.String())
		}
		var header saved
		if bytes.Count(out.Bytes(), []byte("\n")) != 1+wantReceipts {
			t.Fatal(out.String())
		}
		if err := json.NewDecoder(&out).Decode(&header); err != nil || header.Session <= 0 || id != 0 && id != header.Session {
			t.Fatalf("unexpected session %d: %v", header.Session, err)
		}
		id = header.Session
		report := inspect(t, strconv.FormatInt(id, 10))
		s := report.Snapshot
		if len(report.Entries) != 3 || len(s.Turns) != 1 || s.Turns[0].Status != "completed" || s.Disconnects != 1 || len(s.Calls) != 0 {
			t.Fatal(s)
		}
	}
}

func TestWatchKeepsInLimitRecordsWithReadAhead(t *testing.T) {
	const streamLimit = 16 << 20
	const lineLimit = 64 << 10
	const start = `{"type":"thread.started","thread_id":"test"}
{"type":"turn.started"}
`
	const ignored = `{"type":"item.completed","item":{"type":"agent_message"}}`
	padding := ignored + strings.Repeat(" ", lineLimit-len(ignored)-1) + "\n"
	prefix := start + strings.Repeat(padding, streamLimit/lineLimit-1)
	const call = `{"type":"item.started","item":{"type":"command_execution","id":"a","status":"in_progress"}}` + "\n"
	const end = `{"type":"turn.completed"}`
	// The final newline is byte 16 MiB + 1. Both final records fit in one refill.
	overflow := end + strings.Repeat(" ", streamLimit-len(prefix)-len(call)-len(end)) + "\n"
	for _, tc := range []struct {
		name string
		tail io.Reader
	}{
		{"together", strings.NewReader(call + overflow)},
		{"split", io.MultiReader(strings.NewReader(call), strings.NewReader(overflow))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkout(t)
			invoke(t, 0, nil, "project", "approve")
			in := io.MultiReader(strings.NewReader(prefix), tc.tail)
			var out, stderr bytes.Buffer
			if code := cli.Run(t.Context(), []string{"watch", "--stdin", "--json"}, in, &out, &stderr); code != 2 {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			var header saved
			if err := json.NewDecoder(&out).Decode(&header); err != nil || header.Session <= 0 {
				t.Fatalf("missing session header: %v", err)
			}
			report := inspect(t, strconv.FormatInt(header.Session, 10))
			s := report.Snapshot
			if len(report.Entries) != 3 || len(s.Turns) != 1 || s.Turns[0].Status != "open" || len(s.Calls) != 1 || s.Calls[0].Operation != "shell" || s.UnresolvedCalls != 1 || s.Disconnects != 1 {
				t.Fatal(s)
			}
		})
	}
}
