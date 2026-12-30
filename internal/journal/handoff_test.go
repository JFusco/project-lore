package journal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

var repair = Progress{Goal: "repair", Focus: "validation", Failures: 2}

func handoffFixture(t *testing.T, path, terminal string) (Checkout, Session) {
	t.Helper()
	return handoffFixtureAt(t, path, fixtureRepo(t), terminal)
}

func handoffFixtureAt(t *testing.T, path, root, terminal string) (Checkout, Session) {
	t.Helper()
	ctx := t.Context()
	r := registry(t, path)
	c, err := r.Enroll(ctx, root, Options{Capture: true, Handoff: true})
	must(t, err)
	s, err := c.OpenCallback(ctx, event.Live("codex-cli"), "sender", true)
	must(t, err)
	must(t, s.RecordCallback(ctx, Callback{Turn: "a", Kind: "turn.started"}))
	if terminal != "" {
		must(t, s.RecordCallback(ctx, Callback{Turn: "a", Kind: terminal}))
	}
	return c, s
}

func TestHandoffWriters(t *testing.T) {
	path, ctx := dir(t), t.Context()
	c, s := handoffFixture(t, path, "turn.completed")
	other, err := registry(t, path).Resolve(ctx, c.root)
	must(t, err)
	results := make(chan error, 2)
	for _, writer := range []Checkout{c, other} {
		go func() { _, err := writer.SaveHandoff(ctx, s.ID(), 0, repair, true); results <- err }()
	}
	a, b := <-results, <-results
	if a != nil {
		a, b = b, a
	}
	if a != nil || !errors.Is(b, ErrStale) {
		t.Fatalf("writers %v, %v", a, b)
	}
	sources, err := other.HandoffSources(ctx)
	must(t, err)
	if len(sources) != 1 || sources[0].Generation != 1 {
		t.Fatal(sources)
	}
	h, err := c.Handoff(ctx, sources[0].Task)
	must(t, err)
	if h.State != "offer" || h.Progress == nil || *h.Progress != repair || h.Verification != "reported failure" {
		t.Fatal(h)
	}
	_, err = other.registry.j.db.ExecContext(ctx, "PRAGMA busy_timeout=60")
	must(t, err)
	tx, err := c.registry.j.db.BeginTx(ctx, nil)
	must(t, err)
	defer tx.Rollback()
	start := time.Now()
	if _, err = other.SaveHandoff(ctx, s.ID(), 1, repair, true); err == nil || time.Since(start) > 2*time.Second {
		t.Fatal("busy", err)
	}
	must(t, tx.Rollback())
	next, err := other.SaveHandoff(ctx, s.ID(), 1, Progress{Goal: "test", Focus: "api"}, true)
	must(t, err)
	if next.Generation != 2 || next.Verification != "unverified" {
		t.Fatal(next)
	}
	var previous int
	must(t, c.registry.j.db.QueryRowContext(ctx, "SELECT failures FROM checkpoints WHERE task=? AND generation=1", h.Task).Scan(&previous))
	if previous != 2 {
		t.Fatal("snapshot mutated")
	}
}

func TestHandoffCrash(t *testing.T) {
	if path := os.Getenv("LORE_TEST_CHILD_STORE"); path != "" {
		r := registry(t, path)
		tx, err := r.j.db.BeginTx(t.Context(), nil)
		must(t, err)
		_, err = tx.ExecContext(t.Context(), "UPDATE handoff_heads SET generation=2")
		must(t, err)
		fmt.Println("writing")
		_, _ = bufio.NewReader(os.Stdin).ReadByte()
		return
	}
	path, ctx := dir(t), t.Context()
	c, s := handoffFixture(t, path, "turn.completed")
	h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
	must(t, err)
	must(t, c.registry.Close())
	bin, err := os.Executable()
	must(t, err)
	cmd := exec.CommandContext(ctx, bin, "-test.run=^TestHandoffCrash$")
	cmd.Env = append(os.Environ(), "LORE_TEST_CHILD_STORE="+path)
	in, err := cmd.StdinPipe()
	must(t, err)
	defer in.Close()
	out, err := cmd.StdoutPipe()
	must(t, err)
	must(t, cmd.Start())
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || line != "writing\n" {
		t.Fatal("writer did not reach transaction", err)
	}
	must(t, cmd.Process.Kill())
	if cmd.Wait() == nil {
		t.Fatal("expected interrupted writer")
	}
	reopened, err := registry(t, path).Resolve(ctx, c.root)
	must(t, err)
	current, err := reopened.Handoff(ctx, h.Task)
	must(t, err)
	if current.Generation != 1 || current.State != "offer" {
		t.Fatal(current)
	}
}

