package connection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/JFusco/project-lore/internal/delivery"
	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/repair"
)

// Learn exercises two independent repairs followed by a new, exposed task.
// Ask only after the actual pending draft is known. A decision never outlives
// this invocation or grants access to a previously checked child.
func Learn(ctx context.Context, client string, approve func() bool) (err error) {
	target, err := findClient(client)
	if approve == nil || err != nil {
		return errConnection
	}
	return target.learn(ctx, approve)
}

// DesktopRunner is a trusted operator for one isolated, account-free
// Desktop launch against the local script. Call beforeSend once with the
// isolated startup projection before any hook or submission. Stop on error.
// Reject background turns, enforce a single writable worker file,
// observe the entire native turn and stop all writers before returning
// the file-change projection.
// No installed Desktop launcher is selected by Learn or Run.
type DesktopRunner func(ctx context.Context, root, prompt, hookURL, providerURL string, beforeSend func([]byte) error) ([]byte, error)

func LearnDesktop(ctx context.Context, run DesktopRunner, approve func() bool) error {
	if run == nil || approve == nil {
		return errConnection
	}
	target := localClient{name: "codex-desktop", route: "/v1/responses", desktop: run}
	return target.learn(ctx, approve)
}

func (target localClient) learn(ctx context.Context, approve func() bool) (err error) {
	client := target.name
	dir, err := os.MkdirTemp("", "lore-learning-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	base, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	root, store := filepath.Join(base, "project"), filepath.Join(base, "operator")
	if target.desktop != nil {
		// The operator must distinguish the fresh project by its displayed
		// directory name before it can submit the task in the test window.
		root += "-" + token()[1:13]
	}
	for _, p := range []string{root, store} {
		if err = os.Mkdir(p, 0700); err != nil {
			return err
		}
	}
	repo := sampleRepo(root)
	if err = repo.init(ctx); err != nil {
		return err
	}
	registry, err := journal.OpenRegistry(ctx, store)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, registry.Close()) }()
	var parent string
	var lesson journal.Lesson
	var sources []int64
	seen := map[string]bool{}
	for _, n := range []string{"1", "2", "3", "4"} {
		// The next independent base is installed without reopening the
		// preceding child. The fourth base permits only the final review.
		data := []byte("[" + n + "]")
		revision, err := repo.commit(ctx, data, parent)
		if err != nil {
			return err
		}
		checkout, err := registry.Enroll(ctx, root, journal.Options{Capture: true, Injection: n == "3"})
		if err != nil {
			return err
		}
		if n == "4" {
			detail, err := checkout.ReviewDetail(ctx, lesson.Group)
			if err != nil || !matched(detail, lesson, sources, client) {
				return errConnection
			}
			return nil
		}
		if n == "3" {
			drafts, err := checkout.Drafts(ctx, 0, false)
			if err != nil || len(drafts) != 1 {
				return errConnection
			}
			d, err := checkout.ReviewDetail(ctx, drafts[0].ID)
			if err != nil || !pending(d, client) || !approve() || ctx.Err() != nil {
				return errConnection
			}
			sources = slices.Clone(d.Support)
			lesson, err = checkout.Decide(ctx, d.ID, journal.Decision{Action: "approve", Review: d.Review, Text: d.Suggestion})
			if err != nil || lesson.State != "approved" || lesson.Revision != 1 || lesson.Advice != journal.LayoutAdvice || lesson.Group != d.ID {
				return errConnection
			}
		}
		publish := func(ctx context.Context, content []byte) ([32]byte, error) {
			var zero [32]byte
			// A worker may change only its private copy. Check untracked
			// entries as well as the index and the original working file.
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 3 || entries[0].Name() != ".git" || !entries[0].IsDir() ||
				entries[1].Name() != condition().Path || !entries[1].Type().IsRegular() ||
				entries[2].Name() != "work" || !entries[2].IsDir() {
				return zero, errConnection
			}
			if _, err := repo.git(ctx, "diff", "--cached", "--quiet", "HEAD", "--"); err != nil {
				return zero, err
			}
			if _, err := repo.git(ctx, "diff", "--quiet", "HEAD", "--"); err != nil {
				return zero, err
			}
			id, err := repo.commit(ctx, content, revision)
			if err != nil {
				return zero, err
			}
			oid, err := hex.DecodeString(id)
			if err != nil {
				return zero, err
			}
			parent = id
			return sha256.Sum256(oid), nil
		}
		if err := target.exercise(ctx, base, root, n, data, checkout, lesson, seen, publish); err != nil {
			return err
		}
	}
	return errConnection
}

