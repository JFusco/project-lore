package journal

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

func TestCompetingDecisionsAndExpiry(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	now := time.Now()
	r.now = func() time.Time { return now }
	c, err := r.Approve(ctx, root)
	must(t, err)
	s, err := c.OpenStream(ctx, event.CodexCLI(), "sample")
	must(t, err)
	_, _, err = s.RecordStream(ctx, event.Event{Version: 1, Seq: 1, Turn: 1, Kind: "turn.started"}, Reference{}, 0, content.Value{})
	must(t, err)
	d, err := c.Submit(ctx, s.ID(), "correction", "Normalize times.", "Offsets vary.")
	must(t, err)
	other, err := registry(t, path).Resolve(ctx, root)
	must(t, err)
	type result struct {
		lesson Lesson
		err    error
	}
	results := make(chan result, 2)
	for checkout, text := range map[*Checkout]string{&c: "Use UTC.", &other: "Use local time."} {
		go func() {
			l, err := checkout.Decide(ctx, d.ID, Decision{Action: "approve", Review: d.Review, Text: text})
			results <- result{l, err}
		}()
	}
	win, lose := <-results, <-results
	if win.err != nil {
		win, lose = lose, win
	}
	must(t, win.err)
	if !errors.Is(lose.err, ErrReview) {
		t.Fatal(lose)
	}
	got, err := c.Search(ctx, "times")
	must(t, err)
	if len(got) != 1 || got[0] != win.lesson {
		t.Fatal(got)
	}
	// Fail after supersession, before the replacement can be fully linked.
	details, err := c.Drafts(ctx, d.ID, false)
	must(t, err)
	_, err = r.j.db.ExecContext(ctx, `CREATE TEMP TRIGGER fail_link BEFORE INSERT ON main.lesson_sources
	BEGIN SELECT RAISE(ABORT,'interrupted'); END`)
	must(t, err)
	if _, err = c.Decide(ctx, d.ID, Decision{Action: "replace", Review: details[0].Review, Text: "Use another offset."}); err == nil {
		t.Fatal("expected replacement to fail")
	}
	current, err := other.Lesson(ctx, win.lesson.ID)
	must(t, err)
	if current != win.lesson {
		t.Fatal("failed replacement lost original", current)
	}
	now = now.Add(30 * 24 * time.Hour)
	state, err := c.Status(ctx, win.lesson.ID)
	must(t, err)
	if state.State != "expired" || len(state.Receipts) != 0 {
		t.Fatal(state)
	}
	got, err = c.Search(ctx, "times")
	must(t, err)
	if len(got) != 0 {
		t.Fatal(got)
	}
	if _, err = c.Lesson(ctx, win.lesson.ID); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	must(t, r.Forget(ctx, root))
	c, err = r.Approve(ctx, root)
	must(t, err)
	if _, err = c.Status(ctx, win.lesson.ID); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
}

func TestRetainedWriteBindingsDetermineReviewEligibility(t *testing.T) {
	for _, test := range []struct {
		name, other                  string
		missing, exactOnly, disputed bool
		outcome, state               string
	}{
		{name: "normalized alias", other: "./state.txt", outcome: "inconclusive", state: "collecting"},
		{name: "missing other binding", other: "./state.txt", missing: true, outcome: "inconclusive", state: "collecting"},
		{name: "distinct targets", other: "other.txt", outcome: "verified_recovery", state: "pending"},
		{name: "exact-only multi-write", other: "other.txt", exactOnly: true, outcome: "inconclusive", state: "collecting"},
		{name: "exact-only single write", exactOnly: true, outcome: "verified_recovery", state: "pending"},
		{name: "disputed alias", other: "./state.txt", disputed: true, outcome: "disputed", state: "blocked"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			path, root := dir(t), fixtureRepo(t)
			r := registry(t, path)
			c, err := r.Approve(ctx, root)
			must(t, err)
			src := event.ClaudeCode()
			var group int64
			addRecovery := func(task, other string, destination byte) (int64, int64) {
				t.Helper()
				s, err := c.OpenStream(ctx, src, task)
				must(t, err)
				var seq int64
				record := func(e event.Event, ref Reference) int64 {
					t.Helper()
					e.Version, e.Turn, e.Seq = 1, 1, seq+1
					entry, _, err := s.RecordStream(ctx, e, ref, seq, content.Value{})
					must(t, err)
					seq++
					return entry.Event.Call
				}
				record(event.Event{Kind: "turn.started"}, Reference{})
				write := func(target string) int64 {
					t.Helper()
					call := record(event.Event{Kind: "call.started", Op: "write"}, Reference{Item: target, Target: target})
					record(event.Event{Kind: "call.returned", Owner: 1, Result: "ok"}, Reference{Item: target})
					return call
				}
				call := write("state.txt")
				if other != "" {
					write(other)
				}
				record(event.Event{Kind: "turn.completed"}, Reference{})
				var id int64
				must(t, c.access(ctx, func(tx *sql.Tx) error {
					group, err = c.propose(ctx, tx, src.Client, "recovery", "Update the marker.", "Check the committed state.", c.rule("marker"))
					if err != nil {
						return err
					}
					// Inject the outcome an older checker could have retained.
					id, err = addCase(ctx, tx, group, s.ID(), call, seq, "verified_recovery")
					if err != nil {
						return err
					}
					dest := [32]byte{destination}
					_, err = tx.ExecContext(ctx, "UPDATE cases SET destination=? WHERE id=?", dest[:], id)
					return err
				}))
				return id, s.ID()
			}
			first, legacy := addRecovery("first", "", 1)
			second, session := addRecovery("second", test.other, 2)
			_, err = r.j.db.ExecContext(ctx, "DELETE FROM write_targets WHERE session=?", legacy)
			must(t, err)
			if test.missing {
				_, err = r.j.db.ExecContext(ctx, `DELETE FROM write_targets WHERE session=? AND call<>(
					SELECT call FROM cases WHERE id=?)`, session, second)
				must(t, err)
			}
			if test.disputed {
				_, err = r.j.db.ExecContext(ctx, "UPDATE cases SET outcome='disputed' WHERE id=?", second)
				must(t, err)
			}
			if test.exactOnly {
				_, err = r.j.db.ExecContext(ctx, "ALTER TABLE write_targets DROP COLUMN folded")
				must(t, err)
			}
			must(t, r.Close())
			c, err = registry(t, path).Resolve(ctx, root)
			must(t, err)
			drafts, err := c.Drafts(ctx, group, false)
			must(t, err)
			d := drafts[0]
			support := []int64{first}
			if test.state == "pending" {
				support = append(support, second)
			}
			if d.State != test.state || (d.Review != "") != (test.state == "pending") ||
				!slices.Equal(d.Support, support) || len(d.Cases) != 2 ||
				d.Cases[0].Outcome != "verified_recovery" || d.Cases[1].Outcome != test.outcome {
				t.Fatal(d)
			}
		})
	}
}
