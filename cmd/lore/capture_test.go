package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/journal"
)

func TestCaptureHookDeadline(t *testing.T) {
	if binding := os.Getenv("LORE_TEST_PIPE_BINDING"); binding != "" {
		os.Args = []string{"lore", "capture", "hook", "--client", "codex-cli", "--binding", binding}
		main()
		return
	}
	ctx := t.Context()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Chdir(t.TempDir())
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-qm", "test"}} {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		if err = cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	if cli.Run(ctx, []string{"enrollment", "enable", "--capture", "--confirm"}, nil, io.Discard, os.Stderr) != 0 {
		t.Fatal("enrollment")
	}
	var settings bytes.Buffer
	if cli.Run(ctx, []string{"capture", "hooks", "--client", "codex-cli"}, nil, &settings, os.Stderr) != 0 {
		t.Fatal("settings")
	}
	_, suffix, ok := strings.Cut(settings.String(), " --binding ")
	if !ok || len(suffix) < 64 {
		t.Fatal("missing binding")
	}
	var payload bytes.Buffer
	if err = json.NewEncoder(&payload).Encode(map[string]string{"cwd": root, "session_id": "test", "hook_event_name": "SessionStart", "source": "startup"}); err != nil {
		t.Fatal(err)
	}
	for _, blocked := range []bool{true, false} {
		watchdog, cancel := context.WithTimeout(ctx, 4*time.Second)
		child := exec.CommandContext(watchdog, os.Args[0], "-test.run=^TestCaptureHookDeadline$")
		child.Env = append(os.Environ(), "LORE_TEST_PIPE_BINDING="+suffix[:64])
		pipe, err := child.StdinPipe()
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		start := time.Now()
		if err = child.Start(); err != nil {
			cancel()
			t.Fatal(err)
		}
		if !blocked {
			_, err = pipe.Write(payload.Bytes())
			pipe.Close()
		}
		wait := child.Wait()
		elapsed := time.Since(start)
		pipe.Close()
		cancel()
		if err != nil || blocked && (wait == nil || child.ProcessState.ExitCode() != 1 || elapsed > 2400*time.Millisecond || elapsed < time.Second) || !blocked && wait != nil {
			t.Fatalf("held=%t elapsed=%s exit=%v write=%v", blocked, elapsed, wait, err)
		}
		base, err := os.UserConfigDir()
		if err != nil {
			t.Fatal(err)
		}
		r, err := journal.OpenRegistry(ctx, filepath.Join(base, "Project Lore"))
		if err != nil {
			t.Fatal(err)
		}
		c, err := r.Resolve(ctx, root)
		if err != nil {
			r.Close()
			t.Fatal(err)
		}
		sessions, more, err := c.Recent(ctx)
		r.Close()
		if err != nil || more || blocked && len(sessions) != 0 || !blocked && len(sessions) != 1 {
			t.Fatalf("unexpected session count %d: %v", len(sessions), err)
		}
	}
}
