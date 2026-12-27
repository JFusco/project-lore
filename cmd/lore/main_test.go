package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The writer deliberately stays open. Closing it early would hide the hang.
func TestInterruptWhileWaitingForMoreInput(t *testing.T) {
	if os.Args[len(os.Args)-1] == "lore-test-interrupt" {
		os.Args = []string{"lore", "replay", "--json"}
		main()
		return
	}
	scratch := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestInterruptWhileWaitingForMoreInput$", "lore-test-interrupt")
	cmd.Env = append(os.Environ(), "TMPDIR="+scratch)
	var out, diag bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diag
	writer, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(writer, "{\"v\":1,\"seq\":1,\"turn\":1,\"kind\":\"turn.started\"}\n"); err != nil {
		t.Error(err)
	}
	// Wait until replay opened a database and installed the interrupt handler.
	for ctx.Err() == nil {
		files, _ := filepath.Glob(filepath.Join(scratch, "*", "*.sqlite"))
		if len(files) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err = cmd.Process.Signal(os.Interrupt); err != nil {
		t.Error(err)
	}
	err = cmd.Wait()
	if ctx.Err() != nil || err == nil || cmd.ProcessState.ExitCode() != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "Interrupted") {
		t.Fatalf("interrupt failed: %v, stdout %q, stderr %q", err, out.String(), diag.String())
	}
	if files, err := os.ReadDir(scratch); err != nil || len(files) != 0 {
		t.Fatal("replay left temporary state after interrupt")
	}
}
