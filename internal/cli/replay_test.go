package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/JFusco/project-lore/internal/cli"
)

func invoke(t *testing.T, code int, in io.Reader, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	got := cli.Run(t.Context(), args, in, &out, &diag)
	if got != code || code == 0 && diag.Len() != 0 || code != 0 && (out.Len() != 0 || diag.Len() == 0) || strings.Contains(diag.String()+out.String(), "DEMO_SECRET") {
		t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, got, out.String(), diag.String())
	}
	if code != 0 {
		return diag.String()
	}
	return out.String()
}

func TestStopContinueAndLateExit(t *testing.T) {
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	input, err := os.ReadFile("testdata/stop.events")
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(input), []byte("\n"))
	type snapshot struct {
		Calls []struct {
			Operation string
			Process   string
			Exit      *int
			Effect    string `json:"effect_check"`
			Checked   int    `json:"checked_on_turn"`
			ExitedOn  int    `json:"exited_on_turn"`
			Response  string `json:"tool_response"`
			WaitFor   int    `json:"wait_for"`
		}
		Turns                   []struct{ Status string }
		Unresolved              int `json:"unresolved_calls"`
		Cursor, Gaps, Conflicts int
	}
	var report struct {
		Client, Source string
		Before         snapshot `json:"before_restart"`
		Continued      snapshot `json:"after_continue"`
		Snapshot       snapshot
	}
	decode := func(out string) {
		t.Helper()
		report.Snapshot = snapshot{}
		if err := json.Unmarshal([]byte(out), &report); err != nil {
			t.Fatal(err)
		}
	}
	decode(invoke(t, 0, nil, "demo", "--json"))
	if report.Client != "codex-desktop" || report.Source != "synthetic" {
		t.Fatal("missing demo origin")
	}
	c := report.Continued
	if len(c.Calls) != 4 || c.Calls[1].Exit != nil || c.Calls[1].Effect != "passed" || c.Unresolved != 1 || c.Cursor >= report.Snapshot.Cursor {
		t.Fatal(c)
	}
	b := report.Before
	if b.Cursor != 10 || b.Unresolved != 1 || len(b.Calls) != 3 || b.Calls[1].Exit != nil || b.Calls[1].Effect != "unknown" || b.Calls[1].Process != "last_seen_running" {
		t.Fatal(b)
	}
	for _, mode := range []string{"demo", "continue", "redelivery"} {
		if mode == "continue" {
			decode(invoke(t, 0, bytes.NewReader(bytes.Join(lines[:len(lines)-1], []byte("\n"))), "replay", "--json"))
		}
		if mode == "redelivery" {
			decode(invoke(t, 0, bytes.NewReader(bytes.Repeat(input, 2)), "replay", "--json"))
		}
		s := report.Snapshot
		if len(s.Turns) != 2 || s.Turns[0].Status != "interrupted" || s.Turns[1].Status != "completed" || len(s.Calls) != 4 || s.Calls[2].WaitFor != 2 || s.Calls[2].Response != "interrupted" || s.Gaps+s.Conflicts != 0 {
			t.Fatal(mode, s)
		}
		writes := 0
		for _, c := range s.Calls {
			if c.Operation == "write" {
				writes++
			}
		}
		w := s.Calls[1]
		if writes != 1 || w.Operation != "write" || w.Effect != "passed" || w.Checked != 2 {
			t.Fatal(mode, s)
		}
		if mode == "continue" {
			if w.Exit != nil || w.Process != "last_seen_running" || s.Unresolved != 1 {
				t.Fatal(s)
			}
		} else if w.Exit == nil || *w.Exit != 1 || w.Process != "exited" || w.ExitedOn != 2 || s.Unresolved != 0 || s.Cursor != 16 {
			t.Fatal(mode, s)
		}
	}
	if files, err := os.ReadDir(scratch); err != nil || len(files) != 0 {
		t.Fatal("fixture data left behind")
	}
}

func TestReplayFailureExposesNoPartialReport(t *testing.T) {
	const first = `{"v":1,"seq":1,"turn":1,"kind":"turn.started"}` + "\n"
	for _, bad := range []string{"", strings.Repeat("x", 4096), first + "DEMO_SECRET", `{"v":1,"seq":1,"turn":1,"kind":"turn.started","prompt":"DEMO_SECRET"}`} {
		invoke(t, 2, strings.NewReader(bad), "replay", "--json")
	}
	for _, prefix := range []string{first, first + `{"v":1`} {
		invoke(t, 1, io.MultiReader(strings.NewReader(prefix), iotest.ErrReader(errors.New("DEMO_SECRET"))), "replay", "--json")
	}
	invoke(t, 2, nil, "project", "forget", "--DEMO_SECRET")
}

func TestReplayCancellationTakesPrecedenceOverLocalFailure(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	args := []string{"replay", "--json"}
	if got := invoke(t, 1, nil, args...); got != "Local journal operation failed.\n" {
		t.Fatalf("active replay diagnostic = %q", got)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out, diag bytes.Buffer
	if code := cli.Run(ctx, args, nil, &out, &diag); code != 1 || out.Len() != 0 || diag.String() != "Interrupted.\n" {
		t.Fatalf("cancelled replay: exit %d, stdout %q, stderr %q", code, out.String(), diag.String())
	}
}

// Stop can lose both process samples. A wait still identifies the action
// whose exit is missing, even when Continue independently verifies its effect.
func TestWaitWithoutProcessSamples(t *testing.T) {
	const stream = `{"v":1,"seq":1,"turn":1,"kind":"turn.started"}
{"v":1,"seq":2,"turn":1,"kind":"call.started","call":1,"op":"write","target":1}
{"v":1,"seq":3,"turn":1,"kind":"call.returned","owner":1,"call":1,"result":"ok"}
{"v":1,"seq":4,"turn":1,"kind":"call.started","call":2,"op":"wait","target":1,"wait_for":1}
{"v":1,"seq":5,"turn":1,"kind":"call.returned","owner":1,"call":2,"result":"interrupted"}
{"v":1,"seq":6,"turn":1,"kind":"turn.interrupted"}
{"v":1,"seq":7,"turn":2,"kind":"turn.started"}
{"v":1,"seq":8,"turn":2,"kind":"check.finished","owner":1,"call":1,"target":1,"result":"passed"}
{"v":1,"seq":9,"turn":2,"kind":"turn.completed"}
`
	var report struct {
		Client   string
		Snapshot struct {
			Unresolved int `json:"unresolved_calls"`
			Calls      []struct {
				HasWait bool `json:"has_wait"`
				Exit    *int
				Process string
				Effect  string `json:"effect_check"`
			}
		}
	}
	out := invoke(t, 0, strings.NewReader(stream), "replay", "--json")
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatal(err)
	}
	s := report.Snapshot
	if report.Client != "" || s.Unresolved != 1 || len(s.Calls) != 2 {
		t.Fatal(out)
	}
	write := s.Calls[0]
	if !write.HasWait || write.Exit != nil || write.Process != "unknown" || write.Effect != "passed" {
		t.Fatal(out)
	}
}
