package journal

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/evidence"
)

func TestPinnedLayout(t *testing.T) {
	ctx := t.Context()
	c, rule, l := deliveryFixture(t, dir(t))
	send := func(id string, v LayoutVersion) (string, Delivery) {
		t.Helper()
		r, err := c.StartReceiver(ctx, "codex-cli", id)
		must(t, err)
		text, d, err := r.FirstLayout(ctx, "turn", rule, v, 1000)
		must(t, err)
		return text, d
	}
	old := LayoutVersion{l.ID, l.Revision}
	if text, _ := send("free-form", old); text != "" {
		t.Fatal("free text escaped")
	}
	for i, advice := range []string{LayoutAdvice, PreserveEnding} {
		d, err := c.ReviewDetail(ctx, l.Group)
		must(t, err)
		l, err = c.Decide(ctx, d.ID, Decision{"replace", d.Review, advice})
		must(t, err)
		id := string(rune('a' + i))
		if body, _ := send(id+"-old", old); body != "" {
			t.Fatal("substituted replacement")
		}
		current := LayoutVersion{l.ID, l.Revision}
		text, receipt := send(id, current)
		var payload envelope
		must(t, json.Unmarshal([]byte(text), &payload))
		if len(payload.Advice) != 1 || payload.Advice[0] != (promptAdvice{l.ID, l.Revision, advice}) {
			t.Fatal("wrong version")
		}
		old = current
		if i == 1 {
			must(t, c.Suspend(ctx, l.ID))
			if err := receipt.Confirm(ctx, FirstRequest{Client: "codex-cli", Native: id, Turn: "turn", Context: text, Number: 1, Copies: 1, BeforeAction: true}); err == nil {
				t.Fatal("confirmed suspended advice")
			}
			if body, _ := send("suspended", current); body != "" {
				t.Fatal("sent suspended advice")
			}
		}
	}
	t.Run("claude-rechecks", testPinnedClaudeLayout)
}

func testPinnedClaudeLayout(t *testing.T) {
	ctx := t.Context()
	c, rule, old := deliveryFixture(t, dir(t))
	detail, err := c.ReviewDetail(ctx, old.Group)
	must(t, err)
	lesson, err := c.Decide(ctx, detail.ID, Decision{"replace", detail.Review, LayoutAdvice})
	must(t, err)

	const client, native, turn, task = "claude-code", "a", "turn", "new"
	r, err := c.StartReceiver(ctx, client, native)
	must(t, err)
	text, receipt, err := r.FirstLayout(ctx, turn, rule, LayoutVersion{lesson.ID, lesson.Revision}, 1000)
	must(t, err)
	proof := FirstRequest{Client: client, Native: native, Turn: turn, Context: text, Number: 1, Copies: 1, BeforeAction: true}

	// Change the working file while keeping the committed rule and approval intact.
	path := filepath.Join(c.root, rule.Condition.Prerequisite)
	original, err := os.ReadFile(path)
	must(t, err)
	drift := []byte("changed prerequisite")
	must(t, os.WriteFile(path, drift, 0600))
	if err := receipt.Confirm(ctx, proof); err == nil {
		t.Fatal("confirmed with an unstaged prerequisite change")
	}
	must(t, os.WriteFile(path, original, 0600))
	must(t, receipt.Confirm(ctx, proof))

	must(t, os.WriteFile(path, drift, 0600))
	if _, err := receipt.PrepareOutcome(ctx, task); err == nil {
		t.Fatal("reserved with an unstaged prerequisite change")
	}
	must(t, os.WriteFile(path, original, 0600))
	ticket, err := receipt.PrepareOutcome(ctx, task)
	must(t, err)

	_, err = ticket.BeginLaunch(ctx)
	must(t, err)
	const fixed = "[\n  3\n]\n"
	stream := strings.Replace(claudeEdit, "/work/state", "/work/"+rule.Condition.Path, 1)
	witness, err := ticket.WitnessEdit([]byte(stream), "/work", sha256.Sum256([]byte(fixed)))
	must(t, err)
	edit := editFixture(t, ticket, fixed)
	edit.Native = witness
	outcome, err := ticket.Verify(ctx, edit)
	must(t, err)
	if outcome != evidence.Recovered {
		t.Fatal("Claude edit did not recover the layout", outcome)
	}

	fresh, err := c.registry.Enroll(ctx, c.root, Options{Capture: true, Injection: true})
	must(t, err)
	detail, err = fresh.ReviewDetail(ctx, lesson.Group)
	must(t, err)
	if len(detail.Support) != 2 || len(detail.Cases) != 3 {
		t.Fatalf("got %d support entries and %d cases, want 2 and 3", len(detail.Support), len(detail.Cases))
	}
	item := detail.Cases[2]
	want := Application{Lesson: lesson.ID, Version: lesson.Revision, Receiver: receipt.SessionID(), Action: "matched", State: "approved"}
	if item.ID != ticket.Case() || item.Client != client || item.Application == nil || *item.Application != want {
		t.Fatal("missing matched application for the pinned Claude receiver", item)
	}
}

func TestPriorInvisibleReview(t *testing.T) {
	ctx := t.Context()
	c, _, l := deliveryFixture(t, dir(t))
	_, err := c.registry.j.db.ExecContext(ctx, "UPDATE lessons SET value=? WHERE id=?", "Keep\u034flayout consistent.", l.ID)
	must(t, err)
	if _, err := c.Lesson(ctx, l.ID); !errors.Is(err, ErrDenied) {
		t.Fatal("invisible advice retrieved", err)
	}
	items, err := c.Search(ctx, "consistent")
	must(t, err)
	if len(items) != 0 {
		t.Fatal("invisible advice indexed")
	}
	d, err := c.ReviewDetail(ctx, l.Group)
	must(t, err)
	if d.Latest == nil || d.Latest.Advice != "" || d.Latest.ID != l.ID {
		t.Fatal("expected unavailable detail")
	}
	must(t, c.Suspend(ctx, l.ID))
	must(t, c.ForgetLesson(ctx, l.ID))
}
