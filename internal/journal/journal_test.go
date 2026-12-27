package journal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/JFusco/project-lore/internal/event"
)

var scope = event.Scope{Project: 1, Checkout: 1, Client: "codex-cli", Session: 1}

const first = `{"v":1,"seq":1,"turn":1,"kind":"turn.started"}`
const next = `{"v":1,"seq":2,"turn":1,"kind":"turn.interrupted"}`

func dir(t *testing.T) string {
	d := t.TempDir()
	if err := os.Chmod(d, 0700); err != nil {
		t.Fatal(err)
	}
	return d
}

func open(t *testing.T, d string) *Journal {
	j, err := Open(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { j.Close() })
	return j
}

func TestJournalRecovery(t *testing.T) {
	d := dir(t)
	ctx := t.Context()
	j := open(t, d)
	if err := j.ProbeFTS(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Append(ctx, scope, []byte(next)); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	if ok, err := j.Append(ctx, scope, []byte(first)); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	j = open(t, d)
	if ok, err := j.Append(ctx, scope, []byte(`{"seq":1, "kind":"turn.started","turn":1,"v":1}`)); ok || err != nil {
		t.Fatal(ok, err)
	}
	if _, err := j.Append(ctx, scope, []byte(`{"seq":1,"kind":"gap","turn":1,"v":1}`)); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if ok, err := j.Append(ctx, scope, []byte(next)); !ok || err != nil {
		t.Fatal(ok, err)
	}
	rows, err := j.Read(ctx, scope)
	if err != nil || len(rows) != 2 || !rows[0].Conflicted || rows[0].Event.Kind != "turn.started" || rows[0].ReceivedMS <= 0 {
		t.Fatal(rows, err)
	}
	for _, other := range []event.Scope{{Project: 2, Checkout: 1, Client: "codex-cli", Session: 1}, {Project: 1, Checkout: 2, Client: "codex-cli", Session: 1}, {Project: 1, Checkout: 1, Client: "codex-desktop", Session: 1}, {Project: 1, Checkout: 1, Client: "codex-cli", Session: 2}} {
		if rows, err := j.Read(ctx, other); err != nil || len(rows) != 0 {
			t.Fatal(rows, err)
		}
		if ok, err := j.Append(ctx, other, []byte(first)); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
}

func TestIsolation(t *testing.T) {
	d := dir(t)
	if err := os.Chmod(d, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), d); !errors.Is(err, ErrPrivate) {
		t.Fatal(err)
	}
	path := dir(t)
	if err := os.Symlink(filepath.Join(d, "other"), filepath.Join(path, "lore.sqlite")); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), path); !errors.Is(err, ErrPrivate) {
		t.Fatal(err)
	}
	j := open(t, dir(t))
	if _, err := j.Read(t.Context(), event.Scope{}); !errors.Is(err, event.ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := j.Append(t.Context(), scope, []byte(`{"prompt":"DEMO_SECRET"}`)); err != event.ErrInvalid {
		t.Fatal(err)
	}
	if rows, err := j.Read(t.Context(), scope); len(rows) != 0 || err != nil {
		t.Fatal(err)
	}
}

func TestFailureCannotAdvanceCursor(t *testing.T) {
	j := open(t, dir(t))
	ctx := t.Context()
	if _, err := j.db.Exec(`CREATE TRIGGER fail AFTER INSERT ON observations BEGIN SELECT RAISE(ABORT,'disk unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Append(ctx, scope, []byte(first)); err == nil {
		t.Fatal("failed write accepted")
	}
	if _, err := j.db.Exec("DROP TRIGGER fail"); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := j.Append(cancelled, scope, []byte(first)); err == nil {
		t.Fatal("cancelled transaction accepted")
	}
	if _, err := j.Append(ctx, scope, []byte(next)); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	if ok, err := j.Append(ctx, scope, []byte(first)); !ok || err != nil {
		t.Fatal(err)
	}
}

func TestTwoWriters(t *testing.T) {
	d := dir(t)
	a, b := open(t, d), open(t, d)
	type result struct {
		inserted bool
		err      error
	}
	done := make(chan result, 2)
	for _, db := range []*Journal{a, b} {
		go func() { ok, err := db.Append(t.Context(), scope, []byte(first)); done <- result{ok, err} }()
	}
	x, y := <-done, <-done
	if x.err != nil || y.err != nil || x.inserted == y.inserted {
		t.Fatal(x, y)
	}
}
