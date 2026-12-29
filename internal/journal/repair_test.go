package journal

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
)

func repairBase(t *testing.T, r *Registry, root, initial string) Checkout {
	t.Helper()
	must(t, os.WriteFile(filepath.Join(root, "profile.txt"), []byte("local"), 0600))
	fixtureGit(t, root, "add", "--", "profile.txt")
	commitReviewState(t, root, initial)
	c, err := r.Enroll(t.Context(), root, Options{Capture: true})
	must(t, err)
	return c
}

func editFixture(t *testing.T, r Repair, value string) Edit {
	t.Helper()
	// Reuse the fixture writer without changing the pinned condition.
	writer := r.v
	writer.q.Expected = value
	return Edit{Production: produce(t, writer, "success"), Task: r.plan.Task, Client: r.plan.Client, Target: r.plan.Condition.Path, Digest: sha256.Sum256([]byte(value)), Settled: true}
}

func TestSupervisedRepair(t *testing.T) {
	ctx := t.Context()
	for _, client := range []string{"codex-cli", "claude-code"} {
		t.Run(client, func(t *testing.T) {
			for _, scenario := range []struct {
				name, check, before, after string
				outcome                    evidence.Outcome
				invalid                    bool
			}{
				{"fixed", ExactFile, "failed", "ready", evidence.Recovered, false},
				{"persistent", ExactFile, "failed", "bad", evidence.Persisted, false},
				{"retry", ExactFile, "failed", "failed", evidence.Unchanged, false},
				{"suite", JSONLayout, "[1]", "[\n  1\n]\n", evidence.Recovered, false},
				{"skipped", JSONLayout, "[1]", "", evidence.Inconclusive, false},
				{"different data", JSONLayout, "[1]", "[]\n", evidence.Inconclusive, false},
				{"partial", JSONLayout, "[1]", "[1]\n", evidence.Persisted, false},
				{"pending", ExactFile, "failed", "ready", evidence.Inconclusive, true},
				{"foreign actor", ExactFile, "failed", "ready", evidence.Inconclusive, true},
				{"wrong target", ExactFile, "failed", "ready", evidence.Inconclusive, true},
				{"other content", ExactFile, "failed", "ready", evidence.Inconclusive, true},
			} {
				t.Run(scenario.name, func(t *testing.T) {
					reg, root := registry(t, dir(t)), fixtureRepo(t)
					c := repairBase(t, reg, root, scenario.before)
					q := Condition{Path: "state.txt", Goal: "Verify this setting.", Prerequisite: "profile.txt"}
					if scenario.check == ExactFile {
						q.Expected = "ready"
					}
					check, err := c.PrepareRepair(ctx, RepairPlan{Client: client, Task: "job", Condition: q, Check: scenario.check, Origin: "independent"})
					must(t, err)
					w := editFixture(t, check, scenario.after)
					bad := w
					switch scenario.name {
					case "pending":
						bad.Settled = false
					case "foreign actor":
						bad.Client = "other"
					case "wrong target":
						bad.Target = "elsewhere"
					case "other content":
						bad.Digest = sha256.Sum256([]byte("different"))
					}
					got, err := check.Verify(ctx, bad)
					if got != scenario.outcome || (err != nil) != scenario.invalid {
						t.Fatalf("%v %v", got, err)
					}
					if _, err = check.Verify(ctx, w); err == nil {
						t.Fatal("spent approval reused")
					}
					if _, err = reg.Resolve(ctx, root); err == nil {
						t.Fatal("child access granted")
					}
					var stored string
					must(t, reg.j.db.QueryRow("SELECT outcome FROM cases WHERE id=?", check.Case()).Scan(&stored))
					if stored != string(got) {
						t.Fatal("wrong recorded outcome", stored)
					}
				})
			}
		})
	}
}

