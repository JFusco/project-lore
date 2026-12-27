package journal

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fixtureRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "first", "--allow-empty"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		must(t, cmd.Run())
	}
	return root
}

func registry(t *testing.T, path string) *Registry {
	t.Helper()
	r, err := OpenRegistry(t.Context(), path)
	must(t, err)
	t.Cleanup(func() { r.Close() })
	return r
}

func record(t *testing.T, c Checkout) Session {
	t.Helper()
	s, err := c.Start(t.Context(), event.Fixture())
	must(t, err)
	ok, err := s.Append(t.Context(), []byte(first))
	must(t, err)
	if !ok {
		t.Fatal("first record missing")
	}
	return s
}

func TestRestartPreservesOnlyAuthorizedSession(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	c, err := r.Approve(ctx, root)
	must(t, err)
	s := record(t, c)
	must(t, s.Backup(ctx))
	must(t, r.Close())
	r = registry(t, path)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	other, err := r.Approve(ctx, fixtureRepo(t))
	must(t, err)
	if _, err = other.Resume(ctx, event.Fixture(), s.ID()); !errors.Is(err, ErrDenied) {
		t.Fatal("cross-project access", err)
	}
	for _, src := range []event.Source{{Client: "codex-cli", Transport: "replay", Version: 1}, {Client: "fixture", Transport: "live", Version: 1}, {Client: "fixture", Transport: "replay", Version: 2}} {
		if _, err = c.Start(ctx, src); !errors.Is(err, ErrDenied) {
			t.Fatal("unauthorized source", err)
		}
	}
	s, err = c.Resume(ctx, event.Fixture(), s.ID())
	must(t, err)
	// Simulate loss of observations with the private control database intact.
	_, err = r.j.db.Exec("DELETE FROM observations")
	must(t, err)
	must(t, s.Restore(ctx))
	if ok, err := s.Append(ctx, []byte(first)); err != nil || ok {
		t.Fatal("duplicate after recovery", err)
	}
	if ok, err := s.Append(ctx, []byte(next)); err != nil || !ok {
		t.Fatal(err)
	}
	if err = s.Restore(ctx); !errors.Is(err, ErrSnapshot) {
		t.Fatal("stale restore", err)
	}
	rows, err := s.Read(ctx)
	must(t, err)
	if len(rows) != 2 || rows[1].Event.Kind != "turn.interrupted" {
		t.Fatal(rows)
	}
	must(t, s.Backup(ctx))
	if _, err = s.Append(ctx, []byte(`{"v":1,"seq":2,"turn":1,"kind":"turn.completed"}`)); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if err = s.Restore(ctx); !errors.Is(err, ErrSnapshot) {
		t.Fatal("conflict rollback", err)
	}
	rows, err = s.Read(ctx)
	must(t, err)
	if !rows[1].Conflicted {
		t.Fatal("lost durable conflict")
	}
}

func TestForgottenDataCannotReturnFromBackup(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	c, err := r.Approve(ctx, root)
	must(t, err)
	s := record(t, c)
	must(t, s.QueueExport(ctx))
	must(t, s.Backup(ctx))
	archive := filepath.Join(path, "recovery.sqlite")
	stale, err := os.ReadFile(archive)
	must(t, err)
	must(t, r.Forget(ctx, root))
	if _, err = s.Read(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("stale handle", err)
	}
	if _, err = s.Append(ctx, []byte(next)); !errors.Is(err, ErrDenied) {
		t.Fatal("stale writer", err)
	}
	checkEmpty := func(r *Registry) {
		t.Helper()
		for _, table := range []string{"observations INDEXED BY by_session", "sessions", "export_queue", "recovery.snapshot"} {
			var n int
			must(t, r.j.db.QueryRow("SELECT count(*) FROM "+table).Scan(&n))
			if n != 0 {
				t.Fatal("retained after deletion", table, n)
			}
		}
	}
	checkEmpty(r)
	must(t, r.Close())
	must(t, os.WriteFile(archive, stale, 0600))
	r = registry(t, path)
	c, err = r.Approve(ctx, root)
	must(t, err)
	if _, err = c.Resume(ctx, event.Fixture(), s.ID()); !errors.Is(err, ErrDenied) {
		t.Fatal("forgotten session restored", err)
	}
	checkEmpty(r)
}

func TestRetentionEvictsWholeSessions(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	now := time.Now()
	r.now = func() time.Time { return now }
	c, err := r.Approve(ctx, fixtureRepo(t))
	must(t, err)
	a := record(t, c)
	must(t, a.Backup(ctx))
	now = now.Add(time.Hour)
	// Use a tiny byte budget so two real sessions exceed it by one byte.
	r.limit = int64(2*len(first) - 1)
	b := record(t, c)
	if err := a.Restore(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("evicted session restored", err)
	}
	must(t, b.Backup(ctx))
	now = now.Add(30*24*time.Hour - time.Millisecond)
	if rows, err := b.Read(ctx); err != nil || len(rows) != 1 {
		t.Fatal("premature expiry", err)
	}
	now = now.Add(time.Millisecond)
	if _, err := b.Read(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("expired session visible", err)
	}
	if _, err := c.Resume(ctx, event.Fixture(), b.ID()); !errors.Is(err, ErrDenied) {
		t.Fatal("expired session reopened", err)
	}
	r.limit = 1
	over, err := c.Start(ctx, event.Fixture())
	must(t, err)
	if ok, err := over.Append(ctx, []byte(first)); ok || !errors.Is(err, ErrExpired) {
		t.Fatal("over-budget write reported success", err)
	}
}
