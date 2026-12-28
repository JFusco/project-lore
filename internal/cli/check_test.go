package cli_test

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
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