func TestHandoffAuthority(t *testing.T) {
	ctx := t.Context()
	for _, reason := range []string{"expired", "revoked", "forgotten", "revision", "other", "branch", "detached"} {
		t.Run(reason, func(t *testing.T) {
			c, s := handoffFixture(t, dir(t), "turn.completed")
			h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
			must(t, err)
			r := c.registry
			switch reason {
			case "expired":
				r.now = func() time.Time { return time.UnixMilli(h.Expires) }
			case "revoked":
				must(t, r.Disable(ctx, c.root, true))
				c, err = r.Enroll(ctx, c.root, Options{Capture: true, Handoff: true})
				must(t, err)
			case "forgotten":
				must(t, s.Forget(ctx))
			case "branch":
				fixtureGit(t, c.root, "switch", "-qc", "named")
			case "detached":
				fixtureGit(t, c.root, "switch", "-q", "--detach")
			case "revision":
				fixtureCommit(t, c.root, "new revision")
			case "other":
				c, err = r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Handoff: true})
				must(t, err)
			}
			if s.Restore(ctx) == nil {
				t.Fatal("restored live data")
			}
			if result, err := c.Handoff(ctx, h.Task); err == nil || result.Progress != nil {
				t.Fatal("stale disclosure", result)
			}
		})
	}
}

func TestHandoffReconciliation(t *testing.T) {
	ctx := t.Context()
	for _, terminal := range []string{"", "turn.interrupted", "turn.failed", "turn.completed"} {
		c, s := handoffFixture(t, dir(t), terminal)
		h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, terminal != "turn.completed")
		must(t, err)
		if h.State != "recovery" || h.Progress != nil {
			t.Fatal("unsafe offer", h)
		}
	}
	c, s := handoffFixture(t, dir(t), "turn.completed")
	h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
	must(t, err)
	must(t, s.RecordCallback(ctx, Callback{Turn: "b", Kind: "turn.started"}))
	blocked, err := c.SaveHandoff(ctx, s.ID(), h.Generation, repair, true)
	must(t, err)
	if blocked.Generation != h.Generation || blocked.State != "recovery" {
		t.Fatal("advanced over unresolved turn", blocked)
	}
	if h, err = c.Handoff(ctx, h.Task); err != nil || h.State != "recovery" || h.Progress != nil {
		t.Fatal(h, err)
	}
}

func TestHandoffTaskReconciliation(t *testing.T) {
	ctx := t.Context()
	c, sender, l, token := prepared(t)
	_, err := c.Deliver(ctx, l.Client, token, "receiver", true)
	must(t, err)
	receiver, err := c.DecideHandoff(ctx, l, true)
	must(t, err)
	must(t, sender.RecordCallback(ctx, Callback{Turn: "b", Kind: "turn.started"}))
	must(t, receiver.RecordCallback(ctx, Callback{Turn: "a", Kind: "turn.started"}))
	must(t, receiver.RecordCallback(ctx, Callback{Turn: "a", Kind: "turn.completed"}))

	blocked, err := c.SaveHandoff(ctx, receiver.ID(), l.Generation, repair, true)
	must(t, err)
	if blocked.State != "recovery" || blocked.Progress != nil || blocked.Generation != l.Generation ||
		blocked.Source != l.Client || blocked.Turns != 1 {
		t.Fatal(blocked)
	}
	current, err := c.Handoff(ctx, l.Task)
	must(t, err)
	if current.Generation != l.Generation || current.State != "consumed" {
		t.Fatal("changed the prior decision", current)
	}

	must(t, sender.RecordCallback(ctx, Callback{Turn: "b", Kind: "turn.completed"}))
	next, err := c.SaveHandoff(ctx, receiver.ID(), l.Generation, repair, true)
	must(t, err)
	if next.Generation != 2 || next.State != "offer" || next.Progress == nil || next.Turns != 1 {
		t.Fatal(next)
	}

	must(t, sender.RecordCallback(ctx, Callback{Turn: "c", Kind: "turn.started"}))
	recordHandoffCall(t, sender, "c", "unsupported")
	must(t, sender.RecordCallback(ctx, Callback{Turn: "c", Kind: "turn.completed"}))
	blocked, err = c.SaveHandoff(ctx, receiver.ID(), next.Generation, repair, true)
	must(t, err)
	if blocked.Generation != next.Generation || blocked.State != "recovery" || blocked.Progress != nil {
		t.Fatal(blocked)
	}
}

