package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestDemoSurvivesRestart(t *testing.T) {
	sandbox := t.TempDir()
	t.Setenv("TMPDIR", sandbox)
	var out bytes.Buffer
	if err := run(t.Context(), []string{"demo", "--json"}, nil, &out); err != nil {
		t.Fatal(err)
	}
	var r report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	b, a := r.Checkpoint, r.Snapshot
	if !r.FTS5 || r.Version != 1 || b.Cursor != 10 || a.Cursor != 16 || len(b.Calls) != 3 || len(a.Calls) != 4 || a.Gaps != 0 || a.Conflicts != 0 {
		t.Fatal(out.String())
	}
	if b.Calls[1].Exit != nil || b.Calls[1].Process != "last_seen_running" || b.Calls[1].Check != "unknown" || b.UnresolvedCalls != 1 {
		t.Fatal(b)
	}
	if a.Turns[0].Status != "interrupted" || a.Turns[1].Status != "completed" || a.Calls[2].WaitFor != 2 || a.Calls[2].Response != "interrupted" {
		t.Fatal(a)
	}
	c := a.Calls[1]
	if c.Process != "exited" || c.Exit == nil || *c.Exit != 1 || c.Check != "passed" || c.CheckedOn != 2 || a.UnresolvedCalls != 0 {
		t.Fatal(a)
	}
	if files, err := os.ReadDir(sandbox); err != nil || len(files) != 0 {
		t.Fatal("temporary data left behind")
	}
	twice, err := exercise(t.Context(), "replay", bytes.NewReader(bytes.Repeat(demo, 2)))
	if err != nil || !reflect.DeepEqual(twice.Snapshot, a) {
		t.Fatal("redelivery changed state", err)
	}
}

// The read-only check can land before the process result, or that result
// can be lost forever. Neither a passing check nor Continue settles the exit.
func TestContinueWithoutExit(t *testing.T) {
	prefix, _, ok := bytes.Cut(demo, []byte(`{"v":1,"seq":16,`))
	if !ok {
		t.Fatal("missing late exit in fixture")
	}
	r, err := exercise(t.Context(), "replay", bytes.NewReader(prefix))
	if err != nil {
		t.Fatal(err)
	}
	s := r.Snapshot
	if s.Cursor != 15 || s.Turns[0].Status != "interrupted" || s.Turns[1].Status != "completed" || s.UnresolvedCalls != 1 {
		t.Fatal(s)
	}
	writes := 0
	for _, c := range s.Calls {
		if c.Operation != "write" {
			continue
		}
		writes++
		if c.Turn != 1 || c.CheckedOn != 2 || c.Check != "passed" || c.Exit != nil || c.Process != "last_seen_running" {
			t.Fatal(c)
		}
	}
	if writes != 1 {
		t.Fatal("expected a single original write", writes)
	}
}

func TestInvalidReplayIsPrivate(t *testing.T) {
	for _, input := range []string{"", "DEMO_SECRET", strings.Repeat("x", 4096), `{"v":1,"seq":1,"turn":1,"kind":"turn.started","prompt":"DEMO_SECRET"}`, string(demo) + "DEMO_SECRET"} {
		var out bytes.Buffer
		err := run(t.Context(), []string{"replay", "--json"}, strings.NewReader(input), &out)
		if !errors.Is(err, errInput) || out.Len() != 0 || strings.Contains(err.Error(), "DEMO_SECRET") {
			t.Fatal("unsafe rejection")
		}
	}
}

func TestReplayReadFailureIsPrivate(t *testing.T) {
	const first = `{"v":1,"seq":1,"turn":1,"kind":"turn.started"}` + "\n"
	for _, prefix := range []string{first, first + `{"v":1`} {
		in := io.MultiReader(strings.NewReader(prefix), iotest.ErrReader(errors.New("DEMO_SECRET")))
		var out bytes.Buffer
		err := run(t.Context(), []string{"replay", "--json"}, in, &out)
		if !errors.Is(err, errFixtureRead) || errors.Is(err, errInput) || out.Len() != 0 || strings.Contains(err.Error(), "DEMO_SECRET") {
			t.Fatal("unsafe replay read failure")
		}
	}
}

func TestCommands(t *testing.T) {
	var buf bytes.Buffer
	if err := run(t.Context(), []string{"doctor"}, nil, &buf); err != nil || !strings.Contains(buf.String(), "FTS5 ready") {
		t.Fatal(buf.String(), err)
	}
	if err := run(t.Context(), []string{"watch"}, nil, &buf); err != errUsage {
		t.Fatal("unexpected live command")
	}
}
