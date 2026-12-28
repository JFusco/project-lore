// Package capture projects bounded observations from scoped producers.
// Nothing here executes a model, modifies its input or supplies advice.
package capture

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
)

var errReceipt = errors.New("review receipt unavailable")
var errReceiptChanged = errors.New("review receipt changed during read")
var errStateStatus = errors.New("review state missing status")
var attemptName = regexp.MustCompile(`^([0-9]{3})-(research|review|adjudicate|repair|recheck)$`)
var runID = regexp.MustCompile(`^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$`)

type reviewState struct {
	Version                      int    `json:"schema_version"`
	ID                           string `json:"run_id"`
	Project, Mode, Status, Stage string
	Revision                     int `json:"handoff_revision"`
}

func privateDir(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid() && info.IsDir() && info.Mode().Perm()&0077 == 0
}

func directory(root *os.Root, name string) (*os.Root, error) {
	info, err := root.Lstat(name)
	if err != nil || !privateDir(info) {
		return nil, errReceipt
	}
	child, err := root.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	actual, err := child.Stat(".")
	if err != nil || !os.SameFile(info, actual) || !privateDir(actual) {
		child.Close()
		return nil, errReceipt
	}
	return child, nil
}

// The helper owns the run. Open one direct child at a time and reject
// links, special files and oversized inputs before decoding.
func readFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > limit {
		return nil, errReceipt
	}
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !actual.Mode().IsRegular() || actual.Mode().Perm()&0077 != 0 {
		return nil, errReceipt
	}
	st, ok := actual.Sys().(*syscall.Stat_t)
	if !ok || st.Nlink > 1 || int(st.Uid) != os.Geteuid() {
		return nil, errReceipt
	}
	if !os.SameFile(info, actual) || st.Nlink == 0 {
		return nil, errReceiptChanged
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errReceipt
	}
	return b, nil
}
func readJSON(root *os.Root, name string, limit int64, v any) error {
	raw, err := readFile(root, name, limit)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

func jsonSyntaxError(err error) bool {
	var syntax *json.SyntaxError
	return errors.As(err, &syntax)
}

// A producer can create a receipt in place or atomically replace it.
// Neither observation supplies a stable, complete document yet. Unsafe
// files and structurally invalid completed records are separate errors.
func incompleteReceipt(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, errReceiptChanged) || jsonSyntaxError(err)
}

func listCalls(root *os.Root) ([]os.DirEntry, error) {
	f, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(129)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if len(entries) > 128 {
		return nil, errReceipt
	}
	return entries, err
}

type review struct {
	checkout journal.Checkout
	calls    *os.Root
	run      reviewState
	attempts map[string]*call
	final    bool
}

// Review binds one unused v3 run before the first dispatch. It never
// follows paths from a provider, opens prompt.txt or searches other runs.
func Review(ctx context.Context, c journal.Checkout, project, dir string, ready func() error) error {
	if err := c.AuthorizeCapture(ctx, project, true); err != nil {
		return err
	}
	clean, err := filepath.EvalSymlinks(dir)
	if err != nil || !filepath.IsAbs(dir) || dir != clean || !runID.MatchString(filepath.Base(dir)) {
		return errReceipt
	}
	if rel, err := filepath.Rel(project, dir); err != nil || filepath.IsLocal(rel) {
		return errReceipt
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := root.Stat(".")
	if err != nil || !privateDir(info) {
		return errReceipt
	}
	calls, err := directory(root, "calls")
	if err != nil {
		return err
	}
	defer calls.Close()
	r := review{checkout: c, calls: calls, attempts: make(map[string]*call)}
	if err = readJSON(root, "state.json", 16<<20, &r.run); err != nil {
		return err
	}
	if r.run.Version != 3 || r.run.Project != project || r.run.ID != filepath.Base(dir) || r.run.Status != "ready" || r.run.Revision != 0 ||
		!(r.run.Mode == "plan" && r.run.Stage == "research" || r.run.Mode == "implementation" && r.run.Stage == "review") {
		return errReceipt
	}
	entries, err := listCalls(calls)
	if err != nil || len(entries) != 0 {
		return errReceipt
	}
	if err = ready(); err != nil {
		return err
	}
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	const maxStateReadFailures = 3
	stateReadFailures := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
		if err = c.AuthorizeCapture(ctx, project, true); err != nil {
			return err
		}
		var status reviewState
		err = readJSON(root, "state.json", 16<<20, &status)
		if err == nil {
			if status.ID != r.run.ID || status.Mode != r.run.Mode || status.Project != project || status.Version != 3 {
				return errReceipt
			}
			if status.Status == "" {
				err = errStateStatus
			}
		}
		if err != nil {
			stateReadFailures++
			if errors.Is(err, errReceipt) || stateReadFailures >= maxStateReadFailures {
				return err
			}
			continue
		}
		stateReadFailures = 0
		r.final = status.Status != "ready" && status.Status != "running"
		if err = r.scan(ctx); err != nil {
			return err
		}
		if r.final {
			return nil
		}
	}
}