func pending(d journal.ReviewDetail, client string) bool {
	if d.State != "pending" || d.Latest != nil || d.Review == "" || len(d.Cases) != 2 || len(d.Support) != 2 || d.Suggestion != journal.LayoutAdvice {
		return false
	}
	for _, c := range d.Cases {
		if c.Client != client || c.Check != journal.JSONLayout || c.Origin != "independent" || c.Outcome != string(evidence.Recovered) || !slices.Contains(d.Support, c.ID) {
			return false
		}
	}
	return true
}

func matched(d journal.ReviewDetail, l journal.Lesson, sources []int64, client string) bool {
	if d.Latest == nil || d.Latest.ID != l.ID || d.Latest.Revision != l.Revision || d.Latest.State != "approved" || len(d.Cases) != 3 || len(sources) != 2 || !slices.Equal(d.Support, sources) || !slices.Equal(d.Reviewed, sources) {
		return false
	}
	c := d.Cases[2]
	a := c.Application
	return c.Origin == "exposed" && c.Client == client && c.Check == journal.JSONLayout && c.Outcome == string(evidence.Recovered) && a != nil && a.Action == "matched" && a.State == "approved" && a.Lesson == l.ID && a.Version == l.Revision && a.Receiver > 0
}

// The request handler may reserve the ticket but cannot release tools.
// Only the original RunPrepared launch can open that gate, once.
func (target localClient) exercise(ctx context.Context, base, root, n string, data []byte, c journal.Checkout, l journal.Lesson, seen map[string]bool, publish repair.Commit) error {
	budget := 90 * time.Second
	if target.desktop != nil {
		// Include cold GUI startup and shutdown. Callback deadlines are unchanged.
		budget = 4 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	home := filepath.Join(base, "home-"+n)
	worker := filepath.Dir(workFile(root))
	for _, p := range []string{home, worker} {
		if err := os.Mkdir(p, 0700); err != nil {
			return err
		}
	}
	defer os.RemoveAll(worker)
	if err := os.WriteFile(workFile(root), data, 0600); err != nil {
		return err
	}
	before, err := snapshot(worker)
	if err != nil || !slices.Equal(before, data) {
		return errConnection
	}
	t := &turn{before: before, ready: make(chan journal.Repair), release: make(chan struct{}), seen: seen}
	if target.name == "codex-cli" || target.desktop != nil {
		t.patch, err = newPatch(workFile(root), before)
		if err != nil {
			return err
		}
	}
	launch := delivery.Launch{Root: root, Client: target.name, Prompt: task, IsolatedRoot: true, SyntheticFixture: true, Policy: journal.EnvelopePolicy{Limit: 1000, Inline: true}}
	if n != "3" {
		launch.Prompt = "Fix the JSON layout using two spaces per level and one final newline. Preserve all values and key order."
		plan := journal.RepairPlan{Client: launch.Client, Task: "independent-" + n, Check: journal.JSONLayout, Condition: condition(), Origin: "independent"}
		if target.desktop != nil {
			// The independent request pins the native session and turn.
			t.desktopTask = plan.Task
		} else {
			t.source, err = c.PrepareRepair(ctx, plan)
			if err != nil {
				return err
			}
		}
	}
	prefix := token()
	clientCtx, stopClient := context.WithCancel(ctx)
	defer stopClient()
	h := &host{desktop: target.desktop, hookPath: token(), providerPrefix: prefix, providerPath: prefix + target.route, cancelClient: stopClient, loop: t, s: session{checkout: c, approved: l, launch: launch, producer: n != "3"}}
	done := make(chan struct{})
	var runErr error
	go func() {
		defer close(done)
		runErr = h.execute(ctx, clientCtx, target.binary, home)
	}()
	defer func() { stopClient(); <-done }()
	select {
	case <-done:
		return errConnection
	case <-ctx.Done():
		return ctx.Err()
	case ticket := <-t.ready:
		result, err := repair.RunPrepared(ctx, ticket, func(ctx context.Context) (repair.Result, error) {
			close(t.release)
			<-done
			if runErr != nil || ctx.Err() != nil {
				return repair.Result{}, errConnection
			}
			if !h.s.producer {
				if copies, err := h.s.result(ctx); err != nil || copies != 1 {
					return repair.Result{}, errConnection
				}
			}
			return t.result(worker, h.s.native)
		}, publish)
		if err != nil || result != evidence.Recovered {
			return errConnection
		}
	}
	return nil
}
