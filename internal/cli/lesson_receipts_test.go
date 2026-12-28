package cli_test

import (
	"strings"
	"testing"
)

func TestLaterTaskEvidence(t *testing.T) {
	checkout(t)
	commit := func(value string) {
		t.Helper()
		revision(t, value, "local")
		invoke(t, 0, nil, "project", "approve")
	}
	importTask := func(messages, task string) string {
		t.Helper()
		s, _ := importClaude(t, strings.ReplaceAll(messages, "sample", task), false)
		return s
	}
	start := func(messages, task string) (string, string) {
		t.Helper()
		s := importTask(messages, task)
		r := checkReceipt(t, condition, "start", "--session", s, "--call", "1")
		return number(r.Group), number(r.Case)
	}
	finish := func(id, value string) string {
		t.Helper()
		commit(value)
		return checkReceipt(t, condition, "finish", "--id", id).Outcome
	}
	var group string
	const complete = writeMessages + writeFinished
	for _, task := range []string{"first", "second"} {
		commit("pending")
		g, c := start(complete, task)
		group = g
		finish(c, "ready")
	}
	importTask(complete, "old")
	d := drafts(t, "show", "--id", group)[0]
	l := lessons(t, reviewBody(d, "Update the marker."), "draft", "approve", "--id", group)[0]
	id := number(l.ID)
	const query = `{"v":1,"query":"marker"}`
	write, response, _ := strings.Cut(strings.TrimPrefix(writeMessages, claudeHeader), "\n")
	importOnChild := func(task, baseSession string) {
		t.Helper()
		commit("pending")
		if importTask(complete, task) == baseSession {
			t.Fatal("child import reused the base session")
		}
		gitStep(t, "checkout", "-q", "--detach", "HEAD^")
		invoke(t, 0, nil, "project", "approve")
	}
	for i, example := range []struct {
		task, result, outcome                        string
		late, denied, earlyResponse, overlap, replay bool
	}{
		{task: "first", result: "ready", outcome: "unknown", denied: true},
		{task: "old", result: "ready", outcome: "unknown", denied: true},
		{task: "write-imported-on-child", result: "ready", outcome: "unknown", denied: true, replay: true},
		{task: "early-response", result: "ready", outcome: "unknown", denied: true, earlyResponse: true},
		{task: "already-measured", result: "ready", outcome: "unknown", denied: true, overlap: true},
		{task: "too-late", result: "ready", outcome: "unknown", late: true, denied: true},
		{task: "no-change", result: "pending", outcome: "unchanged"},
		{task: "later", result: "ready", outcome: "verified_recovery"},
		{task: "contrary", result: "wrong", outcome: "failure_persisted"},
	} {
		commit("pending")
		prefix, messages := claudeHeader, complete
		if example.earlyResponse {
			prefix += response
			messages = prefix + write + "\n" + writeFinished
		}
		s := importTask(prefix, example.task)
		if example.replay {
			importOnChild(example.task, s)
		}
		expose := []string{"lesson", "expose", "--id", id, "--session", s}
		invoke(t, 1, nil, expose...)
		for range 2 {
			if got := lessons(t, query, "lesson", "search", "--session", s); len(got) != 1 || got[0] != l {
				t.Fatal(got)
			}
		}
		before := usageOf(t, id)
		if len(before.Receipts) != i+1 || before.Receipts[i].Exposed || before.Receipts[i].Use != "unknown" {
			t.Fatal(before)
		}
		if !example.late {
			invoke(t, 0, nil, expose...)
		}
		_, c := start(messages, example.task)
		invoke(t, 0, nil, expose...)
		if example.overlap {
			_, other := start(complete, "overlapping-task")
			commit("ready")
			if r := checkReceipt(t, condition, "finish", "--id", other); r.Outcome != "verified_recovery" {
				t.Fatal(r)
			}
			gitStep(t, "checkout", "-q", "--detach", "HEAD^")
			invoke(t, 0, nil, "project", "approve")
		}
		link := []string{"lesson", "link", "--id", id, "--case", c}
		if example.denied {
			invoke(t, 1, nil, link...)
		} else {
			invoke(t, 0, nil, link...)
			if p := usageOf(t, id).Receipts[i]; !p.Exposed || p.Use != "unknown" || p.Outcome != "pending" {
				t.Fatal(p)
			}
			if example.outcome == "verified_recovery" {
				importOnChild(example.task, s)
				invoke(t, 0, nil, link...)
			}
		}
		if !example.overlap {
			if outcome := finish(c, example.result); example.replay && outcome != "verified_recovery" {
				t.Fatal(outcome)
			}
		} else {
			gitStep(t, "checkout", "-q", "--detach", "@{-1}")
			invoke(t, 0, nil, "project", "approve")
			if r := checkReceipt(t, condition, "finish", "--id", c); r.Outcome != "verified_recovery" {
				t.Fatal(r)
			}
		}
		invoke(t, 1, nil, link...)
		got := usageOf(t, id).Receipts[i]
		want := "unknown"
		if example.outcome == "verified_recovery" || example.outcome == "failure_persisted" {
			want = "observed"
		}
		if got.Outcome != example.outcome || got.Use != want || (example.denied && got.Case != 0) {
			t.Fatal(example.task, got)
		}
	}
	if usageOf(t, id).State != "contradicted" || len(lessons(t, query, "lesson", "search")) != 0 {
		t.Fatal("contradicted version remained active")
	}
	invoke(t, 0, nil, "lesson", "forget", "--id", id, "--confirm")
	invoke(t, 1, nil, "lesson", "status", "--id", id)
}
