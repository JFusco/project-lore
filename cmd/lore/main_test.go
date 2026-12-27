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

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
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
	// The committed row shows that replay consumed the line while stdin is open.
	scope := event.Scope{Project: 1, Checkout: 1, Session: 1, Client: "fixture"}
	committed := false
	for ctx.Err() == nil {
		files, _ := filepath.Glob(filepath.Join(scratch, "*", "lore.sqlite"))
		if len(files) == 1 {
			db, err := journal.Open(ctx, filepath.Dir(files[0]))
			if err == nil {
				entries, err := db.Read(ctx, scope)
				if closeErr := db.Close(); closeErr != nil {
					t.Error(closeErr)
				}
				if err == nil && len(entries) == 1 && entries[0].Event.Seq == 1 {
					committed = true
					break
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !committed {
		err := cmd.Wait()
		t.Fatalf("first observation was not committed before the deadline: %v, stderr %q", err, diag.String())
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
