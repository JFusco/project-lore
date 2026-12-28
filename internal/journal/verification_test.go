package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
)

func prepareRepair(t *testing.T) Verification {
	t.Helper()
	ctx := t.Context()
	root := fixtureRepo(t)
	must(t, os.WriteFile(filepath.Join(root, "profile.txt"), []byte("local"), 0600))
	fixtureGit(t, root, "add", "--", "profile.txt")
	commitReviewState(t, root, "pending")
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, root, Options{Capture: true, Handoff: true, Injection: true})
	must(t, err)
	s, err := c.OpenStream(ctx, event.ClaudeCode(), "first")
	must(t, err)
	q := Condition{Path: "state.txt", Expected: "ready", Prerequisite: "profile.txt", Goal: "Update the marker."}
	var seq int64
	recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.started"}, Reference{})
	call := recordReviewWrite(t, s, &seq, q.Path)
	recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.completed"}, Reference{})
	receipt, err := c.StartCheck(ctx, s.ID(), call, q)
	must(t, err)
	wrong := q
	wrong.Expected = "something else"
	if _, err = c.PrepareVerification(ctx, s.ID(), receipt.Case, wrong); err == nil {
		t.Fatal("changed condition")
	}
	v, err := c.PrepareVerification(ctx, s.ID(), receipt.Case, q)
	must(t, err)
	return v
}

// The fixture owns the writer. Bind its commit-tree output before publishing
// the ref, independently of the observed client stream.
func produce(t *testing.T, v Verification, mode string) Production {
	t.Helper()
	root := v.base.root
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Dir = root
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		out, err := cmd.Output()
		must(t, err)
		return strings.TrimSpace(string(out))
	}
	if mode == "grandchild" {
		fixtureCommit(t, root, "skip")
	}
	if mode == "prerequisite" {
		must(t, os.WriteFile(filepath.Join(root, v.q.Prerequisite), []byte("remote"), 0600))
	}
	value := v.q.Expected
	if mode == "failed" {
		value = "still wrong"
	}
	if mode == "missing" {
		must(t, os.Remove(filepath.Join(root, v.q.Path)))
	} else {
		must(t, os.WriteFile(filepath.Join(root, v.q.Path), []byte(value), 0600))
	}
	git("add", "-A")
	base := git("rev-parse", "HEAD")
	args := []string{"commit-tree", git("write-tree"), "-m", "repair", "-p", base}
	if mode == "merge" {
		args = append(args, "-p", git("rev-parse", "HEAD^"))
	}
	oid := git(args...)
	raw, err := hex.DecodeString(oid)
	must(t, err)
	w := Production{Session: v.session, Case: v.id, Revision: sha256.Sum256(raw)}
	git("update-ref", "HEAD", oid, base)
	return w
}

