package journal

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func TestRacingSubmission(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	must(t, os.Chmod(dir, 0700))
	root := fixtureRepo(t)
	r := registry(t, dir)
	c, err := r.Enroll(ctx, root, Options{Capture: true, Conversations: true})
	must(t, err)
	src := event.Live("claude-code")
	prompt := Callback{Kind: "turn.started", Turn: "one", Text: "synthetic"}
	// The other client already has the same native session name.
	other, err := c.OpenCallback(ctx, event.Live("codex-cli"), "same", true)
	must(t, err)
	pending := make(chan error, 1)
	go func() { pending <- c.AcceptCallback(ctx, src, "same", prompt) }()
	time.Sleep(80 * time.Millisecond)
	s, err := c.OpenCallback(ctx, src, "same", true)
	must(t, err)
	must(t, <-pending)
	must(t, c.AcceptCallback(ctx, src, "same", prompt))
	must(t, c.AcceptCallback(ctx, src, "same", Callback{Kind: "turn.completed", Turn: "one", Text: "visible"}))
	entries, err := other.Read(ctx)
	must(t, err)
	if len(entries) != 0 {
		t.Fatal("crossed client identity")
	}
	must(t, r.Close())
	r = registry(t, dir)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	resumed, err := c.OpenCallback(ctx, src, "same", false)
	must(t, err)
	entries, err = resumed.Read(ctx)
	must(t, err)
	if s.ID() != resumed.ID() || len(entries) != 2 || entries[0].Event.Kind != "turn.started" || entries[1].Event.Kind != "turn.completed" {
		t.Fatal("lost or duplicated observation across restart")
	}
	_, err = r.j.db.ExecContext(ctx, "UPDATE sessions SET created=1 WHERE id=?", s.ID())
	must(t, err)
	if err = c.AcceptCallback(ctx, src, "absent", Callback{Kind: "turn.completed", Turn: "one"}); !errors.Is(err, ErrDenied) {
		t.Fatal("orphan terminal accepted")
	}
	// Inspect before another managed operation can sweep the same rows.
	for _, query := range []string{"SELECT count(*) FROM sessions WHERE id=?", "SELECT count(*) FROM callback_positions WHERE session=?", "SELECT count(*) FROM exchanges WHERE session=?"} {
		var retained int
		must(t, r.j.db.QueryRowContext(ctx, query, s.ID()).Scan(&retained))
		if retained != 0 {
			t.Fatal("orphan rolled back expiry")
		}
	}
	must(t, r.Disable(ctx, root, false))
	if err = c.AcceptCallback(ctx, src, "same", prompt); !errors.Is(err, ErrDenied) {
		t.Fatal("stale grant accepted")
	}
}

func TestRegistryOpenBudget(t *testing.T) {
	dir := t.TempDir()
	must(t, os.Chmod(dir, 0700))
	r := registry(t, dir)
	tx, err := r.j.db.BeginTx(t.Context(), nil)
	must(t, err)
	defer tx.Rollback()
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	start := time.Now()
	if other, err := OpenRegistry(ctx, dir); err == nil {
		other.Close()
		t.Fatal("opened through held writer")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("registry open spent the ordinary writer timeout")
	}
	// A writer that clears before the hook deadline must not lose startup.
	released := make(chan error, 1)
	time.AfterFunc(800*time.Millisecond, func() { released <- tx.Rollback() })
	ctx, cancelOpen := context.WithTimeout(t.Context(), 1800*time.Millisecond)
	defer cancelOpen()
	reopened, err := OpenRegistry(ctx, dir)
	must(t, <-released)
	must(t, err)
	defer reopened.Close()
	var wait int
	must(t, reopened.j.db.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&wait))
	if wait != 5000 {
		t.Fatal("opening changed subsequent writer policy")
	}
}

func TestCallbackReader(t *testing.T) {
	dir := dir(t)
	r, other := registry(t, dir), registry(t, dir)
	root := fixtureRepo(t)
	c, err := r.Enroll(t.Context(), root, Options{Capture: true, Conversations: true})
	must(t, err)
	src := event.Live("codex-cli")
	// Hold a shared lock through part or all of the callback's write window.
	attempt := func(release bool, fn func(context.Context) error) {
		t.Helper()
		reader, err := other.j.db.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
		must(t, err)
		defer reader.Rollback()
		var n int
		must(t, reader.QueryRow("SELECT count(*) FROM sessions").Scan(&n))
		done := make(chan error, 1)
		if release {
			time.AfterFunc(200*time.Millisecond, func() { done <- reader.Rollback() })
		}
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), 1800*time.Millisecond)
		defer cancel()
		err = fn(ctx)
		elapsed := time.Since(start)
		if release {
			must(t, <-done)
			must(t, err)
		} else {
			if err == nil {
				t.Fatal("wrote despite held reader")
			}
			must(t, reader.Rollback())
		}
		if elapsed > 2*time.Second {
			t.Fatalf("overran budget: %s", elapsed)
		}
		var wait int
		must(t, r.j.db.QueryRow("PRAGMA busy_timeout").Scan(&wait))
		if wait != 5000 {
			t.Fatal("changed ordinary writer policy")
		}
	}
	attempt(true, func(ctx context.Context) error { _, err := c.OpenCallback(ctx, src, "one", true); return err })
	submit := func(key string) func(context.Context) error {
		return func(ctx context.Context) error {
			return c.AcceptCallback(ctx, src, "one", Callback{Kind: "turn.started", Turn: key, Text: key})
		}
	}
	attempt(true, submit("first"))
	attempt(false, func(ctx context.Context) error { _, err := c.OpenCallback(ctx, src, "two", true); return err })
	attempt(false, submit("second"))
	must(t, r.Close())
	reopened := registry(t, dir)
	c, err = reopened.Resolve(t.Context(), root)
	must(t, err)
	rows, more, err := c.Recent(t.Context())
	must(t, err)
	if more || len(rows) != 1 || len(rows[0].Entries) != 1 || len(rows[0].Attempt.Exchanges) != 1 || rows[0].Attempt.Exchanges[0].Request.Value.Text != "first" {
		t.Fatal("partial or missing callback after reopening")
	}
}

