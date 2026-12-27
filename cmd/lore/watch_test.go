package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/trace"
)

// Keep the producer connected. A reader that buffers until EOF or treats
// SIGINT as proof of command cancellation must fail this test.
func TestWatchInterruptWithOpenPipe(t *testing.T) {
	if os.Args[len(os.Args)-1] == "watch-child" {
		os.Args = []string{"lore", "watch", "--stdin", "--json"}
		main()
		return
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-qm", "test"}} {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	if cli.Run(ctx, []string{"project", "approve"}, nil, io.Discard, os.Stderr) != 0 {
		t.Fatal("approval failed")
	}
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWatchInterruptWithOpenPipe$", "watch-child")
	in, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			cancel()
			child.Wait()
		}
	}()
	if _, err := io.WriteString(in, `{"type":"thread.started","thread_id":"test"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"command_execution","status":"in_progress","id":"cmd"}}
`); err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(out)
	var message struct {
		Session int64
		Entry   event.Entry
	}
	for message.Entry.Event.Kind != "call.started" {
		if err := d.Decode(&message); err != nil {
			t.Fatal(err)
		}
	}
	if err := child.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil || ctx.Err() != nil || child.ProcessState.ExitCode() != 1 {
		t.Fatalf("watch failed to stop: %v", err)
	}
	var report struct{ Snapshot trace.Snapshot }
	var data bytes.Buffer
	if cli.Run(ctx, []string{"session", strconv.FormatInt(message.Session, 10), "--json"}, nil, &data, os.Stderr) != 0 || json.Unmarshal(data.Bytes(), &report) != nil {
		t.Fatal("session unavailable after SIGINT")
	}
	s := report.Snapshot
	if s.Disconnects != 1 || s.UnresolvedCalls != 1 || len(s.Turns) != 1 || s.Turns[0].Status != "open" || len(s.Calls) != 1 || s.Calls[0].Exit != nil || s.Calls[0].Response != "unknown" {
		t.Fatal(s)
	}
}