func TestVerificationOnce(t *testing.T) {
	ctx := t.Context()
	v := prepareRepair(t)
	c := v.base
	w := produce(t, v, "success")
	type result struct {
		out evidence.Outcome
		err error
	}
	results := make(chan result, 6)
	var path string
	must(t, c.registry.j.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	second := v
	second.base.registry = registry(t, filepath.Dir(path))
	for i := range cap(results) {
		ticket := v
		if i%2 == 1 {
			ticket = second
		}
		go func() { out, err := ticket.Verify(ctx, w); results <- result{out, err} }()
	}
	successes := 0
	for range cap(results) {
		got := <-results
		if got.out == evidence.Recovered && got.err == nil {
			successes++
		} else if got.out != evidence.Inconclusive || !errors.Is(got.err, ErrDenied) {
			t.Fatal(got)
		}
	}
	if successes != 1 {
		t.Fatal("winners", successes)
	}
	if _, err := c.registry.Resolve(ctx, c.root); !errors.Is(err, ErrDenied) {
		t.Fatal("advanced", err)
	}
	if _, err := c.OpenStream(ctx, event.ClaudeCode(), "other"); !errors.Is(err, ErrDenied) {
		t.Fatal("capture", err)
	}
	if _, err := c.Search(ctx, "marker"); !errors.Is(err, ErrDenied) {
		t.Fatal("lessons", err)
	}
	if _, _, err := c.Recent(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("history", err)
	}
	if _, err := c.registry.Approve(ctx, c.root); !errors.Is(err, ErrDenied) {
		t.Fatal("bypass", err)
	}
	fresh, err := c.registry.Enroll(ctx, c.root, Options{})
	must(t, err)
	if _, err = fresh.Resume(ctx, event.ClaudeCode(), v.session); !errors.Is(err, ErrDenied) {
		t.Fatal("resumed old session", err)
	}
}

func TestVerificationMarkerConflict(t *testing.T) {
	ctx := t.Context()
	v := prepareRepair(t)
	w := produce(t, v, "success")
	r, root := v.base.registry, v.base.root
	marker := filepath.Join(root, ".git", "lore-enrollment-v1")
	original, err := os.ReadFile(marker)
	must(t, err)
	must(t, os.WriteFile(marker, []byte("foreign"), 0600))
	if got, err := v.Verify(ctx, w); got != evidence.Inconclusive || !errors.Is(err, ErrDenied) {
		t.Fatal(got, err)
	}
	must(t, os.WriteFile(marker, original, 0600))
	var db string
	must(t, r.j.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&db))
	must(t, r.Close())
	r = registry(t, filepath.Dir(db))
	v.base.registry = r
	if got, err := v.Verify(ctx, w); got != evidence.Inconclusive || !errors.Is(err, ErrDenied) {
		t.Fatal("restored marker revived proof", got, err)
	}
	state, err := r.Enrollment(ctx, root)
	must(t, err)
	if state.State != "suspended" {
		t.Fatal(state)
	}
	var outcome string
	must(t, r.j.db.QueryRow("SELECT outcome FROM cases WHERE id=?", v.id).Scan(&outcome))
	if outcome != "baseline_failed" {
		t.Fatal("conflict spent the claim", outcome)
	}

	_, err = r.Enroll(ctx, root, Options{})
	must(t, err)
	must(t, os.WriteFile(marker, []byte("foreign"), 0600))
	if _, err = v.Verify(ctx, w); !errors.Is(err, ErrDenied) {
		t.Fatal("old proof accepted after renewal", err)
	}
	must(t, os.WriteFile(marker, original, 0600))
	_, err = r.Resolve(ctx, root)
	must(t, err)
}

func TestVerificationControls(t *testing.T) {
	for _, mode := range []string{"failed", "crash", "missing", "wrong-task", "wrong-case", "unwitnessed", "different-writer", "prerequisite", "merge", "grandchild", "rollback", "revoked", "expired", "renewed", "disputed"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			v := prepareRepair(t)
			c := v.base
			r := c.registry
			w := produce(t, v, mode)
			switch mode {
			case "crash":
				must(t, v.claim(ctx, w))
				var db string
				must(t, r.j.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&db))
				must(t, r.Close())
				r = registry(t, filepath.Dir(db))
				v.base.registry = r
			case "wrong-task":
				w.Session++
			case "wrong-case":
				w.Case++
			case "unwitnessed":
				w = Production{}
			case "different-writer":
				w.Revision[0] ^= 1
			case "rollback":
				fixtureCommit(t, c.root, "next")
				fixtureGit(t, c.root, "reset", "--hard", "HEAD^")
			case "revoked":
				must(t, r.Disable(ctx, c.root, false))
			case "expired":
				r.now = func() time.Time { return time.Now().Add(25 * time.Hour) }
			case "renewed":
				_, err := r.Enroll(ctx, c.root, c.options)
				must(t, err)
			case "disputed":
				_, err := r.j.db.Exec("UPDATE observations SET conflict=1 WHERE session=?", v.session)
				must(t, err)
			}
			got, err := v.Verify(ctx, w)
			if mode == "failed" {
				if got != evidence.Persisted || err != nil {
					t.Fatal(got, err)
				}
			} else if got != evidence.Inconclusive || err == nil {
				t.Fatal(got, err)
			}
			if got, err = v.Verify(ctx, w); err == nil || got != evidence.Inconclusive {
				t.Fatal("replay", got, err)
			}
			var outcome string
			must(t, r.j.db.QueryRow("SELECT outcome FROM cases WHERE id=?", v.id).Scan(&outcome))
			if outcome == "verified_recovery" || (mode == "crash" || mode == "missing" || mode == "prerequisite" || mode == "merge") && outcome != "inconclusive" {
				t.Fatal(outcome)
			}
		})
	}
}