func TestRepairSelection(t *testing.T) {
	ctx := t.Context()
	c := repairBase(t, registry(t, dir(t)), fixtureRepo(t), "[]\n")
	for _, v := range []RepairPlan{
		{Client: "codex-cli", Task: "job", Check: JSONLayout, Condition: Condition{Path: "state.txt", Goal: "Check layout."}, Origin: "independent"},
		{Client: "claude-code", Task: "job", Check: "unknown", Condition: Condition{Path: "state.txt", Goal: "Check layout."}, Origin: "independent"},
		{Client: "codex-desktop", Task: "job", Check: ExactFile, Condition: Condition{Path: "state.txt", Goal: "Check layout."}, Origin: "independent"},
	} {
		if _, err := c.PrepareRepair(ctx, v); err == nil {
			t.Fatal("qualified an unsupported or passing baseline")
		}
	}
}

func markerPlan() RepairPlan {
	return RepairPlan{Client: "codex-cli", Task: "one", Origin: "independent", Check: ExactFile,
		Condition: Condition{Path: "state.txt", Goal: "Verify this setting.", Expected: "ready"}}
}

func TestRepairDenied(t *testing.T) {
	t.Run("after reads", func(t *testing.T) { deniedSelection(t, 2) })
	t.Run("after eviction", func(t *testing.T) { deniedSelection(t, 4) })
}

func deniedSelection(t *testing.T, validReads int) {
	ctx := t.Context()
	location, root := dir(t), fixtureRepo(t)
	reg := registry(t, location)
	c := repairBase(t, reg, root, "failed")
	prior := record(t, c)
	// Retaining the selection would evict the previous session.
	reg.limit = 1
	now := time.Now().Add(time.Minute)
	var reads int
	reg.now = func() time.Time {
		reads++
		// The sweep and entry check see a valid enrollment. The grant
		// expires before preparation can publish its selection.
		if reads > validReads {
			return now.Add(25 * time.Hour)
		}
		return now
	}
	if _, err := c.PrepareRepair(ctx, markerPlan()); !errors.Is(err, ErrDenied) {
		t.Fatal("grant was not denied", err)
	}
	must(t, reg.Close())
	reg = registry(t, location)
	var state string
	must(t, reg.j.db.QueryRow("SELECT state FROM enrollments").Scan(&state))
	if state != "suspended" {
		t.Fatal("grant suspension lost")
	}
	_, err := reg.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	var id int64
	must(t, reg.j.db.QueryRow("SELECT id FROM sessions WHERE id=?", prior.ID()).Scan(&id))
	for _, table := range []string{"sessions", "proposals", "cases", "repair_checks"} {
		var count int
		must(t, reg.j.db.QueryRow("SELECT count(*) FROM "+table).Scan(&count))
		if table == "sessions" {
			count--
		}
		if count != 0 {
			t.Error("denied repair changed", table)
		}
	}
}

func TestRepairBudget(t *testing.T) {
	ctx := t.Context()
	reg := registry(t, dir(t))
	c := repairBase(t, reg, fixtureRepo(t), "failed")
	now := time.Now()
	reg.now = func() time.Time { return now }
	ticket, err := c.PrepareRepair(ctx, markerPlan())
	must(t, err)
	must(t, reg.j.db.QueryRow("SELECT 160+length(summary||reason) FROM proposals").Scan(&reg.limit))
	now = now.Add(time.Minute)
	s, err := c.Start(ctx, event.Fixture())
	must(t, err)
	if ok, err := s.Append(ctx, []byte(first)); !ok || err != nil {
		t.Error("new session evicted", err)
	}
	if rows, err := s.Read(ctx); err != nil || len(rows) != 1 {
		t.Error("unreadable", err)
	}
	if err := ticket.Ready(ctx, sha256.Sum256([]byte("failed"))); !errors.Is(err, ErrDenied) {
		t.Error("old session retained", err)
	}
	reg.limit = 1
	if _, err := c.PrepareRepair(ctx, markerPlan()); !errors.Is(err, ErrExpired) {
		t.Error("expected whole-session eviction", err)
	}
	var count int
	must(t, reg.j.db.QueryRow("SELECT count(*) FROM repair_checks").Scan(&count))
	if count != 0 {
		t.Error("repair receipts retained")
	}
}
