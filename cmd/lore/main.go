// Command lore exercises the private foundation with synthetic observations.
package main

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/trace"
)

//go:embed testdata/stop.events
var demo []byte

const usage = "Usage: lore doctor|demo|replay [--json]\nReplay reads synthetic v1 observations from stdin. No live capture."

var errUsage = errors.New(usage)
var errInput = errors.New("invalid fixture")
var errFixtureRead = errors.New("could not read fixture")

// Only errors assembled from a record number and a fixed code may reach stderr.
type inputError struct {
	line   int
	reason string
}

func (e *inputError) Error() string {
	return fmt.Sprintf("invalid fixture at line %d (%s)", e.line, e.reason)
}

func (e *inputError) Unwrap() error { return errInput }

type report struct {
	Version    int             `json:"version"`
	Mode       string          `json:"mode"`
	Go         string          `json:"go"`
	FTS5       bool            `json:"fts5"`
	Checkpoint *trace.Snapshot `json:"before_restart,omitempty"`
	Snapshot   *trace.Snapshot `json:"snapshot,omitempty"`
}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdin, os.Stdout); err != nil {
		// External errors can include user-supplied paths or input.
		switch {
		case errors.Is(err, errUsage):
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		case errors.Is(err, errInput):
			var rejected *inputError
			if errors.As(err, &rejected) {
				fmt.Fprintln(os.Stderr, rejected)
			} else {
				fmt.Fprintln(os.Stderr, errInput)
			}
			os.Exit(2)
		default:
			fmt.Fprintln(os.Stderr, "local journal check failed")
			os.Exit(1)
		}
	}
}

func run(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "help") {
		_, err := fmt.Fprintln(out, usage)
		return err
	}
	if len(args) == 0 || len(args) > 2 || len(args) == 2 && args[1] != "--json" {
		return errUsage
	}
	mode := args[0]
	switch mode {
	case "doctor", "replay":
	case "demo":
		in = bytes.NewReader(demo)
	default:
		return errUsage
	}
	r, err := exercise(ctx, mode, in)
	if err != nil {
		return err
	}
	if len(args) == 2 {
		return json.NewEncoder(out).Encode(r)
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "Lore  %s  ·  SQLite FTS5 ready  ·  live capture off\n", r.Go)
	if r.Checkpoint != nil {
		printTrace(&b, "Before restart", r.Checkpoint)
	}
	if r.Snapshot != nil {
		printTrace(&b, "Synthetic replay", r.Snapshot)
	}
	_, err = io.Copy(out, &b)
	return err
}

func printTrace(w io.Writer, label string, s *trace.Snapshot) {
	fmt.Fprintf(w, "\n%s  ·  %d events  ·  %d gaps (%d disconnects)  ·  %d conflicts  ·  unresolved calls %d\n", label, s.Cursor, s.Gaps, s.Disconnects, s.Conflicts, s.UnresolvedCalls)
	for _, t := range s.Turns {
		fmt.Fprintf(w, "T%d %s\n", t.ID, t.Status)
	}
	for _, c := range s.Calls {
		fmt.Fprintf(w, "  T%d/C%d  %s  target=%d  response=%s", c.Turn, c.ID, c.Operation, c.Target, c.Response)
		if c.WaitFor != 0 {
			fmt.Fprintf(w, "  waiting_for=C%d", c.WaitFor)
		}
		if c.Process != "unknown" || c.Operation == "write" {
			fmt.Fprintf(w, "  process=%s", c.Process)
		}
		if c.Exit != nil {
			fmt.Fprintf(w, "  exit=%d", *c.Exit)
		}
		if c.CheckedOn != 0 {
			fmt.Fprintf(w, "  effect=%s on T%d", c.Check, c.CheckedOn)
		}
		if c.Check == "unknown" && c.Operation == "write" {
			fmt.Fprint(w, "  effect=unknown")
		}
		if c.Disputed {
			fmt.Fprint(w, "  DISPUTED")
		}
		fmt.Fprintln(w)
	}
}

// The demo closes the database, reopens it and redelivers the entire
// prefix. This tests the disk cursor without running any recorded action.
func exercise(ctx context.Context, mode string, in io.Reader) (r report, err error) {
	dir, err := os.MkdirTemp("", "lore-")
	if err != nil {
		return r, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	scope := event.Scope{Project: 1, Checkout: 1, Session: 1, Client: "fixture"}
	db, err := journal.Open(ctx, dir)
	if err != nil {
		return r, err
	}
	defer func() {
		if db != nil {
			err = errors.Join(err, db.Close())
		}
	}()
	if err = db.ProbeFTS(ctx); err != nil {
		return r, err
	}
	r = report{Version: 1, Mode: mode, Go: runtime.Version(), FTS5: true}
	if mode == "doctor" {
		return r, nil
	}
	if mode == "demo" {
		if err = ingest(ctx, db, scope, in, 10); err != nil {
			return r, err
		}
		before, err := db.Read(ctx, scope)
		if err != nil {
			return r, err
		}
		first := trace.Build(before)
		r.Checkpoint = &first
		if err = db.Close(); err != nil {
			return r, err
		}
		db, err = journal.Open(ctx, dir)
		if err != nil {
			return r, err
		}
		in = bytes.NewReader(demo)
	}
	if err = ingest(ctx, db, scope, in, 0); err != nil {
		return r, err
	}
	entries, err := db.Read(ctx, scope)
	if err != nil {
		return r, err
	}
	snapshot := trace.Build(entries)
	r.Snapshot = &snapshot
	return r, nil
}

func ingest(ctx context.Context, j *journal.Journal, scope event.Scope, in io.Reader, limit int) error {
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, event.MaxBytes+2), event.MaxBytes+2)
	count := 0
	for {
		scanned := scan.Scan()
		// Scan can yield an incomplete final line after a read failure.
		if err := scan.Err(); err != nil {
			if err == bufio.ErrTooLong {
				return errInput
			}
			return errFixtureRead
		}
		if !scanned {
			break
		}
		count++
		if count > 1024 {
			return errInput
		}
		_, err := j.Append(ctx, scope, scan.Bytes())
		if errors.Is(err, event.ErrInvalid) || errors.Is(err, journal.ErrGap) || errors.Is(err, journal.ErrConflict) {
			return &inputError{line: count, reason: err.Error()}
		}
		if err != nil {
			return err
		}
		if count == limit {
			return nil
		}
	}
	if count == 0 || limit != 0 {
		return errInput
	}
	return nil
}
