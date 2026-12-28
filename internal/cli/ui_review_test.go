package cli_test

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/webui"
)

const reviewPath = "/api/review"

func TestUIReviewRequiresFreshEvidenceAndUsesCLIVersions(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	add := func(key string) journal.Draft {
		t.Helper()
		session, _ := watch(t, strings.Replace(codexTask, `"thread"`, `"`+key+`"`, 1))
		body := `{"v":1,"summary":"Represent price in cents.","reason":"Avoid rounding."}`
		invoke(t, 0, strings.NewReader(body), "draft", "decision", "--session", session, "--stdin")
		return drafts(t, "list", "--all")[0]
	}
	original := add("first")
	id := number(original.ID)
	request := startUIClient(t)
	detail := func() journal.ReviewDetail {
		t.Helper()
		var got journal.ReviewDetail
		if err := json.Unmarshal(request(reviewPath, id, "", 200), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	var queue []journal.Draft
	if err := json.Unmarshal(request(reviewPath, "", "", 200), &queue); err != nil || len(queue) != 1 || queue[0].ID != original.ID || queue[0].Review != "" || len(queue[0].Cases) > 0 {
		t.Fatal("expected one compact draft")
	}
	const advice = "Round only at display time."
	body := func(token string) string {
		return `{"v":1,"action":"approve","review":"` + token + `","text":"` + advice + `"}`
	}
	first := detail()
	if first.Review != drafts(t, "show", "--id", id)[0].Review || first.Review == "" || len(first.Cases) != 1 || first.Latest != nil {
		t.Fatal("inspection diverged from CLI")
	}
	add("second")
	request(reviewPath, id, body(first.Review), 409)
	if detail().Latest != nil || len(lessons(t, pricing, "lesson", "search")) != 0 {
		t.Fatal("stale decision became advice")
	}
	fresh := detail()
	approve := body(fresh.Review)
	request(reviewPath, id, strings.Replace(approve, `"v":1`, `"v":1,"v":1`, 1), 400)
	request(reviewPath, id, strings.Replace(approve, `"v":1`, `"v":1,"checkout":1`, 1), 400)
	request(reviewPath, id, strings.Replace(approve, "Round", strings.Repeat("x", 4096), 1), 400)
	request(reviewPath, id, strings.Replace(approve, "Round", "DEMO_SECRET", 1), 400)
	if detail().Latest != nil {
		t.Fatal("malformed review committed")
	}
	var saved journal.Lesson
	if err := json.Unmarshal(request(reviewPath, id, approve, 200), &saved); err != nil {
		t.Fatal(err)
	}
	request(reviewPath, id, approve, 200)
	if latest := drafts(t, "show", "--id", id)[0].Latest; latest == nil || latest.Advice != advice || latest.Revision != 1 || *latest != saved {
		t.Fatal("CLI did not show the single saved version and its advice")
	}
	add("third")
	inspected := detail()
	if inspected.Latest == nil || *inspected.Latest != saved || len(inspected.Cases) != 3 || len(inspected.Reviewed) != 2 || inspected.Reviewed[0] != first.Cases[0].ID || inspected.Reviewed[1] != fresh.Cases[1].ID {
		t.Fatal("decision lost its original evidence")
	}
	if got := lessons(t, pricing, "lesson", "search"); len(got) != 1 || got[0] != saved || len(usageOf(t, number(saved.ID)).Receipts) != 0 {
		t.Fatal("expected exactly one unused version")
	}
	next := lessons(t, reviewBody(inspected.Draft, "Keep integer cents until checkout."), "draft", "replace", "--id", id)[0]
	replace := strings.Replace(body(inspected.Review), "approve", "replace", 1)
	request(reviewPath, id, replace, 409)
	if got := detail(); got.Latest == nil || *got.Latest != next || len(got.Reviewed) != 3 {
		t.Fatal("concurrent review overwrote CLI replacement")
	}
	invoke(t, 0, nil, "project", "forget", "--confirm")
	request(reviewPath, "", "", 503)
	request(reviewPath, id, "", 503)
	request(reviewPath, id, replace, 503)
}

func TestUIReviewLinksOnlyTheCheckedWrite(t *testing.T) {
	checkout(t)
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	session, _ := importClaude(t, writeMessages+writeFinished, false)
	check := checkReceipt(t, condition, "start", "--session", session, "--call", "1")
	importClaude(t, strings.ReplaceAll(writeMessages+writeFinished, "sample", "other"), false)
	request := startUIClient(t)
	group := number(check.Group)
	var baseline journal.ReviewDetail
	if err := json.Unmarshal(request(reviewPath, group, "", 200), &baseline); err != nil || baseline.State != "collecting" || baseline.Review != "" || len(baseline.Cases) != 1 || baseline.Cases[0].Outcome != "baseline_failed" {
		t.Fatal("baseline alone must not enable a decision")
	}

	changed := strings.Replace(writeMessages+writeFinished, "state.txt", "different.txt", 1)
	// A stream may already have emitted a session header before a conflict.
	var diag strings.Builder
	if code := cli.Run(t.Context(), []string{"watch", "--client", "claude-code", "--stdin"}, strings.NewReader(changed), io.Discard, &diag); code != 1 || !strings.Contains(diag.String(), "Conflicting") {
		t.Fatal("expected a conflicting replay", code, diag.String())
	}
	var page webui.Page
	if err := json.Unmarshal(request("/api/recent", "", "", 200), &page); err != nil || len(page.Sessions) != 2 {
		t.Fatal("missing sessions")
	}
	want := journal.CheckLink{Call: 1, Group: check.Group, Case: check.Case}
	var linked bool
	for _, s := range page.Sessions {
		if number(s.ID) == session {
			linked = len(s.Links) == 1 && s.Links[0] == want
			if len(s.Snapshot.Calls) != 1 || !s.Snapshot.Calls[0].Disputed {
				t.Fatal("replay did not dispute the checked write")
			}
		} else if len(s.Links) != 0 {
			t.Fatal("check attached to a different session")
		}
	}
	if !linked {
		t.Fatal("disputed write lost its check link")
	}
	var disputed journal.ReviewDetail
	if err := json.Unmarshal(request(reviewPath, group, "", 200), &disputed); err != nil || disputed.ID != check.Group || disputed.State != "blocked" || disputed.Review != "" || len(disputed.Cases) != 1 {
		t.Fatal("expected a blocked draft with no review token")
	}
	if c := disputed.Cases[0]; c.ID != check.Case || number(c.Session) != session || c.Call != want.Call || c.Outcome != "disputed" {
		t.Fatal("expected the linked case for the disputed write")
	}
	demo := startUIClient(t, "--demo")
	demo(reviewPath, number(check.Group), "", 503)
	demo(reviewPath, number(check.Group), `{}`, 403)
}
