package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/cli"
)

func TestInterruptWithUndrainedOutput(t *testing.T) {
	if os.Args[len(os.Args)-1] == "blocked-output" {
		os.Args = []string{"lore", "mcp", "serve"}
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

	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestInterruptWithUndrainedOutput$", "blocked-output")
	childIn, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer childIn.Close()
	defer in.Close()
	out, childOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer childOut.Close()
	defer out.Close()
	var diag bytes.Buffer
	child.Stdin, child.Stdout, child.Stderr = childIn, childOut, &diag
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	childIn.Close()
	childOut.Close()
	defer func() {
		if child.ProcessState == nil {
			cancel()
			child.Wait()
		}
	}()

	const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}` + "\n"
	if _, err := io.WriteString(in, initialize); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(out)
	var initReply struct {
		ID     int
		Result struct{ ProtocolVersion string }
	}
	if err := dec.Decode(&initReply); err != nil || initReply.ID != 1 || initReply.Result.ProtocolVersion != "2025-11-25" {
		t.Fatalf("initialize reply: %+v, %v", initReply, err)
	}

	// Feed more than the input pipe and frame reader can buffer. Once an
	// undrained list reply blocks the server, its input pipe stops draining too.
	var requests strings.Builder
	requests.WriteString(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")
	for id := 2; id < 32<<10; id++ {
		fmt.Fprintf(&requests, `{"jsonrpc":"2.0","id":%d,"method":"tools/list"}`+"\n", id)
	}
	if err := in.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if n, err := io.WriteString(in, requests.String()); n == 0 || !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("expected response backpressure after writing requests, wrote %d bytes: %v", n, err)
	}
	if err := child.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); ctx.Err() != nil || err == nil || child.ProcessState.ExitCode() != 1 || strings.TrimSpace(diag.String()) != "Interrupted." {
		t.Fatalf("mcp serve failed to stop after SIGINT: %v, stderr %q", err, diag.String())
	}

	// Check the queued replies only after exit. Both pipes stayed open during SIGINT.
	var listReply struct {
		ID     int
		Result struct{ Tools []json.RawMessage }
	}
	if err := dec.Decode(&listReply); err != nil || listReply.ID != 2 || len(listReply.Result.Tools) != 4 {
		t.Fatalf("first queued tools/list reply: id %d, %d tools, %v", listReply.ID, len(listReply.Result.Tools), err)
	}
}