func recordHandoffCall(t *testing.T, s Session, turn, op string) {
	t.Helper()
	ref := LiveRef{Reference: Reference{Item: "tool"}}
	if op == "read" {
		ref.Target = "fixture"
	}
	must(t, s.RecordCallback(t.Context(), Callback{Turn: turn, Kind: "call.started", Op: op, Ref: ref}))
	ref.Target = ""
	must(t, s.RecordCallback(t.Context(), Callback{Turn: turn, Kind: "call.returned", Result: "ok", Ref: ref}))
}

func TestHandoffOperationCoverage(t *testing.T) {
	for _, op := range []string{"read", "unsupported"} {
		t.Run(op, func(t *testing.T) {
			ctx := t.Context()
			c, s := handoffFixture(t, dir(t), "")
			recordHandoffCall(t, s, "a", op)
			must(t, s.RecordCallback(ctx, Callback{Turn: "a", Kind: "turn.completed"}))
			h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
			must(t, err)
			if op == "read" {
				if h.State != "offer" || h.Progress == nil || h.Calls != 1 {
					t.Fatal(h)
				}
				return
			}
			if h.State != "recovery" || h.Progress != nil {
				t.Fatal(h)
			}
			l := Launch{Task: h.Task, Generation: h.Generation, Client: "claude-code"}
			token, err := c.PrepareHandoff(ctx, l)
			must(t, err)
			msg, err := c.Deliver(ctx, l.Client, token, "receiver", true)
			must(t, err)
			if !strings.Contains(msg, "recovery") || strings.Contains(msg, repair.Focus) {
				t.Fatal(msg)
			}
			if _, err = c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
				t.Fatal("continued with unsupported evidence", err)
			}
		})
	}
}

func TestHandoffReconciliationAfterExpiry(t *testing.T) {
	ctx := t.Context()
	c, s := handoffFixture(t, dir(t), "turn.completed")
	listed := func(generation int64, reconcile bool) {
		t.Helper()
		sources, err := c.HandoffSources(ctx)
		must(t, err)
		if len(sources) != 1 || sources[0].Session != s.ID() ||
			sources[0].Generation != generation || sources[0].Reconcile != reconcile {
			t.Fatal(sources)
		}
	}
	h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, false)
	must(t, err)
	listed(h.Generation, true)
	offer, err := c.SaveHandoff(ctx, s.ID(), h.Generation, repair, true)
	must(t, err)
	listed(offer.Generation, false)
	l := Launch{Task: offer.Task, Generation: offer.Generation, Client: "claude-code"}
	token, err := c.PrepareHandoff(ctx, l)
	must(t, err)
	msg, err := c.Deliver(ctx, l.Client, token, "receiver", true)
	must(t, err)
	if !strings.Contains(msg, "status offer") {
		t.Fatal(msg)
	}
	c.registry.now = func() time.Time { return time.UnixMilli(offer.Expires).Add(time.Millisecond) }
	listed(offer.Generation, true)

	blocked, err := c.SaveHandoff(ctx, s.ID(), offer.Generation, repair, false)
	must(t, err)
	if blocked.State != "recovery" || blocked.Progress != nil || blocked.Generation != offer.Generation ||
		strings.Contains(blocked.Summary(), repair.Focus) {
		t.Fatal(blocked)
	}
	if preview, err := c.Handoff(ctx, offer.Task); !errors.Is(err, ErrDenied) || preview.Progress != nil {
		t.Fatal("expired preview", preview, err)
	}
	if _, err := c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
		t.Fatal("expired Continue", err)
	}
	if msg, err := c.Deliver(ctx, l.Client, token, "receiver", false); !errors.Is(err, ErrDenied) || msg != "" {
		t.Fatal("expired undecided launch", msg, err)
	}
	fresh, err := c.SaveHandoff(ctx, s.ID(), offer.Generation, repair, true)
	must(t, err)
	if fresh.Generation != offer.Generation+1 || fresh.State != "offer" || fresh.Progress == nil {
		t.Fatal(fresh)
	}
}