func TestRacingTool(t *testing.T) {
	for _, client := range []string{"claude-code", "codex-cli"} {
		t.Run(client, func(t *testing.T) {
			ctx := t.Context()
			root, store := fixtureRepo(t), dir(t)
			r := registry(t, store)
			c, err := r.Enroll(ctx, root, Options{Capture: true, Conversations: true})
			must(t, err)
			src := event.Live(client)
			s, err := c.OpenCallback(ctx, src, "sample", true)
			must(t, err)
			prompt := Callback{Kind: "turn.started", Turn: "target"}
			other := prompt
			other.Turn = "other"
			must(t, c.AcceptCallback(ctx, src, "sample", other))
			ref := LiveRef{Reference: Reference{Item: "shared"}}
			start := Callback{Turn: prompt.Turn, Kind: "call.started", Op: "shell", Ref: ref}
			result := Callback{Turn: prompt.Turn, Kind: "call.returned", Result: "ok", Ref: ref}
			pending := make(chan error, 2)
			for _, h := range []Callback{start, result} {
				go func() { pending <- c.AcceptCallback(ctx, src, "sample", h) }()
			}
			select {
			case err := <-pending:
				t.Fatalf("tool finished before its prompt: %v", err)
			case <-time.After(100 * time.Millisecond):
			}
			must(t, c.AcceptCallback(ctx, src, "sample", prompt))
			must(t, <-pending)
			must(t, <-pending)
			must(t, c.AcceptCallback(ctx, src, "sample", start))
			must(t, c.AcceptCallback(ctx, src, "sample", result))
			must(t, r.Close())
			r = registry(t, store)
			c, err = r.Resolve(ctx, root)
			must(t, err)
			reopened, err := c.OpenCallback(ctx, src, "sample", false)
			must(t, err)
			rows, err := reopened.Read(ctx)
			must(t, err)
			if reopened.ID() != s.ID() || len(rows) != 4 || rows[1].Event.Kind != "turn.started" ||
				rows[2].Event.Turn != 2 || rows[3].Event.Turn != 2 || rows[2].Event.Call == 0 ||
				rows[2].Event.Call != rows[3].Event.Call || rows[2].Event.Kind == rows[3].Event.Kind {
				t.Fatal("lost, duplicated or misattributed receipt", rows)
			}
		})
	}
}

func TestRacingToolRefusal(t *testing.T) {
	ctx := t.Context()
	root := fixtureRepo(t)
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	src := event.Live("claude-code")
	h := Callback{Turn: "absent", Kind: "call.started", Op: "shell", Ref: LiveRef{Reference: Reference{Item: "a"}}}
	if err := c.AcceptCallback(ctx, src, "sample", h); !errors.Is(err, ErrDenied) {
		t.Fatal("tool without startup", err)
	}
	s, err := c.OpenCallback(ctx, src, "sample", true)
	must(t, err)
	if err := c.AcceptCallback(ctx, src, "sample", h); !errors.Is(err, ErrGap) {
		t.Fatal("missing turn", err)
	}
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := c.AcceptCallback(short, src, "sample", h); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("did not respect caller deadline", err)
	}
	rows, err := s.Read(ctx)
	must(t, err)
	if len(rows) != 0 {
		t.Fatal("fabricated a turn", rows)
	}
	pending := make(chan error, 1)
	go func() { pending <- c.AcceptCallback(ctx, src, "sample", h) }()
	time.Sleep(100 * time.Millisecond)
	must(t, r.Disable(ctx, root, false))
	if err := <-pending; !errors.Is(err, ErrDenied) {
		t.Fatal("ignored suspension", err)
	}
}

func TestRacingToolCannotMoveSessions(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true})
	must(t, err)
	src := event.Live("codex-cli")
	s, err := c.OpenCallback(ctx, src, "sample", true)
	must(t, err)
	h := Callback{Turn: "target", Kind: "call.returned", Result: "ok", Ref: LiveRef{Reference: Reference{Item: "old"}}}
	pending := make(chan error, 1)
	go func() { pending <- c.AcceptCallback(ctx, src, "sample", h) }()
	time.Sleep(100 * time.Millisecond)
	must(t, s.Forget(ctx))
	replacement, err := c.OpenCallback(ctx, src, "sample", true)
	must(t, err)
	must(t, c.AcceptCallback(ctx, src, "sample", Callback{Kind: "turn.started", Turn: "target"}))
	if err := <-pending; !errors.Is(err, ErrDenied) {
		t.Fatal("in-flight result survived deletion", err)
	}
	rows, err := replacement.Read(ctx)
	must(t, err)
	if len(rows) != 1 || rows[0].Event.Kind != "turn.started" {
		t.Fatal("adopted a stale result", rows)
	}
}

func TestRacingToolCannotWaitThroughReceiver(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Injection: true})
	must(t, err)
	receiver, err := c.StartReceiver(ctx, "claude-code", "sample")
	must(t, err)
	h := Callback{Turn: "target", Kind: "call.started", Op: "shell", Ref: LiveRef{Reference: Reference{Item: "a"}}}
	if err := c.AcceptCallback(ctx, event.Live("claude-code"), "sample", h); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	if _, _, err := receiver.First(ctx, "target", Intent{}, inline); err == nil {
		t.Fatal("early tool did not block delivery")
	}
}
