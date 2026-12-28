package cli_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func drafts(t *testing.T, args ...string) []journal.Draft {
	t.Helper()
	out := invoke(t, 0, nil, append(append([]string{"draft"}, args...), "--json")...)
	var r struct {
		Version int
		Drafts  []journal.Draft
	}
	if json.Unmarshal([]byte(out), &r) != nil || r.Version != 1 || r.Drafts == nil {
		t.Fatal(out)
	}
	return r.Drafts
}

func TestDraftInputBeforeApproval(t *testing.T) {
	checkout(t)
	const statement = `{"v":1,"summary":"Keep prices in cents.","reason":"Avoid rounding."}`
	const objection = `{"v":1,"reason":"Recheck the constraint."}`
	for _, test := range []struct {
		verb, flag, valid, invalid string
	}{
		{"decision", "--session", statement, strings.Replace(statement, "Keep prices", "DEMO_SECRET", 1)},
		{"correction", "--session", statement, strings.Replace(statement, "Avoid rounding", "DEMO_SECRET", 1)},
		{"dispute", "--id", objection, strings.Replace(objection, "Recheck the constraint", "DEMO_SECRET", 1)},
	} {
		args := []string{"draft", test.verb, test.flag, "1", "--stdin", "--json"}
		invoke(t, 2, strings.NewReader(test.invalid), args...)
		invoke(t, 1, strings.NewReader(test.valid), args...)
	}
}

func TestOperatorDraftIsScopedAndCanBeDisputed(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	codex, _ := watch(t, `{"type":"thread.started","thread_id":"x"}
{"type":"turn.started"}
{"type":"turn.completed"}
`)
	claude, _ := importClaude(t, writeMessages+writeFinished, false)
	const text = `{"v":1,"summary":"Keep prices in cents.","reason":"Avoid rounding."}`
	for _, body := range []string{
		strings.Replace(text, "Keep prices", "DEMO_SECRET", 1),
		strings.Replace(text, "cents.", "cents.\\nnew line", 1),
		strings.Replace(text, "{", `{"v":1,`, 1),
		strings.Replace(text, "{", `{"scope":"other",`, 1),
		text + text,
	} {
		invoke(t, 2, strings.NewReader(body), "draft", "decision", "--session", codex, "--stdin")
	}
	if len(drafts(t, "list", "--all")) != 0 {
		t.Fatal("invalid request left a draft")
	}
	for _, kind := range []string{"decision", "correction", "correction"} {
		session := codex
		if kind == "correction" {
			session = claude
		}
		invoke(t, 0, strings.NewReader(text), "draft", kind, "--session", session, "--stdin")
	}
	ds := drafts(t, "list")
	if len(ds) != 2 || ds[0].Kind != "correction" || ds[1].Kind != "decision" || ds[0].Client == ds[1].Client {
		t.Fatal(ds)
	}
	id := number(ds[0].ID)
	d := drafts(t, "show", "--id", id)[0]
	if d.State != "pending" || len(d.Support) != 0 || len(d.Cases) != 1 || d.Cases[0].Outcome != "submitted" || d.Summary != "Keep prices in cents." {
		t.Fatal(d)
	}
	const objection = `{"v":1,"reason":"Recheck the constraint."}`
	for range 2 {
		invoke(t, 0, strings.NewReader(objection), "draft", "dispute", "--id", id, "--stdin")
	}
	invoke(t, 1, strings.NewReader(`{"v":1,"reason":"Replace it."}`), "draft", "dispute", "--id", id, "--stdin")
	d = drafts(t, "show", "--id", id)[0]
	if d.State != "blocked" || d.Objection != "Recheck the constraint." {
		t.Fatal(d)
	}
	linked := filepath.Join(t.TempDir(), "linked")
	gitStep(t, "worktree", "add", "--detach", linked, "HEAD")
	t.Chdir(linked)
	invoke(t, 0, nil, "project", "approve")
	if len(drafts(t, "list", "--all")) != 0 {
		t.Fatal("draft shared across checkouts")
	}
	invoke(t, 1, nil, "draft", "show", "--id", id)
	invoke(t, 1, strings.NewReader(text), "draft", "decision", "--session", codex, "--stdin")
}
