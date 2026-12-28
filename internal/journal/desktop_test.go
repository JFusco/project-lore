package journal

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func desktopRoot(t *testing.T) string {
	t.Helper()
	root := fixtureRepo(t)
	must(t, os.WriteFile(filepath.Join(root, "lore-desktop-probe"), []byte("disposable-v1\n"), 0600))
	fixtureGit(t, root, "add", "lore-desktop-probe")
	fixtureCommit(t, root, "exercise")
	return root
}

func TestDesktopDriftAcrossReopen(t *testing.T) {
	ctx := t.Context()
	root, store := desktopRoot(t), dir(t)
	r := registry(t, store)
	c, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	id, before, err := c.ArmDesktop(ctx)
	must(t, err)
	noChange, err := c.RecoverDesktop(ctx, id, true)
	must(t, err)
	if *noChange.Desktop != (DesktopRecovery{Checked: true, StopReported: true}) {
		t.Fatal(noChange.Desktop)
	}
	must(t, r.Close())
	target := filepath.Join(root, "lore-desktop-effect")
	must(t, os.Mkdir(target, 0700))
	r = registry(t, store)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	var group sync.WaitGroup
	for range 3 {
		group.Go(func() {
			a, err := c.RecoverDesktop(ctx, id, false)
			if err != nil || a.Task != before.Task || a.ID != before.ID || *a.Desktop != (DesktopRecovery{Checked: true, Drift: true, StopReported: true}) {
				t.Error("divergent recovery", err)
			}
		})
	}
	group.Wait()
	rows, _, err := c.Recent(ctx)
	must(t, err)
	if len(rows) != 1 || len(rows[0].Entries) != 0 || rows[0].Source.CanRecord() || rows[0].Attempt.Task != before.Task || !rows[0].Attempt.Desktop.Drift {
		t.Fatal("missing probe or invented native receipt")
	}
	must(t, os.Remove(target))
	a, err := c.RecoverDesktop(ctx, id, false)
	must(t, err)
	if !a.Desktop.Disputed || !a.Desktop.Drift {
		t.Fatal("lost conflicting observation")
	}
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("recreated marker")
	}
	must(t, os.Mkdir(target, 0700))
	a, err = c.RecoverDesktop(ctx, id, false)
	must(t, err)
	if !a.Desktop.Disputed {
		t.Fatal("dispute cleared")
	}
}

func TestDesktopScopeAndDeletion(t *testing.T) {
	ctx := t.Context()
	root := desktopRoot(t)
	r := registry(t, dir(t))
	ordinary, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true})
	must(t, err)
	if _, _, err = ordinary.ArmDesktop(ctx); err == nil {
		t.Fatal("accepted ordinary checkout")
	}
	off, err := r.Enroll(ctx, desktopRoot(t), Options{Handoff: true})
	must(t, err)
	if _, _, err = off.ArmDesktop(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("capture off", err)
	}
	c, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	target := filepath.Join(root, "lore-desktop-effect")
	must(t, os.Mkdir(target, 0700))
	if _, _, err = c.ArmDesktop(ctx); err == nil {
		t.Fatal("accepted pre-existing effect")
	}
	must(t, os.Remove(target))
	id, _, err := c.ArmDesktop(ctx)
	must(t, err)
	for _, src := range []event.Source{desktopSource(), event.Live("codex-desktop"), event.Live("codex-cli")} {
		if _, err = c.Resume(ctx, src, id); !errors.Is(err, ErrDenied) {
			t.Fatal("accepted producer", err)
		}
	}
	live, err := c.Stage(ctx, event.Live("codex-desktop"), "desktop", nil)
	must(t, err)
	deny := func(checkout Checkout, session int64) {
		t.Helper()
		if a, err := checkout.RecoverDesktop(ctx, session, true); !errors.Is(err, ErrDenied) || a != nil {
			t.Fatal("unexpected recovery", err)
		}
	}
	deny(c, live.ID())
	other, err := r.Enroll(ctx, desktopRoot(t), Options{Capture: true})
	must(t, err)
	deny(other, id)
	must(t, os.Symlink(t.TempDir(), target))
	a, err := c.RecoverDesktop(ctx, id, false)
	must(t, err)
	if !a.Desktop.Disputed || a.Desktop.StopReported {
		t.Fatal("accepted symlink or retained denied report")
	}
	must(t, r.Disable(ctx, root, true))
	deny(c, id)
	fresh, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	deny(fresh, id)
	must(t, r.Forget(ctx, root))
	deny(c, id)
	var count int
	must(t, r.j.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM desktop_probes").Scan(&count))
	if count != 0 {
		t.Fatal("probe survived deletion")
	}
}

func TestDesktopRevocation(t *testing.T) {
	for _, reason := range []string{"revision", "expiry", "pause"} {
		t.Run(reason, func(t *testing.T) {
			ctx := t.Context()
			root := desktopRoot(t)
			r := registry(t, dir(t))
			c, err := r.Enroll(ctx, root, Options{Capture: true})
			must(t, err)
			id, _, err := c.ArmDesktop(ctx)
			must(t, err)
			switch reason {
			case "revision":
				fixtureCommit(t, root, "changed")
			case "expiry":
				later := r.now().Add(25 * time.Hour)
				r.now = func() time.Time { return later }
			case "pause":
				must(t, r.Disable(ctx, root, false))
			}
			if a, err := c.RecoverDesktop(ctx, id, true); err == nil || a != nil {
				t.Fatal("stale grant")
			}
			if rows, _, err := c.Recent(ctx); err == nil || len(rows) != 0 {
				t.Fatal("recent disclosed revoked probe")
			}
		})
	}
}

func TestDesktopActivity(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	root := desktopRoot(t)
	now := r.now()
	r.now = func() time.Time { return now }
	c, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	id, _, err := c.ArmDesktop(ctx)
	must(t, err)
	now = now.Add(time.Minute)
	_, err = c.Stage(ctx, recorder, "other", nil)
	must(t, err)
	now = now.Add(time.Minute)
	_, err = c.RecoverDesktop(ctx, id, false)
	must(t, err)
	first := now.UnixMilli()
	check := func(want int64) {
		t.Helper()
		rows, _, err := c.Recent(ctx)
		must(t, err)
		if len(rows) != 2 || rows[0].ID != id || rows[0].ReceivedMS != want {
			t.Fatal("unexpected receipt order or time")
		}
	}
	check(first)
	now = now.Add(time.Minute)
	_, err = c.RecoverDesktop(ctx, id, false)
	must(t, err)
	check(first)
	must(t, os.Mkdir(filepath.Join(root, "lore-desktop-effect"), 0700))
	_, err = c.RecoverDesktop(ctx, id, false)
	must(t, err)
	check(now.UnixMilli())
}
