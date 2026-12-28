package journal

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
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
		name, other                                               string
		missing, legacy, lostObservation, disputed, afterApproval bool
		outcome, state                                            string
	}{
		{name: "normalized alias", other: "./state.txt", outcome: "inconclusive", state: "collecting"},
		{name: "missing other binding", other: "./state.txt", missing: true, outcome: "inconclusive", state: "collecting"},
		{name: "distinct targets", other: "other.txt", outcome: "verified_recovery", state: "pending"},
		{name: "legacy multi-write", other: "other.txt", legacy: true, outcome: "inconclusive", state: "collecting"},
		{name: "legacy single write", legacy: true, outcome: "verified_recovery", state: "pending"},
		{name: "incomplete legacy multi-write", other: "other.txt", legacy: true, lostObservation: true, outcome: "inconclusive", state: "collecting"},
		{name: "lost observation after approval", other: "other.txt", lostObservation: true, afterApproval: true, outcome: "inconclusive", state: "collecting"},
		{name: "disputed alias", other: "./state.txt", disputed: true, outcome: "disputed", state: "blocked"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			path, root := dir(t), fixtureRepo(t)
			commitReviewState(t, root, "pending")
			r := registry(t, path)
			c, err := r.Approve(ctx, root)
			must(t, err)
			src := event.ClaudeCode()
			q := Condition{Path: "state.txt", Expected: "ready", Goal: "Update the marker."}
			var group int64
			addRecovery := func(task, other string, destination byte) (int64, int64) {
				t.Helper()
				s, err := c.OpenStream(ctx, src, task)
				must(t, err)
				var seq int64
				recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.started"}, Reference{})
				call := recordReviewWrite(t, s, &seq, q.Path)
				if other != "" {
					recordReviewWrite(t, s, &seq, other)
				}
				recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.completed"}, Reference{})
				var id int64
				must(t, c.access(ctx, func(tx *sql.Tx) error {
					group, err = c.propose(ctx, tx, src.Client, "recovery", q.Goal, "Check the committed state.", q.request(c))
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
			var approval Decision
			var approved, unaffected Lesson
			if test.afterApproval {
				details, err := c.Drafts(ctx, group, false)
				must(t, err)
				approval = Decision{Action: "approve", Review: details[0].Review, Text: "Write the ready marker."}
				approved, err = c.Decide(ctx, group, approval)
				must(t, err)
				draft, err := c.Submit(ctx, legacy, "correction", "Keep marker notes.", "Track the intended state.")
				must(t, err)
				unaffected, err = c.Decide(ctx, draft.ID, Decision{Action: "approve", Review: draft.Review, Text: "Record the expected value."})
				must(t, err)
			}
			if test.missing {
				_, err = r.j.db.ExecContext(ctx, `DELETE FROM write_targets WHERE session=? AND call<>(
					SELECT call FROM cases WHERE id=?)`, session, second)
				must(t, err)
			}
			if test.disputed {
				_, err = r.j.db.ExecContext(ctx, "UPDATE cases SET outcome='disputed' WHERE id=?", second)
				must(t, err)
			}
			if test.legacy {
				// Published main had neither the binding table nor its cleanup trigger.
				_, err = r.j.db.ExecContext(ctx, "DROP TRIGGER retire_write_targets; DROP TABLE write_targets")
				must(t, err)
			}
			if test.lostObservation {
				_, err = r.j.db.ExecContext(ctx, `DELETE FROM observations WHERE session=?
					AND json_extract(CAST(body AS TEXT),'$.op')='write'
					AND json_extract(CAST(body AS TEXT),'$.call')<>(SELECT call FROM cases WHERE id=?)`, session, second)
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
			if test.afterApproval {
				if d.Latest == nil || d.Latest.ID != approved.ID || d.Latest.Advice != "" {
					t.Errorf("unexpected draft advice after evidence loss: %+v", d.Latest)
				}
				if _, err := c.Lesson(ctx, approved.ID); !errors.Is(err, ErrDenied) {
					t.Errorf("expected direct read to be denied, got %v", err)
				}
				got, err := c.Search(ctx, "marker")
				must(t, err)
				if !slices.Equal(got, []Lesson{unaffected}) {
					t.Errorf("unexpected search results: %+v", got)
				}
				got, err = c.Retrieve(ctx, "marker", legacy)
				must(t, err)
				if !slices.Equal(got, []Lesson{unaffected}) {
					t.Errorf("unexpected retrieval results: %+v", got)
				}
				status, err := c.Status(ctx, approved.ID)
				must(t, err)
				if len(status.Receipts) != 0 {
					t.Errorf("retrieval recorded an ineligible version: %+v", status.Receipts)
				}

				// New support can make the group reviewable again.
				third, _ := addRecovery("third", "", 3)
				details, err := c.Drafts(ctx, group, false)
				must(t, err)
				if !slices.Equal(details[0].Support, []int64{first, third}) || details[0].Review == "" || details[0].Latest == nil || details[0].Latest.Advice != "" {
					t.Fatal(details)
				}
				if _, err := c.Decide(ctx, group, approval); !errors.Is(err, ErrReview) {
					t.Errorf("expected old approval retry to be denied, got %v", err)
				}
				if _, err := c.Lesson(ctx, approved.ID); !errors.Is(err, ErrDenied) {
					t.Errorf("expected later evidence to require fresh review, got %v", err)
				}
			}
			if test.legacy {
				receipt, err := c.StartCheck(ctx, legacy, d.Cases[0].Call, q)
				must(t, err)
				if receipt.Case != first || receipt.Outcome != "verified_recovery" {
					t.Fatal(receipt)
				}
			}
		})
	}
}

func TestReplacementRollsBackWhenTrimmingItsSource(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	now := time.Now()
	r.now = func() time.Time { return now }
	c, err := r.Approve(ctx, root)
	must(t, err)
	start := func(task string) Session {
		t.Helper()
		s, err := c.OpenStream(ctx, event.CodexCLI(), task)
		must(t, err)
		var seq int64
		recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.started"}, Reference{})
		return s
	}
	older := start("older")
	now = now.Add(time.Second)
	newer := start("newer")
	const topic, reason = "Normalize times.", "Offsets vary."
	d, err := c.Submit(ctx, newer.ID(), "correction", topic, reason)
	must(t, err)
	original, err := c.Decide(ctx, d.ID, Decision{Action: "approve", Review: d.Review, Text: "Use UTC."})
	must(t, err)
	d, err = c.Submit(ctx, older.ID(), "correction", topic, reason)
	must(t, err)

	var observations, olderSize int64
	must(t, r.j.db.QueryRowContext(ctx, "SELECT sum(size),sum(CASE WHEN id=? THEN size ELSE 0 END) FROM sessions", older.ID()).Scan(&observations, &olderSize))
	const replacement = "Use UTC for timestamps throughout the service."
	if growth := int64(len(replacement) - len(original.Advice)); growth <= 0 || growth > olderSize {
		t.Fatal("replacement must exceed the budget by at most the older session's size")
	}
	r.limit = observations + int64(len(topic)+len(reason)+len(original.Advice))
	if _, err := c.Decide(ctx, d.ID, Decision{Action: "replace", Review: d.Review, Text: replacement}); !errors.Is(err, ErrReview) {
		t.Fatalf("expected retention to refuse the replacement, got %v", err)
	}

	must(t, r.Close())
	c, err = registry(t, path).Resolve(ctx, root)
	must(t, err)
	current, err := c.Lesson(ctx, original.ID)
	must(t, err)
	details, err := c.Drafts(ctx, d.ID, false)
	must(t, err)
	if current != original || details[0].Latest == nil || *details[0].Latest != original ||
		len(details[0].Cases) != 2 || details[0].Review != d.Review {
		t.Fatal(current, details)
	}
}

func TestLinkRequiresEligibleRetainedWriteBinding(t *testing.T) {
	ctx := t.Context()
	root := fixtureRepo(t)
	r := registry(t, dir(t))
	now := time.Now()
	r.now = func() time.Time { return now }
	commit := func(value string) Checkout {
		t.Helper()
		commitReviewState(t, root, value)
		c, err := r.Approve(ctx, root)
		must(t, err)
		return c
	}
	q := Condition{Path: "state.txt", Expected: "ready", Goal: "Update the marker."}
	var c Checkout
	var group int64
	for _, task := range []string{"first", "second"} {
		c = commit("pending")
		s, err := c.OpenStream(ctx, event.ClaudeCode(), task)
		must(t, err)
		var seq int64
		recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.started"}, Reference{})
		call := recordReviewWrite(t, s, &seq, q.Path)
		recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.completed"}, Reference{})
		start, err := c.StartCheck(ctx, s.ID(), call, q)
		must(t, err)
		group = start.Group
		c = commit("ready")
		finished, err := c.FinishCheck(ctx, start.Case, q)
		must(t, err)
		if finished.Outcome != "verified_recovery" {
			t.Fatal(finished)
		}
	}
	d, err := c.Drafts(ctx, group, false)
	must(t, err)
	l, err := c.Decide(ctx, group, Decision{Action: "approve", Review: d[0].Review, Text: "Write the ready marker."})
	must(t, err)

	for _, test := range []struct {
		task, after, displayed, finished, use, outcome string
		unbound                                        bool
	}{
		{"unbound", "wrong", "inconclusive", "inconclusive", "unknown", "unknown", true},
		{"bound", "ready", "baseline_failed", "verified_recovery", "observed", "verified_recovery", false},
	} {
		t.Run(test.task, func(t *testing.T) {
			now = now.Add(time.Second)
			c := commit("pending")
			s, err := c.OpenStream(ctx, event.ClaudeCode(), test.task)
			must(t, err)
			var seq int64
			recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.started"}, Reference{})
			retrieved, err := c.Retrieve(ctx, "marker", s.ID())
			must(t, err)
			if len(retrieved) != 1 || retrieved[0] != l {
				t.Fatal(retrieved)
			}
			must(t, c.Expose(ctx, l.ID, s.ID()))
			call := recordReviewWrite(t, s, &seq, q.Path)
			recordReviewWrite(t, s, &seq, "other.txt")
			recordReviewEvent(t, s, &seq, event.Event{Kind: "turn.completed"}, Reference{})
			start, err := c.StartCheck(ctx, s.ID(), call, q)
			must(t, err)
			if start.Group != group || start.Outcome != "baseline_failed" {
				t.Fatal(start)
			}
			if test.unbound {
				// Simulate a baseline retained by main before write bindings existed.
				_, err := r.j.db.ExecContext(ctx, "DELETE FROM write_targets WHERE session=?", s.ID())
				must(t, err)
			}
			details, err := c.Drafts(ctx, group, false)
			must(t, err)
			last := details[0].Cases[len(details[0].Cases)-1]
			if last.ID != start.Case || last.Outcome != test.displayed {
				t.Fatal(last)
			}
			var linked int64
			err = c.Link(ctx, l.ID, start.Case)
			if test.unbound {
				if !errors.Is(err, ErrReview) {
					t.Fatalf("expected the unbound case to be refused, got %v", err)
				}
			} else {
				must(t, err)
				linked = start.Case
			}
			c = commit(test.after)
			finished, err := c.FinishCheck(ctx, start.Case, q)
			must(t, err)
			status, err := c.Status(ctx, l.ID)
			must(t, err)
			want := Usage{Session: s.ID(), Exposed: true, Case: linked, Use: test.use, Outcome: test.outcome}
			if finished.Outcome != test.finished || status.State != "approved" || !slices.Contains(status.Receipts, want) {
				t.Fatal(finished, status)
			}
		})
	}
}

func commitReviewState(t *testing.T, root, value string) {
	t.Helper()
	must(t, os.WriteFile(filepath.Join(root, "state.txt"), []byte(value), 0600))
	fixtureGit(t, root, "add", "--", "state.txt")
	fixtureCommit(t, root, value)
}

func recordReviewEvent(t *testing.T, s Session, seq *int64, e event.Event, ref Reference) int64 {
	t.Helper()
	e.Version, e.Turn, e.Seq = 1, 1, *seq+1
	entry, _, err := s.RecordStream(t.Context(), e, ref, *seq, content.Value{})
	must(t, err)
	*seq = e.Seq
	return entry.Event.Call
}

func recordReviewWrite(t *testing.T, s Session, seq *int64, target string) int64 {
	t.Helper()
	call := recordReviewEvent(t, s, seq, event.Event{Kind: "call.started", Op: "write"}, Reference{Item: target, Target: target})
	recordReviewEvent(t, s, seq, event.Event{Kind: "call.returned", Owner: 1, Result: "ok"}, Reference{Item: target})
	return call
}