// A hook must check for drift on every repeat, even after a silent
// recheck. Eight serial inventory reads at this latency exceed two seconds.
func TestHandoffSlowRecheck(t *testing.T) {
	c, _, l, token := prepared(t)
	ctx := t.Context()
	offer, err := c.Deliver(ctx, l.Client, token, "receiver", true)
	must(t, err)
	if !strings.Contains(offer, "status offer") {
		t.Fatal("missing initial offer")
	}

	git, err := exec.LookPath("git")
	must(t, err)
	bin := t.TempDir()
	script := `#!/bin/sh
case " $* " in
  *" ls-files "*|*" diff "*) sleep 0.30 ;;
esac
exec '` + strings.ReplaceAll(git, "'", "'\\''") + `' "$@"
`
	must(t, os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0700))
	path := os.Getenv("PATH")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+path)
	window, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reply, err := c.Deliver(window, l.Client, token, "receiver", false)
	must(t, err)
	if window.Err() != nil || reply != "" {
		t.Fatalf("repeat must be silent within the hook deadline: %v", window.Err())
	}

	t.Setenv("PATH", path)
	file := filepath.Join(c.root, "late")
	must(t, os.WriteFile(file, []byte("late"), 0600))
	reply, err = c.Deliver(ctx, l.Client, token, "receiver", false)
	must(t, err)
	if !strings.Contains(reply, "recovery") || strings.Contains(reply, repair.Goal) {
		t.Fatal("missing recovery warning or stale progress")
	}
	must(t, os.Remove(file))
	reply, err = c.Deliver(ctx, l.Client, token, "receiver", false)
	must(t, err)
	if reply != "" {
		t.Fatal("repeated warning")
	}
	if _, err := c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
		t.Fatal("accepted stale handoff", err)
	}
}

func TestHandoffIncompleteInventory(t *testing.T) {
	ctx := t.Context()
	c, s, l, token := prepared(t)
	msg, err := c.Deliver(ctx, l.Client, token, "receiver", true)
	must(t, err)
	if !strings.Contains(msg, "status offer") {
		t.Fatal(msg)
	}

	// Simulate Git's successful exit with a partial untracked inventory.
	git, err := exec.LookPath("git")
	must(t, err)
	bin := t.TempDir()
	const diagnostic = "fixture enumeration failed"
	script := `#!/bin/sh
case " $* " in
  *" ls-files -z --others --exclude-standard "*) echo '` + diagnostic + `' >&2; exit 0 ;;
esac
exec '` + strings.ReplaceAll(git, "'", "'\\''") + `' "$@"
`
	must(t, os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0700))
	path := os.Getenv("PATH")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+path)
	if _, err := c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
		t.Fatal("continued with incomplete inventory", err)
	}
	blocked, err := c.SaveHandoff(ctx, s.ID(), l.Generation, repair, true)
	must(t, err)
	if blocked.State != "recovery" || blocked.Progress != nil || strings.Contains(blocked.Summary(), diagnostic) {
		t.Fatal(blocked)
	}
	t.Setenv("PATH", path)
	fresh, err := c.SaveHandoff(ctx, s.ID(), l.Generation, repair, true)
	must(t, err)
	if fresh.State != "offer" || fresh.Progress == nil {
		t.Fatal(fresh)
	}
}

func TestWorkspaceDrift(t *testing.T) {
	ctx := t.Context()
	c, s := handoffFixture(t, dir(t), "turn.completed")
	file := filepath.Join(c.root, "state")
	write := func(text string) { must(t, os.WriteFile(file, []byte(text), 0600)) }
	git := func(args ...string) { fixtureGit(t, c.root, args...) }
	var generation int64
	check := func(change func()) {
		h, err := c.SaveHandoff(ctx, s.ID(), generation, repair, true)
		must(t, err)
		if h.State != "offer" {
			t.Fatal(h)
		}
		generation++
		change()
		current, err := c.Handoff(ctx, h.Task)
		must(t, err)
		if current.State != "recovery" || current.Progress != nil {
			t.Fatal(current)
		}
	}
	check(func() { write("one") })
	check(func() { write("two") })
	check(func() { git("add", "state") })
	check(func() { write("new") })
	check(func() { must(t, os.Remove(file)) })
	check(func() { must(t, os.Symlink("missing", file)) })
	must(t, os.Remove(file))
	must(t, os.WriteFile(filepath.Join(c.root, ".gitignore"), []byte("ignored\n"), 0600))
	check(func() { must(t, os.WriteFile(filepath.Join(c.root, "ignored"), nil, 0600)) })
}