type call struct {
	session   journal.Session
	dispatch  journal.Dispatch
	transport transport
	done      bool
}

func (r *review) scan(ctx context.Context) error {
	entries, err := listCalls(r.calls)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		match := attemptName.FindStringSubmatch(name)
		if match == nil {
			return errReceipt
		}
		a := r.attempts[name]
		if a != nil && a.done {
			continue
		}
		dir, err := directory(r.calls, name)
		if err != nil {
			return err
		}
		err = r.collect(ctx, dir, name, match[2], a)
		dir.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *review) collect(ctx context.Context, dir *os.Root, name, stage string, a *call) error {
	if a == nil {
		var launch struct{ PID int }
		err := readJSON(dir, "started.json", 1024, &launch)
		// Without a complete launch there is no attempt to stage. At
		// closure still finish the other calls, regardless of directory order.
		if incompleteReceipt(err) {
			return nil
		}
		if err != nil || launch.PID < 1 {
			return errReceipt
		}
		if err := r.checkout.AuthorizeCapture(ctx, r.run.Project, true); err != nil {
			return err
		}
		start, err := request(dir, r.run, stage)
		if errors.Is(err, errReceiptChanged) {
			return nil
		}
		if err != nil {
			return err
		}
		s, err := r.checkout.StageReview(ctx, event.Live(start.Client), r.run.ID, name)
		if err != nil {
			return err
		}
		a = &call{session: s, dispatch: start.Dispatch, transport: start.transport}
		if err = a.turn(ctx, 1, "turn.started"); err != nil {
			return err
		}
		if err = s.RecordMessage(ctx, 1, name, a.dispatch, "request", start.kind, start.model, start.text); err != nil {
			return err
		}
		r.attempts[name] = a
	}
	type processReceipt struct {
		Exit         *int `json:"exit_code"`
		Interruption *string
	}
	var process processReceipt
	if err := readJSON(dir, "process.json", 2048, &process); err != nil {
		if !r.final && !errors.Is(err, errReceipt) {
			return nil
		}
		var typeError *json.UnmarshalTypeError
		if !incompleteReceipt(err) && !errors.As(err, &typeError) {
			return err
		}
		// A failed decode can leave fields populated. Treat the exit as unknown.
		process = processReceipt{}
	}
	if err := r.checkout.AuthorizeCapture(ctx, r.run.Project, true); err != nil {
		return err
	}
	end := "gap"
	switch {
	case process.Interruption != nil:
		end = "turn.interrupted"
	case process.Exit == nil:
		if !r.final {
			return nil
		}
	case *process.Exit != 0:
		end = "turn.failed"
	default:
		answer, err := a.reply(dir)
		missing := answer.kind == "" || errors.Is(err, os.ErrNotExist)
		// Reply content can arrive after the process receipt or in pieces.
		if !r.final && (missing || incompleteReceipt(err)) {
			return nil
		}
		if !missing {
			if err = a.session.RecordMessage(ctx, 1, name, a.dispatch, "reply", answer.kind, answer.model, answer.text); err != nil {
				return err
			}
			if answer.kind == "structured" {
				end = "turn.completed"
			}
		}
	}
	if err := a.turn(ctx, 2, end); err != nil {
		return err
	}
	a.done = true
	return nil
}

func (a *call) turn(ctx context.Context, seq int64, kind string) error {
	_, err := a.session.RecordLive(ctx, event.Event{Version: 1, Seq: seq, Turn: 1, Kind: kind}, journal.LiveRef{})
	return err
}
