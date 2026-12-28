package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func lessons(t *testing.T, body string, args ...string) []journal.Lesson {
	t.Helper()
	if body != "" {
		args = append(args, "--stdin")
	}
	out := invoke(t, 0, strings.NewReader(body), append(args, "--json")...)
	var result struct {
		Version int
		Lessons []journal.Lesson
	}
	if json.Unmarshal([]byte(out), &result) != nil || result.Version != 1 || result.Lessons == nil {
		t.Fatal(out)
	}
	return result.Lessons
}
func usageOf(t *testing.T, id string) journal.LessonStatus {
	t.Helper()
	out := invoke(t, 0, nil, "lesson", "status", "--id", id, "--json")
	var s journal.LessonStatus
	if json.Unmarshal([]byte(out), &s) != nil || number(s.ID) != id || s.Receipts == nil {
		t.Fatal(out)
	}
	return s
}
func reviewBody(d journal.Draft, text string) string {
	data, _ := json.Marshal(map[string]any{"v": 1, "review": d.Review, "advice": text})
	return string(data)
}
func propose(t *testing.T, session, title string) journal.Draft {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"v": 1, "summary": title, "reason": "Avoid rounding."})
	invoke(t, 0, strings.NewReader(string(body)), "draft", "decision", "--session", session, "--stdin")
	d := drafts(t, "list")[0]
	return drafts(t, "show", "--id", number(d.ID))[0]
}

const pricing = `{"v":1,"query":"price"}`
const codexTask = `{"type":"thread.started","thread_id":"thread"}
{"type":"turn.started"}
{"type":"turn.completed"}
`

func TestReviewRequiresCurrentEvidenceAndExactDecision(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	session, _ := watch(t, codexTask)
	d := propose(t, session, "Represent price in cents.")
	group := number(d.ID)
	if d.Review == "" || len(lessons(t, pricing, "lesson", "search")) != 0 {
		t.Fatal(d)
	}
	other, _ := watch(t, strings.Replace(codexTask, `"thread"`, `"another"`, 1))
	fresh := propose(t, other, d.Summary)
	if fresh.ID != d.ID || len(fresh.Cases) != 2 {
		t.Fatal(fresh)
	}
	invoke(t, 1, strings.NewReader(reviewBody(d, "Stale answer.")), "draft", "approve", "--id", group, "--stdin")
	invoke(t, 2, strings.NewReader(reviewBody(fresh, "DEMO_SECRET")), "draft", "approve", "--id", group, "--stdin")
	answer := reviewBody(fresh, "Round once at the end.")
	first := lessons(t, answer, "draft", "approve", "--id", group)[0]
	if retry := lessons(t, answer, "draft", "approve", "--id", group)[0]; retry != first || first.Revision != 1 || first.State != "approved" {
		t.Fatal(retry, first)
	}
	invoke(t, 1, strings.NewReader(reviewBody(fresh, "A different decision.")), "draft", "approve", "--id", group, "--stdin")
	id := number(first.ID)
	if got := lessons(t, pricing, "lesson", "search"); len(got) != 1 || got[0] != first || len(usageOf(t, id).Receipts) != 0 {
		t.Fatal(got)
	}
	replace := reviewBody(drafts(t, "show", "--id", group)[0], "Keep integer amounts until display.")
	second := lessons(t, replace, "draft", "replace", "--id", group)[0]
	if second.Revision != 2 || second.ID == first.ID || usageOf(t, id).State != "superseded" {
		t.Fatal(second)
	}
	invoke(t, 1, nil, "lesson", "show", "--id", id)
	invoke(t, 1, nil, "lesson", "forget", "--id", id, "--confirm")
	id = number(second.ID)
	if got := lessons(t, "", "lesson", "show", "--id", id); len(got) != 1 || got[0] != second {
		t.Fatal(got)
	}
	if got := lessons(t, `{"v":1,"query":"round"}`, "lesson", "search"); len(got) != 0 {
		t.Fatal(got)
	}
	invoke(t, 0, nil, "lesson", "suspend", "--id", id)
	if usageOf(t, id).State != "suspended" || len(lessons(t, pricing, "lesson", "search")) != 0 {
		t.Fatal("suspension did not withdraw advice")
	}
	invoke(t, 1, nil, "lesson", "show", "--id", id)
	invoke(t, 2, nil, "lesson", "forget", "--id", id)
	invoke(t, 0, nil, "lesson", "forget", "--id", id, "--confirm")
	invoke(t, 1, nil, "lesson", "status", "--id", number(first.ID))
	invoke(t, 1, nil, "draft", "show", "--id", group)
}

