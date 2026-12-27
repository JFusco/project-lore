package cli

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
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
		// Only this embedded fixture has known Desktop provenance. Never
		// infer a client from arbitrary replay input or enable live access.
		scope.Client = "codex-desktop"
		r.Client, r.Source = scope.Client, "synthetic"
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
	if mode == "demo" {
		// Show the state at Continue before the late process exit arrived.
		for i, row := range entries {
			if row.Event.Kind == "turn.completed" && row.Event.Turn == 2 {
				continued := trace.Build(entries[:i+1])
				r.AfterContinue = &continued
				break
			}
		}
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
		if ctx.Err() != nil {
			return ctx.Err()
		}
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
