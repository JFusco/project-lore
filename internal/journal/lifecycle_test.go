package journal

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	fixtureGit(t, root, "init", "-q")
	fixtureCommit(t, root, "first")
	return root
}

func fixtureGit(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = root
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	must(t, cmd.Run())
}

func fixtureCommit(t *testing.T, root, message string) {
	t.Helper()
	fixtureGit(t, root, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", message, "--allow-empty")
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
	if len(rows) != 2 || !rows[1].Conflicted {
		t.Fatal("lost durable conflict")
	}
	must(t, s.Backup(ctx))
	if added, err := s.Append(ctx, []byte(next)); added || !errors.Is(err, ErrConflict) {
		t.Fatal("disputed redelivery", added, err)
	}
	_, err = r.j.db.ExecContext(ctx, "DELETE FROM observations WHERE session=?", s.ID())
	must(t, err)
	must(t, s.Restore(ctx))
	restored, err := s.Read(ctx)
	must(t, err)
	if !slices.Equal(restored, rows) {
		t.Fatal("backup after dispute lost committed evidence", restored)
	}
}

func TestMissingObservationPreservesRecovery(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	c, err := r.Approve(ctx, root)
	must(t, err)
	s, err := c.Start(ctx, event.Fixture())
	must(t, err)
	if rows, err := s.Read(ctx); err != nil || len(rows) != 0 {
		t.Fatal("empty session", rows, err)
	}
	for _, line := range []string{first, next} {
		if added, err := s.Append(ctx, []byte(line)); !added || err != nil {
			t.Fatal("append", added, err)
		}
	}
	if _, err := s.Append(ctx, []byte(`{"v":1,"seq":2,"turn":1,"kind":"turn.completed"}`)); !errors.Is(err, ErrConflict) {
		t.Fatal("expected dispute", err)
	}
	want, err := s.Read(ctx)
	must(t, err)
	if len(want) != 2 || !want[1].Conflicted || want[1].ReceivedMS <= 0 {
		t.Fatal("missing original evidence", want)
	}
	must(t, s.Backup(ctx))
	archive := filepath.Join(path, "recovery.sqlite")
	wantImage, err := os.ReadFile(archive)
	must(t, err)
	var wantDigest []byte
	var wantSize int64
	const metadata = "SELECT digest,size FROM sessions WHERE id=?"
	must(t, r.j.db.QueryRowContext(ctx, metadata, s.ID()).Scan(&wantDigest, &wantSize))

	_, err = r.j.db.ExecContext(ctx, "DELETE FROM observations WHERE session=? AND seq=2", s.ID())
	must(t, err)
	if rows, err := s.Read(ctx); rows != nil || !errors.Is(err, errIncomplete) {
		t.Fatal("partial session was readable", rows, err)
	}
	if added, err := s.Append(ctx, []byte(next)); added || !errors.Is(err, errIncomplete) {
		t.Fatal("append with missing observation", added, err)
	}
	if err := s.Backup(ctx); !errors.Is(err, errIncomplete) {
		t.Fatal("backup with missing observation", err)
	}
	image, err := os.ReadFile(archive)
	must(t, err)
	var gotDigest []byte
	var gotSize int64
	must(t, r.j.db.QueryRowContext(ctx, metadata, s.ID()).Scan(&gotDigest, &gotSize))
	if !bytes.Equal(image, wantImage) || !bytes.Equal(gotDigest, wantDigest) || gotSize != wantSize {
		t.Fatal("recovery image or metadata changed after rejected operations")
	}
	must(t, s.Restore(ctx))
	got, err := s.Read(ctx)
	must(t, err)
	if !slices.Equal(got, want) {
		t.Fatal("restore changed committed evidence", got)
	}
}

func TestQueuedAppendRechecksRevision(t *testing.T) {
	r := registry(t, dir(t))
	root := fixtureRepo(t)
	c, err := r.Approve(t.Context(), root)
	must(t, err)
	s := record(t, c)
	conn, err := r.j.db.Conn(t.Context())
	must(t, err)
	defer conn.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	waitCount := r.j.db.Stats().WaitCount
	done := make(chan error, 1)
	go func() {
		_, err := s.Append(ctx, []byte(next))
		done <- err
	}()
	for r.j.db.Stats().WaitCount == waitCount {
		if ctx.Err() != nil {
			t.Fatal("append did not wait for the registry connection")
		}
		time.Sleep(time.Millisecond)
	}
	fixtureCommit(t, root, "second")
	must(t, conn.Close())
	if err := <-done; !errors.Is(err, ErrDenied) {
		t.Fatal("queued append used stale approval", err)
	}
	entries, err := r.j.Read(t.Context(), s.scope())
	must(t, err)
	if len(entries) != 1 {
		t.Fatal("queued append changed observations", entries)
	}
	if _, err := r.Resolve(t.Context(), root); !errors.Is(err, ErrDenied) {
		t.Fatal("new revision used stale approval", err)
	}
	must(t, r.Forget(t.Context(), root))
	_, err = r.Approve(t.Context(), root)
	must(t, err)
	_, err = r.Resolve(t.Context(), root)
	must(t, err)
}

func TestUnknownRecoveryVersionPreservesImage(t *testing.T) {
	ctx := t.Context()
	path := dir(t)
	r := registry(t, path)
	c, err := r.Approve(ctx, fixtureRepo(t))
	must(t, err)
	s := record(t, c)
	must(t, s.Backup(ctx))
	must(t, r.Close())

	archive := filepath.Join(path, "recovery.sqlite")
	image, err := sql.Open("sqlite", archive)
	must(t, err)
	t.Cleanup(func() { image.Close() })
	// An orphan row makes it observable if registry startup prunes the image.
	_, err = image.ExecContext(ctx, "INSERT INTO snapshot SELECT 0,seq,received_ms,body,conflict FROM snapshot WHERE session=?", s.ID())
	must(t, err)
	_, err = image.ExecContext(ctx, "PRAGMA user_version=99")
	must(t, err)
	want, err := os.ReadFile(archive)
	must(t, err)
	if reopened, err := OpenRegistry(ctx, path); !errors.Is(err, ErrSchema) {
		if reopened != nil {
			reopened.Close()
		}
		t.Fatal("unsupported recovery schema was not rejected", err)
	}
	got, err := os.ReadFile(archive)
	must(t, err)
	var version, count int
	must(t, image.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	must(t, image.QueryRowContext(ctx, "SELECT COUNT(*) FROM snapshot").Scan(&count))
	if version != 99 || count != 2 || !bytes.Equal(got, want) {
		t.Fatal("unsupported recovery image changed", version, count)
	}
}

func TestRestoreRejectsNoncanonicalBody(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Approve(ctx, fixtureRepo(t))
	must(t, err)
	s := record(t, c)
	want, err := s.Read(ctx)
	must(t, err)
	must(t, s.Backup(ctx))

	const update = "UPDATE recovery.snapshot SET body=? WHERE session=? AND seq=1"
	var body []byte
	must(t, r.j.db.QueryRowContext(ctx, "SELECT body FROM recovery.snapshot WHERE session=? AND seq=1", s.ID()).Scan(&body))
	_, err = r.j.db.ExecContext(ctx, update, append(bytes.Clone(body), ' '), s.ID())
	must(t, err)
	if err := s.Restore(ctx); !errors.Is(err, event.ErrInvalid) {
		t.Fatal("noncanonical image was not rejected", err)
	}
	got, err := s.Read(ctx)
	must(t, err)
	if !slices.Equal(got, want) {
		t.Fatal("rejected restore changed live evidence", got)
	}

	_, err = r.j.db.ExecContext(ctx, update, body, s.ID())
	must(t, err)
	must(t, s.Restore(ctx))
	if added, err := s.Append(ctx, []byte(first)); added || err != nil {
		t.Fatal("canonical redelivery", added, err)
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
