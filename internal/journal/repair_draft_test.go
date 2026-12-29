package journal

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/evidence"
)

func TestRepairDraft(t *testing.T) {
	ctx := t.Context()
	root, location := fixtureRepo(t), dir(t)
	reg := registry(t, location)
	var c Checkout
	var group int64
	// Each case advances HEAD. A fresh approval is required for the
	// next baseline and to inspect even the first collecting group.
	run := func(client, task, origin, before, after string, want evidence.Outcome) Draft {
		t.Helper()
		c = repairBase(t, reg, root, before)
		plan := RepairPlan{Client: client, Task: task, Origin: origin, Check: JSONLayout, Condition: Condition{Path: "state.txt", Goal: "Format the record.", Prerequisite: "profile.txt"}}
		ticket, err := c.PrepareRepair(ctx, plan)
		must(t, err)
		got, err := ticket.Verify(ctx, editFixture(t, ticket, after))
		must(t, err)
		if got != want {
			t.Fatalf("unexpected outcome %s", got)
		}
		c, err = reg.Enroll(ctx, root, Options{Capture: true})
		must(t, err)
		drafts, err := c.Drafts(ctx, 0, true)
		must(t, err)
		if len(drafts) != 1 || group != 0 && group != drafts[0].ID {
			t.Fatal("split draft")
		}
		group = drafts[0].ID
		detail, err := c.ReviewDetail(ctx, group)
		must(t, err)
		return detail.Draft
	}
	first := run("codex-cli", "one", "independent", "[1]", "[\n  1\n]\n", evidence.Recovered)
	if first.Review != "" || first.State != "collecting" || first.Suggestion != "" {
		t.Fatal(first)
	}
	rows, _, err := c.Recent(ctx)
	must(t, err)
	if len(rows) != 1 || rows[0].Repair == nil || !strings.Contains(rows[0].Repair.Explanation, "second") || len(rows[0].Entries) > 0 {
		t.Fatal("missing case summary")
	}
	for i, origin := range []string{"handoff", "exposed", "unknown", "independent"} {
		task := origin
		if i == 3 {
			task = "one"
		}
		d := run("claude-code", task, origin, "[2]", "[\n  2\n]\n", evidence.Recovered)
		if d.Review != "" || len(d.Support) != 1 {
			t.Fatal("overlap credited", origin)
		}
	}
	d := run("claude-code", "repeat", "independent", "[1]", "[\n  1\n]\n", evidence.Recovered)
	if len(d.Support) != 1 {
		t.Fatal("reverted task")
	}
	d = run("claude-code", "two", "independent", "[3]", "[\n  3\n]\n", evidence.Recovered)
	if d.State != "pending" || len(d.Support) != 2 || d.Review == "" || !ValidProposalText(d.Suggestion) || len(d.Producers) != 2 {
		t.Fatal(d)
	}
	if hits, err := c.Search(ctx, "JSON"); err != nil || len(hits) != 0 {
		t.Fatal("premature recall")
	}
	stale := Decision{Action: "approve", Review: d.Review, Text: d.Suggestion}
	d = run("codex-cli", "other", "independent", "[4]", "[4]\n", evidence.Persisted)
	if len(d.Failures) != 1 || len(d.Support) != 2 {
		t.Fatal("conflicting evidence")
	}
	if _, err = c.Decide(ctx, d.ID, stale); !errors.Is(err, ErrReview) {
		t.Fatal("stale decision", err)
	}
	v, err := c.Decide(ctx, d.ID, Decision{"approve", d.Review, "Edited JSON advice."})
	must(t, err)
	must(t, reg.Close())
	reg = registry(t, location)
	c, err = reg.Resolve(ctx, root)
	must(t, err)
	if hits, err := c.Search(ctx, "JSON"); err != nil || len(hits) != 1 || hits[0].Advice != "Edited JSON advice." {
		t.Fatal("changed approval", err)
	}
	err = c.Suspend(ctx, v.ID)
	must(t, err)
	if hits, err := c.Search(ctx, "JSON"); err != nil || len(hits) != 0 {
		t.Fatal("suspended recall")
	}
	must(t, reg.Forget(ctx, root))
	for _, table := range []string{"repair_checks", "proposals", "cases", "lessons", "sessions"} {
		var n int
		must(t, reg.j.db.QueryRow("SELECT count(*) FROM "+table).Scan(&n))
		if n != 0 {
			t.Fatal("retained rows", table)
		}
	}
}

func TestRepairReplayExpiry(t *testing.T) {
	ctx := t.Context()
	root, location := fixtureRepo(t), dir(t)
	reg := registry(t, location)
	now := time.Now()
	reg.now = func() time.Time { return now }
	add := func(task, before string) Checkout {
		t.Helper()
		c := repairBase(t, reg, root, before)
		p := markerPlan()
		p.Task = task
		r, err := c.PrepareRepair(ctx, p)
		must(t, err)
		outcome, err := r.Verify(ctx, editFixture(t, r, p.Condition.Expected))
		must(t, err)
		if outcome != evidence.Recovered {
			t.Fatal(outcome)
		}
		c, err = reg.Enroll(ctx, root, Options{Capture: true})
		must(t, err)
		return c
	}
	assertCollecting := func(c Checkout, n int) {
		t.Helper()
		rows, err := c.Drafts(ctx, 0, true)
		must(t, err)
		if len(rows) != 1 {
			t.Fatal("expected one group")
		}
		detail, err := c.ReviewDetail(ctx, rows[0].ID)
		must(t, err)
		if len(detail.Draft.Cases) != n || len(rows[0].Support) != 1 || rows[0].State != "collecting" || detail.Draft.Review != "" {
			t.Fatal("replay gained support", rows)
		}
	}
	add("alpha", "first")
	now = now.Add(time.Hour)
	add("alpha", "second")
	assertCollecting(add("beta", "first"), 3)
	must(t, reg.Close())
	reg = registry(t, location)
	now = now.Add(maxAge - time.Hour)
	reg.now = func() time.Time { return now }
	c, err := reg.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	assertCollecting(c, 2)
	rows, err := add("gamma", "third").Drafts(ctx, 0, true)
	must(t, err)
	if len(rows) != 1 || len(rows[0].Support) != 2 || rows[0].State != "pending" {
		t.Fatal("new evidence did not qualify", rows)
	}
}
