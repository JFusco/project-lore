package journal

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/project"
)

func TestEnrollmentIdentity(t *testing.T) {
	ctx := t.Context()
	root, other := fixtureRepo(t), fixtureRepo(t)
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, root, Options{})
	must(t, err)
	if _, err = c.OpenStream(ctx, event.ClaudeCode(), "demo"); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "alias")
	must(t, os.Symlink(root, link))
	via, err := r.Resolve(ctx, link)
	must(t, err)
	if via.checkout != c.checkout {
		t.Fatal("alias minted a new identity")
	}
	must(t, os.Remove(link))
	must(t, os.Symlink(other, link))
	if _, err = via.Search(ctx, "demo"); err == nil {
		t.Fatal("retargeted alias")
	}
	sibling := filepath.Join(t.TempDir(), "sibling")
	fixtureGit(t, root, "worktree", "add", "--detach", sibling)
	copyRoot := filepath.Join(t.TempDir(), "copy")
	must(t, os.CopyFS(copyRoot, os.DirFS(root)))
	for _, path := range []string{link, sibling, copyRoot} {
		if _, err = r.Resolve(ctx, path); err == nil {
			t.Fatal("unapproved checkout")
		}
	}
	fixtureGit(t, root, "checkout", "-qb", "switch")
	if _, err = r.Resolve(ctx, root); !errors.Is(err, ErrDenied) {
		t.Fatal("same commit, different branch", err)
	}
	fixtureGit(t, root, "checkout", "-q", "-")
	if _, err = r.Resolve(ctx, root); !errors.Is(err, ErrDenied) {
		t.Fatal("switch back", err)
	}
	_, err = r.Enroll(ctx, root, Options{})
	must(t, err)
	fixtureCommit(t, root, "advance")
	fixtureGit(t, root, "reset", "--hard", "HEAD^")
	if _, err = r.Resolve(ctx, root); !errors.Is(err, ErrDenied) {
		t.Fatal("rollback", err)
	}
}

func TestEnrollmentGeneration(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	c, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	s, err := c.OpenStream(ctx, event.ClaudeCode(), "sample")
	must(t, err)
	e := event.Event{Version: 1, Turn: 1, Seq: 1, Kind: "turn.started"}
	if _, _, err = s.RecordStream(ctx, e, Reference{}, 0, content.Filter("sample")); !errors.Is(err, ErrDenied) {
		t.Fatal("text retention", err)
	}
	_, _, err = s.RecordStream(ctx, e, Reference{}, 0, content.Value{})
	must(t, err)
	must(t, r.Disable(ctx, root, false))
	if _, err = s.Read(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	if _, err = r.Approve(ctx, root); !errors.Is(err, ErrDenied) {
		t.Fatal("manual bypass", err)
	}
	renewed, err := r.Enroll(ctx, root, Options{Capture: true, Text: true})
	must(t, err)
	if _, err = s.Read(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("stale handle", err)
	}
	if _, err = renewed.Resume(ctx, event.ClaudeCode(), s.ID()); !errors.Is(err, ErrDenied) {
		t.Fatal("stale session", err)
	}
	if h, _, err := renewed.Recent(ctx); err != nil || len(h) != 0 {
		t.Fatal("stale history", err)
	}
	fresh, err := renewed.OpenStream(ctx, event.ClaudeCode(), "sample")
	must(t, err)
	if fresh.ID() == s.ID() {
		t.Fatal("old stream")
	}
	_, _, err = fresh.RecordStream(ctx, e, Reference{}, 0, content.Filter("sample"))
	must(t, err)
	must(t, r.Close())
	r = registry(t, path)
	_, err = r.Resolve(ctx, root)
	must(t, err)
	r.now = func() time.Time { return time.Now().Add(24 * time.Hour) }
	if _, err = r.Resolve(ctx, root); !errors.Is(err, ErrDenied) {
		t.Fatal("expired", err)
	}
	must(t, r.Forget(ctx, root))
	for _, table := range []string{"session_grants", "enrollments"} {
		var n int
		must(t, r.j.db.QueryRow("SELECT count(*) FROM "+table).Scan(&n))
		if n != 0 {
			t.Fatal(table, n)
		}
	}
}

func TestEnrollmentConflictOnReenable(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	old, err := r.Enroll(ctx, root, Options{Injection: true})
	must(t, err)
	marker := filepath.Join(root, ".git", "lore-enrollment-v1")
	original, err := os.ReadFile(marker)
	must(t, err)
	must(t, os.WriteFile(marker, []byte("foreign"), 0600))
	if _, err = r.Enroll(ctx, root, Options{}); !errors.Is(err, project.ErrMarkerConflict) {
		t.Fatal("expected marker conflict", err)
	}
	must(t, os.WriteFile(marker, original, 0600))
	if _, err = old.Search(ctx, "lesson"); !errors.Is(err, ErrDenied) {
		t.Fatal("old handle survived restoration", err)
	}
	must(t, r.Close())
	r = registry(t, path)
	state, err := r.Enrollment(ctx, root)
	must(t, err)
	if state.State != "suspended" || state.Options != (Options{}) {
		t.Fatal(state)
	}
	_, err = r.Enroll(ctx, root, Options{})
	must(t, err)
	_, err = r.Resolve(ctx, root)
	must(t, err)
	old.registry = r
	if _, err = old.Search(ctx, "lesson"); !errors.Is(err, ErrDenied) {
		t.Fatal("old generation returned after a fresh enrollment", err)
	}
}

func TestEnrollmentConflict(t *testing.T) {
	ctx := t.Context()
	root := fixtureRepo(t)
	marker := filepath.Join(root, ".git", "lore-enrollment-v1")
	foreign := filepath.Join(root, "other")
	must(t, os.WriteFile(foreign, []byte("foreign"), 0600))
	must(t, os.Symlink(foreign, marker))
	r := registry(t, dir(t))
	if _, err := r.Enroll(ctx, root, Options{}); !errors.Is(err, project.ErrMarkerConflict) {
		t.Fatal("expected marker conflict", err)
	}
	if _, err := r.Resolve(ctx, root); err == nil {
		t.Fatal("partial grant")
	}
	must(t, os.Remove(marker))
	_, err := r.Enroll(ctx, root, Options{Injection: true})
	must(t, err)
	orig, err := os.ReadFile(marker)
	must(t, err)
	must(t, os.WriteFile(marker, []byte("conflict"), 0600))
	result, err := r.Enrollment(ctx, root)
	must(t, err)
	if result.State != "suspended" || result.Injection {
		t.Fatal(result)
	}
	if err = r.Disable(ctx, root, true); err == nil {
		t.Fatal("foreign marker")
	}
	if got, err := os.ReadFile(marker); err != nil || string(got) != "conflict" {
		t.Fatal("removed unowned file")
	}
	must(t, os.WriteFile(marker, orig, 0600))
	if _, err = r.Resolve(ctx, root); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	must(t, r.Disable(ctx, root, true))
	if _, err = os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	_, err = r.Enroll(ctx, root, Options{})
	must(t, err)
}