func TestRecallNeverCrossesCheckoutAndReturnsAtMostThree(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	s, _ := watch(t, codexTask)
	d := propose(t, s, "Price estimates.")
	rejection := `{"v":1,"review":"` + d.Review + `","reason":"Needs examples."}`
	l := lessons(t, rejection, "draft", "reject", "--id", number(d.ID))[0]
	if l.State != "rejected" || l.Advice != "" || len(lessons(t, pricing, "lesson", "search")) != 0 {
		t.Fatal(l)
	}
	invoke(t, 1, nil, "lesson", "show", "--id", number(l.ID))
	for _, name := range []string{"Current", "Historic", "Foreign", "Converted"} {
		d = propose(t, s, name+" price.")
		l = lessons(t, reviewBody(d, "Keep integer amounts."), "draft", "approve", "--id", number(d.ID))[0]
	}
	if got := lessons(t, pricing, "lesson", "search"); len(got) != 3 {
		t.Fatal(got)
	}
	if got := lessons(t, `{"v":1,"query":"price OR estimates"}`, "lesson", "search"); len(got) != 0 {
		t.Fatal("interpreted FTS operators")
	}
	for _, bad := range []string{
		`{"v":1,"query":"*"}`,
		`{"v":1,"query":"\u0301"}`,
		`{"v":1,"query":"price","checkout":"other"}`,
		`{"v":1,"query":"` + strings.Repeat("price ", 16) + `price"}`,
	} {
		invoke(t, 2, strings.NewReader(bad), "lesson", "search", "--stdin")
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(t.TempDir(), "linked")
	gitStep(t, "worktree", "add", "--detach", linked, "HEAD")
	other := t.TempDir()
	gitStep(t, "-C", other, "init", "-q")
	gitStep(t, "-C", other, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "empty", "--allow-empty")
	id := number(l.ID)
	for _, dir := range []string{linked, other} {
		t.Chdir(dir)
		invoke(t, 1, strings.NewReader(pricing), "lesson", "search", "--stdin")
		invoke(t, 0, nil, "project", "approve")
		if got := lessons(t, pricing, "lesson", "search"); len(got) != 0 {
			t.Fatal(got)
		}
		for _, action := range []string{"show", "status", "suspend"} {
			invoke(t, 1, nil, "lesson", action, "--id", id)
		}
		invoke(t, 1, strings.NewReader(reviewBody(d, "Wrong checkout.")), "draft", "approve", "--id", number(d.ID), "--stdin")
		invoke(t, 1, nil, "lesson", "forget", "--id", id, "--confirm")
	}
	t.Chdir(root)
	invoke(t, 0, strings.NewReader(`{"v":1,"reason":"The rule changed."}`), "draft", "dispute", "--id", number(d.ID), "--stdin")
	if usageOf(t, id).State != "contradicted" {
		t.Fatal("objection left active advice")
	}
	invoke(t, 1, nil, "lesson", "show", "--id", id)
	invoke(t, 0, nil, "project", "forget", "--confirm")
	invoke(t, 0, nil, "project", "approve")
	if got := lessons(t, pricing, "lesson", "search"); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestRecallMatchesDecomposedAccents(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	session, _ := watch(t, codexTask)
	cases := []struct{ topic, query string }{
		{"re\u0301sumé", "résumé"},
		{"ẹ\u0301kọ\u0301", "ẹ́kọ́"},
		{"ε\u0301να", "ένα"},
		{"\u1100\u1161", "가"},
		{"हिन्दी", "हिन्दी"},
		{"दान", "दान"},
		{"दिन", "दिन"},
	}
	approved := make([]journal.Lesson, len(cases))
	for i, tc := range cases {
		d := propose(t, session, tc.topic)
		approved[i] = lessons(t, reviewBody(d, "Keep the notes."), "draft", "approve", "--id", number(d.ID))[0]
	}
	for i, tc := range cases {
		for _, query := range []string{tc.topic, tc.query} {
			body, _ := json.Marshal(map[string]any{"v": 1, "query": query})
			if got := lessons(t, string(body), "lesson", "search"); len(got) != 1 || got[0] != approved[i] || got[0].Topic != tc.topic {
				t.Fatal(query, got)
			}
		}
	}
}
