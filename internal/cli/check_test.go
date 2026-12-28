package cli_test

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/journal"
)

const condition = `{"v":1,"path":"state.txt","expected":"ready","goal":"Check the release marker.","prerequisite":"profile.txt"}`
const writeMessages = claudeHeader + `{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"file","name":"Write","input":{"file_path":"state.txt"}}]}}
{"type":"user","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"file","is_error":false}]}}
`
const writeFinished = `{"type":"result","session_id":"sample","subtype":"success","is_error":false}` + "\n"

func gitStep(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	if err := cmd.Run(); err != nil {
		t.Fatal(args[0], err)
	}
}

func revision(t *testing.T, state, profile string) {
	t.Helper()
	for name, value := range map[string]string{"state.txt": state, "profile.txt": profile} {
		if err := os.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	gitStep(t, "add", "--", "state.txt", "profile.txt")
	gitStep(t, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "sample", "--allow-empty")
}

func checkReceipt(t *testing.T, input string, args ...string) journal.Receipt {
	t.Helper()
	out := invoke(t, 0, strings.NewReader(input), append(append([]string{"check"}, args...), "--stdin", "--json")...)
	var r journal.Receipt
	if err := json.Unmarshal([]byte(out), &r); err != nil || r.Case <= 0 || r.Group <= 0 {
		t.Fatal(out)
	}
	return r
}

func number(n int64) string { return strconv.FormatInt(n, 10) }

func TestCheckInputBeforeApproval(t *testing.T) {
	checkout(t)
	invalid := strings.Replace(condition, "state.txt", "../DEMO_SECRET", 1)
	for _, args := range [][]string{
		{"check", "start", "--session", "1", "--call", "1", "--stdin", "--json"},
		{"check", "finish", "--id", "1", "--stdin", "--json"},
	} {
		invoke(t, 2, strings.NewReader(invalid), args...)
		invoke(t, 1, strings.NewReader(condition), args...)
	}
}

func TestCheckMatchesWritesAcrossPathSpellings(t *testing.T) {
	checkout(t)
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	logical := filepath.Join(t.TempDir(), "checkout")
	if err := os.Symlink(root, logical); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PWD", logical)
	revision(t, "pending", "local")
	if err := os.Symlink(".", "current"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("state.txt", "alias.txt"); err != nil {
		t.Fatal(err)
	}
	invoke(t, 0, nil, "project", "approve")

	toolCall := func(tool, id, path string) string {
		target, _ := json.Marshal(path)
		return strings.NewReplacer(`"Write"`, strconv.Quote(tool), `"file"`, strconv.Quote(id), `"state.txt"`, string(target)).
			Replace(strings.TrimPrefix(writeMessages, claudeHeader))
	}
	physical := toolCall("Write", "file", filepath.Join(root, "state.txt"))
	relative := toolCall("Write", "second", "state.txt")
	read := toolCall("Read", "second", "state.txt")
	for _, test := range []struct {
		name, calls string
		codes       []int
	}{
		{"physical", physical, []int{0}},
		{"logical", toolCall("Write", "file", filepath.Join(logical, "state.txt")), []int{0}},
		{"read then write", read + physical, []int{1, 0}},
		{"mixed writes", relative + physical, []int{1, 1}},
		{"dotted alias", relative + toolCall("Write", "file", "./state.txt"), []int{1, 1}},
		{"dotted absolute", relative + toolCall("Write", "file", logical+"/./state.txt"), []int{1, 1}},
		{"case alias", relative + toolCall("Write", "file", "STATE.txt"), []int{1, 1}},
		{"wrong case", toolCall("Write", "file", "STATE.txt"), []int{1}},
		{"symlinked directory", relative + toolCall("Write", "file", "current/state.txt"), []int{1, 1}},
		{"symlinked file", relative + toolCall("Write", "file", "alias.txt"), []int{1, 1}},
		{"trailing slash", toolCall("Write", "file", "state.txt/"), []int{1}},
		{"trailing dot", toolCall("Write", "file", "state.txt/."), []int{1}},
		{"leading dot", toolCall("Write", "file", "./state.txt"), []int{0}},
		{"intermediate dot", toolCall("Write", "file", logical+"/./state.txt"), []int{0}},
		{"different targets", relative + toolCall("Write", "file", "other.txt"), []int{0, 1}},
		{"same spelling writes", relative + toolCall("Write", "file", "state.txt"), []int{1, 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := strings.ReplaceAll(claudeHeader+test.calls+writeFinished, `"sample"`, strconv.Quote(test.name))
			session, _ := importClaude(t, fixture, false)
			calls := claudeReport(t, session).Snapshot.Calls
			if len(calls) != len(test.codes) {
				t.Fatalf("got %d calls, want %d", len(calls), len(test.codes))
			}
			for i, call := range calls {
				id := number(call.ID)
				if test.codes[i] == 0 {
					if r := checkReceipt(t, condition, "start", "--session", session, "--call", id); r.Outcome != "baseline_failed" {
						t.Fatal(r)
					}
				} else {
					invoke(t, 1, strings.NewReader(condition), "check", "start", "--session", session, "--call", id, "--stdin")
				}
			}
		})
	}
}

func TestCanonicalSpellingsCannotHideASecondWrite(t *testing.T) {
	checkout(t)
	const cafe = "caf\u00e9.txt"
	const street = "stra\u00dfe.txt"
	const ramsHorn = "\u0264.txt"
	for _, path := range []string{cafe, street, ramsHorn} {
		if err := os.WriteFile(path, []byte("pending"), 0600); err != nil {
			t.Fatal(err)
		}
		gitStep(t, "-c", "core.precomposeunicode=true", "add", "--", path)
	}
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	write := func(id, path string) string {
		return strings.NewReplacer("\"file\"", strconv.Quote(id), "state.txt", path).Replace(strings.TrimPrefix(writeMessages, claudeHeader))
	}
	for _, tc := range []struct {
		name, exact, other string
		eligible           bool
	}{
		{"canonical exact", cafe, "", true},
		{"canonical alias", cafe, "cafe\u0301.txt", false},
		{"full fold exact", street, "", true},
		{"full fold alias", street, "strasse.txt", false},
		{"newer simple fold alias", ramsHorn, "\ua7cb.txt", false},
		{"distinct", street, "th\u00e9.txt", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := strings.Replace(condition, "state.txt", tc.exact, 1)
			messages := claudeHeader + write("primary", tc.exact)
			wantCalls := 1
			if tc.other != "" {
				messages += write("other", tc.other)
				wantCalls++
			}
			session, _ := importClaude(t, strings.ReplaceAll(messages+writeFinished, "sample", tc.name), false)
			calls := claudeReport(t, session).Snapshot.Calls
			if len(calls) != wantCalls {
				t.Fatalf("got %d calls, want %d", len(calls), wantCalls)
			}
			for i, call := range calls {
				id := number(call.ID)
				if tc.eligible && i == 0 {
					if r := checkReceipt(t, q, "start", "--session", session, "--call", id); r.Outcome != "baseline_failed" {
						t.Fatal(r)
					}
				} else {
					invoke(t, 1, strings.NewReader(q), "check", "start", "--session", session, "--call", id, "--stdin")
				}
			}
		})
	}
}

func TestRejectedWriteBindingSurvivesSymlinkRemovalAndReplay(t *testing.T) {
	checkout(t)
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	if err := os.Remove("state.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("profile.txt", "state.txt"); err != nil {
		t.Fatal(err)
	}
	const fixture = writeMessages + writeFinished
	session, _ := importClaude(t, fixture, false)
	if err := os.Remove("state.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("state.txt", []byte("pending"), 0600); err != nil {
		t.Fatal(err)
	}
	call := number(claudeReport(t, session).Snapshot.Calls[0].ID)
	start := []string{"check", "start", "--session", session, "--call", call, "--stdin"}
	invoke(t, 1, strings.NewReader(condition), start...)
	if replayed, _ := importClaude(t, fixture, false); replayed != session {
		t.Fatal("replay opened a different session")
	}
	invoke(t, 1, strings.NewReader(condition), start...)
}

func TestHardLinkedWritesCannotEstablishDistinctTargets(t *testing.T) {
	checkout(t)
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	if err := os.Link("state.txt", "alias.txt"); err != nil {
		t.Fatal(err)
	}
	session, _ := importClaude(t, writeMessages+writeFinished, false)
	call := number(claudeReport(t, session).Snapshot.Calls[0].ID)
	if r := checkReceipt(t, condition, "start", "--session", session, "--call", call); r.Outcome != "baseline_failed" {
		t.Fatal(r)
	}
	alias := strings.NewReplacer("\"file\"", "\"alias\"", "state.txt", "alias.txt").Replace(strings.TrimPrefix(writeMessages, claudeHeader))
	fixture := strings.ReplaceAll(writeMessages+alias+writeFinished, "sample", "hardlinks")
	session, _ = importClaude(t, fixture, false)
	calls := claudeReport(t, session).Snapshot.Calls
	if len(calls) != 2 {
		t.Fatal(calls)
	}
	start := []string{"check", "start", "--session", session, "--call", number(calls[0].ID), "--stdin"}
	invoke(t, 1, strings.NewReader(condition), start...)
	if err := os.Remove("alias.txt"); err != nil {
		t.Fatal(err)
	}
	invoke(t, 1, strings.NewReader(condition), start...)
}

func TestCommittedChecksAndRecoverySupport(t *testing.T) {
	checkout(t)
	verify := func(task string) journal.Receipt {
		revision(t, "pending", "local")
		invoke(t, 0, nil, "project", "approve")
		session, _ := importClaude(t, strings.ReplaceAll(writeMessages+writeFinished, "sample", task), false)
		start := []string{"start", "--session", session, "--call", "1"}
		a := checkReceipt(t, condition, start...)
		if a.Outcome != "baseline_failed" || checkReceipt(t, condition, start...) != a {
			t.Fatal(a)
		}
		finish := []string{"finish", "--id", number(a.Case)}
		revision(t, "ready", "local")
		invoke(t, 1, strings.NewReader(condition), "check", "finish", "--id", number(a.Case), "--stdin")
		invoke(t, 0, nil, "project", "approve")
		invoke(t, 1, strings.NewReader(strings.Replace(condition, "ready", "changed", 1)), "check", "finish", "--id", number(a.Case), "--stdin")
		// Overwrite the working tree. Only the committed bytes can pass.
		if err := os.WriteFile("state.txt", []byte("pending"), 0600); err != nil {
			t.Fatal(err)
		}
		b := checkReceipt(t, condition, finish...)
		if a.Case != b.Case || b.Outcome != "verified_recovery" || checkReceipt(t, condition, finish...) != b {
			t.Fatal(b)
		}
		return b
	}
	one := verify("first")
	copy := verify("first")
	if one.Independent != 1 || copy.Independent != 1 || copy.Group != one.Group || copy.State != "collecting" || len(drafts(t, "list")) != 0 {
		t.Fatal(one, copy)
	}
	two := verify("second")
	if two.State != "pending" || two.Independent != 2 || two.Group != one.Group || len(drafts(t, "list")) != 1 {
		t.Fatal(two)
	}
	inspect := drafts(t, "show", "--id", number(one.Group))
	if len(inspect) != 1 || len(inspect[0].Cases) != 3 || len(inspect[0].Support) != 2 || inspect[0].Support[0] != one.Case || inspect[0].Support[1] != two.Case {
		t.Fatal(inspect)
	}
	invoke(t, 0, nil, "project", "forget", "--confirm")
	invoke(t, 0, nil, "project", "approve")
	if len(drafts(t, "list", "--all")) != 0 {
		t.Fatal("a forgotten case returned")
	}
	invoke(t, 1, nil, "draft", "show", "--id", number(one.Group))
}

func TestLateOverlappingRecoveryPreservesPendingDraft(t *testing.T) {
	checkout(t)
	start := func(task string) journal.Receipt {
		t.Helper()
		session, _ := importClaude(t, strings.ReplaceAll(writeMessages+writeFinished, "sample", task), false)
		return checkReceipt(t, condition, "start", "--session", session, "--call", "1")
	}
	finish := func(r journal.Receipt) journal.Receipt {
		t.Helper()
		return checkReceipt(t, condition, "finish", "--id", number(r.Case))
	}
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	first := start("first")
	revision(t, "ready", "local")
	invoke(t, 0, nil, "project", "approve")
	if r := finish(first); r.Outcome != "verified_recovery" || r.Independent != 1 {
		t.Fatal(r)
	}
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	overlap, second := start("first"), start("second")
	revision(t, "ready", "local")
	invoke(t, 0, nil, "project", "approve")
	for _, baseline := range []journal.Receipt{second, overlap} {
		if r := finish(baseline); r.Outcome != "verified_recovery" || r.State != "pending" || r.Independent != 2 {
			t.Fatal(r)
		}
	}
	if ds := drafts(t, "list"); len(ds) != 1 || ds[0].ID != first.Group ||
		!slices.Equal(ds[0].Support, []int64{first.Case, second.Case}) {
		t.Fatal(ds)
	}
}

func TestChecksExcludeMissingEvidenceAndChangedPrerequisites(t *testing.T) {
	checkout(t)
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	session, _ := importClaude(t, writeMessages, false)
	start := func(code int, session, body string) {
		t.Helper()
		invoke(t, code, strings.NewReader(body), "check", "start", "--session", session, "--call", "1", "--stdin")
	}
	start(1, session, condition)
	denial := `{"type":"result","session_id":"sample","subtype":"success","is_error":false,"permission_denials":[{"tool_use_id":"file","tool_name":"Write"}]}` + "\n"
	denied, _ := importClaude(t, strings.ReplaceAll(strings.Replace(writeMessages, "false", "true", 1)+denial, "sample", "denied"), false)
	start(1, denied, condition)
	session, _ = importClaude(t, writeMessages+writeFinished, false)
	start(1, session, strings.Replace(condition, "state.txt", "other.txt", 1))
	start(2, session, strings.Replace(condition, "state.txt", "../DEMO_SECRET", 1))
	start(1, session, strings.Replace(condition, "ready", "pending", 1))
	start(0, session, condition)
	// After a lost response a reopened checkout can recover the case alias.
	queued := drafts(t, "list", "--all")
	if len(queued) != 1 {
		t.Fatal(queued)
	}
	d := drafts(t, "show", "--id", number(queued[0].ID))[0]
	if len(d.Cases) != 1 {
		t.Fatal(d)
	}
	revision(t, "ready", "different")
	invoke(t, 0, nil, "project", "approve")
	r := checkReceipt(t, condition, "finish", "--id", number(d.Cases[0].ID))
	if r.Outcome != "inconclusive" || r.Independent != 0 {
		t.Fatal(r)
	}
}

func TestCommittedChecksDoNotCreditFailedOrUnchangedEdits(t *testing.T) {
	checkout(t)
	for i, test := range []struct{ after, want string }{
		{"pending", "unchanged"},
		{"waiting", "failure_persisted"},
		{"stalled", "failure_persisted"},
	} {
		revision(t, "pending", "local")
		invoke(t, 0, nil, "project", "approve")
		session, _ := importClaude(t, strings.ReplaceAll(writeMessages+writeFinished, "sample", "task"+strconv.Itoa(i)), false)
		a := checkReceipt(t, condition, "start", "--session", session, "--call", "1")
		revision(t, test.after, "local")
		invoke(t, 0, nil, "project", "approve")
		r := checkReceipt(t, condition, "finish", "--id", number(a.Case))
		if r.Outcome != test.want || r.Independent != 0 || r.State != "collecting" {
			t.Fatal(r)
		}
	}
	queued := drafts(t, "list", "--all")
	if len(queued) != 1 || len(queued[0].Failures) != 2 || len(drafts(t, "list")) != 0 {
		t.Fatal(queued)
	}
}

func TestCommittedChecksWithdrawDisputedSupport(t *testing.T) {
	checkout(t)
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	session, _ := importClaude(t, writeMessages+writeFinished, false)
	a := checkReceipt(t, condition, "start", "--session", session, "--call", "1")
	revision(t, "ready", "local")
	invoke(t, 0, nil, "project", "approve")
	b := checkReceipt(t, condition, "finish", "--id", number(a.Case))
	if b.Independent != 1 {
		t.Fatal(b)
	}
	// Returning to the original revision allows a conflicting replay to
	// challenge the old claim. Reapproving the child cannot revive it.
	gitStep(t, "checkout", "-q", "--detach", "HEAD^")
	invoke(t, 0, nil, "project", "approve")
	changed := strings.Replace(writeMessages+writeFinished, "state.txt", "different.txt", 1)
	var diag strings.Builder
	if code := cli.Run(t.Context(), []string{"watch", "--client", "claude-code", "--stdin"}, strings.NewReader(changed), io.Discard, &diag); code != 1 || !strings.Contains(diag.String(), "Conflicting") {
		t.Fatal("changed target did not dispute the original receipt", code, diag.String())
	}
	gitStep(t, "checkout", "-q", "--detach", "@{-1}")
	invoke(t, 0, nil, "project", "approve")
	r := checkReceipt(t, condition, "finish", "--id", number(a.Case))
	if r.State != "blocked" || r.Independent != 0 || r.Outcome != "disputed" {
		t.Fatal(r)
	}
}

func TestCommittedChecksRejectSymlinksAndSkippedRevisions(t *testing.T) {
	checkout(t)
	revision(t, "pending", "local")
	invoke(t, 0, nil, "project", "approve")
	session, _ := importClaude(t, writeMessages+writeFinished, false)
	a := checkReceipt(t, condition, "start", "--session", session, "--call", "1")
	if err := os.Remove("state.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("ready", "state.txt"); err != nil {
		t.Fatal(err)
	}
	gitStep(t, "add", "state.txt")
	gitStep(t, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "link")
	reject := func() {
		invoke(t, 0, nil, "project", "approve")
		invoke(t, 1, strings.NewReader(condition), "check", "finish", "--id", number(a.Case), "--stdin")
		d := drafts(t, "show", "--id", number(a.Group))[0]
		if d.Cases[0].Outcome != "baseline_failed" || len(d.Support) != 0 {
			t.Fatal(d)
		}
	}
	reject()
	if err := os.Remove("state.txt"); err != nil {
		t.Fatal(err)
	}
	revision(t, "ready", "local")
	reject()
}
