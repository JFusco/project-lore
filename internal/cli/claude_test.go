package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/trace"
)

const claudeHeader = `{"type":"system","subtype":"init","session_id":"sample"}` + "\n"

func importClaude(t *testing.T, data string, details bool) (string, int) {
	t.Helper()
	args := []string{"watch", "--stdin", "--client", "claude-code", "--json"}
	if details {
		args = append(args, "--details")
	}
	text := invoke(t, 0, strings.NewReader(data), args...)
	if strings.Contains(text, "example.go") || strings.Contains(text, "configuration") || strings.Contains(text, "mcp__example") {
		t.Fatal("source data in receipts")
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	var start struct {
		Session int64
		Client  string
	}
	if json.Unmarshal([]byte(lines[0]), &start) != nil || start.Client != "claude-code" || start.Session <= 0 {
		t.Fatal("missing Claude header")
	}
	return strconv.FormatInt(start.Session, 10), len(lines) - 2
}

func claudeReport(t *testing.T, id string) saved {
	t.Helper()
	var s saved
	if err := json.Unmarshal([]byte(invoke(t, 0, nil, "session", id, "--client", "claude-code", "--json")), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func checkCoverage(t *testing.T, s trace.Snapshot, op, state string, want int) {
	t.Helper()
	for _, v := range s.Coverage {
		if v.Operation != op {
			continue
		}
		if v.State != state || (want < 0 && v.Calls != nil) || (want >= 0 && (v.Calls == nil || *v.Calls != want)) {
			t.Fatalf("unexpected %s coverage %v", op, v)
		}
		return
	}
	t.Fatalf("no coverage for %s", op)
}

func TestClaudeNoticesAndUnknownCoverage(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	const notices = `{"type":"rate_limit_event","session_id":"sample","rate_limit_info":{"status":"allowed_warning"}}
{"type":"system","subtype":"status","session_id":"sample","status":"compacting"}
{"type":"system","subtype":"status","session_id":"sample","status":null}
`
	const end = `{"type":"result","subtype":"success","is_error":false,"session_id":"sample"}` + "\n"
	id, _ := importClaude(t, claudeHeader+notices+end, false)
	s := claudeReport(t, id).Snapshot
	checkCoverage(t, s, "read", "measured", 0)
	if s.Gaps != 0 || len(s.Calls) != 0 {
		t.Fatal(s)
	}

	const unknown = `{"type":"system","subtype":"status","session_id":"sample","status":"future"}
{"type":"rate_limit_event","session_id":"sample"}
{"type":"future","session_id":"sample"}
`
	id, _ = importClaude(t, strings.ReplaceAll(claudeHeader+unknown+end, "sample", "other"), false)
	s = claudeReport(t, id).Snapshot
	checkCoverage(t, s, "read", "unknown", -1)
	if s.Gaps != 3 {
		t.Fatal(s)
	}
}

func TestClaudeParallelCallsAndScopedDetails(t *testing.T) {
	data, err := os.ReadFile("testdata/claude.events")
	if err != nil {
		t.Fatal(err)
	}
	checkout(t)
	invoke(t, 1, bytes.NewReader(data), "watch", "--stdin", "--client", "claude-code")
	invoke(t, 2, bytes.NewReader(data), "watch", "--stdin", "--client", "other")
	invoke(t, 0, nil, "project", "approve")
	codex, _ := watch(t, `{"type":"thread.started","thread_id":"sample"}
{"type":"turn.started"}
{"type":"turn.completed"}
`)
	id, _ := importClaude(t, string(data), true)
	if id == codex {
		t.Fatal("cross-client alias")
	}
	invoke(t, 1, nil, "session", id, "--json")
	invoke(t, 1, nil, "session", codex, "--client", "claude-code")
	s := claudeReport(t, id).Snapshot
	if len(s.Calls) != 6 || s.Gaps+s.Conflicts+s.UnresolvedCalls != 0 {
		t.Fatal(s)
	}
	for i, want := range []string{"ok", "error", "ok", "error", "ok", "denied"} {
		c := s.Calls[i]
		if c.Response != want || c.Check != "unknown" || c.Exit != nil {
			t.Fatal(c)
		}
	}
	a, b, n := s.Calls[0], s.Calls[1], s.Calls[3]
	if a.Target == 0 || a.Target == b.Target || n.Agent == 0 || n.ID == a.ID || n.Target != a.Target || s.Calls[4].Operation != "mcp" {
		t.Fatal(s.Calls)
	}
	checkCoverage(t, s, "search", "measured", 0)
	checkCoverage(t, s, "read", "measured", 3)
	checkCoverage(t, inspect(t, codex).Snapshot, "read", "unsupported", -1)
	get := startUI(t)
	p := get(200)
	if len(p.Sessions) != 2 || p.Sessions[0].Client != "claude-code" || p.Sessions[1].Client != "codex-cli" {
		t.Fatal("client history not scoped")
	}
	if !strings.Contains(p.Sessions[0].Values[s.Cursor].Text, "configuration") {
		t.Fatal("reply omitted")
	}
	invoke(t, 0, nil, "project", "forget", "--confirm")
	get(503)
	invoke(t, 1, nil, "session", id, "--client", "claude-code")
}

func TestClaudeInterruptedPrefixAndReplay(t *testing.T) {
	data, err := os.ReadFile("testdata/claude.events")
	if err != nil {
		t.Fatal(err)
	}
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	prefix := string(data[:bytes.Index(data, []byte("No file at"))])
	id, _ := importClaude(t, prefix, false)
	before := claudeReport(t, id).Snapshot
	if before.Disconnects != 1 || before.UnresolvedCalls != 4 {
		t.Fatal(before)
	}
	checkCoverage(t, before, "read", "missing", -1)
	for i := 0; i < 2; i++ {
		same, n := importClaude(t, string(data), false)
		if same != id || i == 1 && n != 0 {
			t.Fatal("duplicate delivery", n)
		}
	}
	after := claudeReport(t, id).Snapshot
	if after.Disconnects != 1 || len(after.Calls) != 6 || after.UnresolvedCalls+after.Conflicts != 0 {
		t.Fatal(after)
	}
	checkCoverage(t, after, "read", "unknown", -1)
	if len(startUI(t)(200).Sessions[0].Values) != 0 {
		t.Fatal("default import retained text")
	}
}

func TestClaudeRecoveredBashStillNeedsAnExit(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	prefix := claudeHeader + `{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"s","name":"Bash","input":{"command":"echo sample"}}]}}
`
	id, _ := importClaude(t, prefix, false)
	get := startUI(t)
	if s := get(200).Sessions[0]; s.Status != "Result missing" || s.Snapshot.UnresolvedCalls != 1 {
		t.Fatal(s)
	}
	full := prefix + `{"type":"user","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"s","is_error":false}]}}
{"type":"result","session_id":"sample","subtype":"success","is_error":false}
`
	if same, _ := importClaude(t, full, false); same != id {
		t.Fatal("replay opened another session")
	}
	s := get(200).Sessions[0]
	if s.Status != "Unresolved" || s.Snapshot.UnresolvedCalls != 1 || s.Snapshot.Disconnects != 1 ||
		len(s.Snapshot.Calls) != 1 || s.Snapshot.Calls[0].Response != "ok" || s.Snapshot.Calls[0].Exit != nil {
		t.Fatal(s)
	}
}

func failedWatch(t *testing.T, prefix string, flags ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	in := io.MultiReader(strings.NewReader(prefix), iotest.ErrReader(errors.New("DEMO_SECRET")))
	args := append([]string{"watch", "--stdin", "--json"}, flags...)
	if code := cli.Run(t.Context(), args, in, &out, &diag); code != 1 || strings.Contains(diag.String()+out.String(), "DEMO_SECRET") {
		t.Fatalf("unexpected read failure exit or disclosure (exit %d)", code)
	}
	var header saved
	if err := json.NewDecoder(&out).Decode(&header); err != nil || header.Session <= 0 {
		t.Fatal("missing watch session header")
	}
	return strconv.FormatInt(header.Session, 10)
}

func TestWatchReaderErrorUsesProducerReceipt(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	codex := failedWatch(t, `{"type":"thread.started","thread_id":"sample"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"command_execution","id":"sample","status":"in_progress"}}
`)
	r := inspect(t, codex)
	if len(r.Entries) != 3 || r.Entries[2].Event.Kind != "stream.lost" ||
		len(r.Snapshot.Calls) != 1 || r.Snapshot.Calls[0].Response != "unknown" {
		t.Fatal(r)
	}
	claude := failedWatch(t, claudeHeader+`{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"m","name":"mcp__example__find","input":{}}]}}
`, "--client", "claude-code")
	r = claudeReport(t, claude)
	if len(r.Entries) != 3 || r.Entries[2].Event.Kind != "stream.error" ||
		len(r.Snapshot.Calls) != 1 || r.Snapshot.Calls[0].Response != "unknown" {
		t.Fatal(r)
	}
}

const claudeReadStart = `{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"r","name":"Read","input":{"file_path":"sample.go"}}]}}
`
const claudeReadEnd = `{"type":"user","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"r","is_error":false}]}}
{"type":"result","session_id":"sample","subtype":"success","is_error":false}
`

func TestClaudeReaderErrorAfterRecordedTruncation(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	prefix := claudeHeader + claudeReadStart
	id, _ := importClaude(t, prefix, false)
	for range 2 {
		if same := failedWatch(t, prefix, "--client", "claude-code"); same != id {
			t.Fatal("replay opened another session")
		}
		r := claudeReport(t, id)
		if len(r.Entries) != 4 || r.Entries[2].Event.Kind != "stream.lost" || r.Entries[3].Event.Kind != "stream.error" ||
			len(r.Snapshot.Calls) != 1 || r.Snapshot.Calls[0].Response != "unknown" {
			t.Fatal(r)
		}
	}
	if same, n := importClaude(t, prefix+claudeReadEnd, false); same != id || n != 2 {
		t.Fatal("full replay did not append only the result and terminal receipt")
	}
	failedWatch(t, prefix, "--client", "claude-code")
	r := claudeReport(t, id)
	if len(r.Entries) != 6 || r.Snapshot.Disconnects != 2 || r.Snapshot.Conflicts != 0 ||
		len(r.Snapshot.Calls) != 1 || r.Snapshot.Calls[0].Response != "ok" {
		t.Fatal(r)
	}
}

func TestClaudeReplayLossAppliesOnlyAfterCallStart(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	id, _ := importClaude(t, claudeHeader, false)
	get := startUI(t)

	in, tail := io.Pipe()
	out, receipts := io.Pipe()
	done := make(chan int, 1)
	go func() {
		defer receipts.Close()
		input := io.MultiReader(strings.NewReader(claudeHeader+claudeReadStart), in)
		done <- cli.Run(t.Context(), []string{"watch", "--stdin", "--json", "--client", "claude-code"}, input, receipts, io.Discard)
	}()
	defer func() {
		tail.Close()
		out.Close()
		in.Close()
		if code := <-done; code != 0 {
			t.Errorf("replay exit %d", code)
		}
	}()
	decoder := json.NewDecoder(out)
	for range 2 { // Session header, then the newly committed Read start.
		var row json.RawMessage
		if err := decoder.Decode(&row); err != nil {
			t.Fatal(err)
		}
	}
	s := get(200).Sessions[0]
	if s.Status != "Unresolved" || s.Snapshot.Cursor != 3 || s.Snapshot.Disconnects != 1 {
		t.Fatal(s)
	}
	checkCoverage(t, s.Snapshot, "read", "unknown", -1)

	tail.Close()
	if _, err := io.Copy(io.Discard, out); err != nil {
		t.Fatal(err)
	}
	s = get(200).Sessions[0]
	if s.Status != "Result missing" || s.Snapshot.Disconnects != 2 {
		t.Fatal(s)
	}
	checkCoverage(t, s.Snapshot, "read", "missing", -1)

	if same, n := importClaude(t, claudeHeader+claudeReadStart+claudeReadEnd, false); same != id || n != 2 {
		t.Fatal("full replay did not recover the Read")
	}
	s = get(200).Sessions[0]
	if s.Snapshot.Disconnects != 2 || s.Snapshot.Conflicts != 0 ||
		len(s.Snapshot.Calls) != 1 || s.Snapshot.Calls[0].Response != "ok" {
		t.Fatal(s)
	}
	checkCoverage(t, s.Snapshot, "read", "unknown", -1)
}

func TestClaudeNeverGuessesAJoinOrCreditsAChangedTarget(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	stream := claudeHeader + `{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"same","name":"Read","input":{"file_path":"one.go"}}]}}
{"type":"user","session_id":"sample","parent_tool_use_id":"other","message":{"content":[{"type":"tool_result","tool_use_id":"same","content":"unrelated"}]}}
{"type":"result","session_id":"sample","subtype":"success","is_error":false}
`
	id, _ := importClaude(t, stream, false)
	s := claudeReport(t, id).Snapshot
	if len(s.Calls) != 1 || s.Calls[0].Response != "unknown" || s.Gaps != 1 {
		t.Fatal(s)
	}
	checkCoverage(t, s, "read", "missing", -1)
	changed := strings.Replace(stream, "one.go", "two.go", 1)
	var out, diag bytes.Buffer
	if cli.Run(t.Context(), []string{"watch", "--client", "claude-code", "--stdin"}, strings.NewReader(changed), &out, &diag) != 1 || !strings.Contains(diag.String(), "Conflicting") {
		t.Fatal("changed target was replayed")
	}
	s = claudeReport(t, id).Snapshot
	if !s.Calls[0].Disputed || s.Conflicts != 1 {
		t.Fatal(s)
	}
}

func TestClaudeDenialDoesNotEraseContradictoryEvidence(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	data := claudeHeader + `{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"s","name":"Bash","input":{"command":"DEMO_SECRET"}}]}}
{"type":"user","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"s","is_error":false}]}}
{"type":"result","session_id":"sample","subtype":"success","is_error":true,"permission_denials":[{"tool_use_id":"s","tool_name":"Bash"}]}
`
	id, _ := importClaude(t, data, false)
	s := claudeReport(t, id).Snapshot
	if len(s.Calls) != 1 || !s.Calls[0].Disputed || s.Turns[0].Status != "failed" || s.Conflicts != 1 {
		t.Fatal(s)
	}
	checkCoverage(t, s, "shell", "unknown", -1)
}

func TestClaudeFailedResultPreservesDenial(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	data := claudeHeader + `{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"x","name":"Write","input":{"file_path":"sample.go"}}]}}
{"type":"user","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"x","is_error":true}]}}
{"type":"result","session_id":"sample","subtype":"error_max_turns","is_error":false,"permission_denials":[{"tool_use_id":"x","tool_name":"Write"}]}
`
	id, _ := importClaude(t, data, false)
	s := claudeReport(t, id).Snapshot
	if len(s.Turns) != 1 || s.Turns[0].Status != "failed" || len(s.Calls) != 1 || s.Calls[0].Response != "denied" ||
		s.Gaps != 0 || s.Disconnects != 0 {
		t.Fatal(s)
	}
}

func TestClaudeGappedUseStillMakesDenialAmbiguous(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	data := claudeHeader + `{"type":"assistant","session_id":"sample","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"x","name":"Write","input":{}}]}}
{"type":"assistant","session_id":"sample","parent_tool_use_id":"child","message":{"content":[{"type":"tool_use","id":"x","name":"Write","input":{"file_path":"sample.go"}}]}}
{"type":"result","session_id":"sample","subtype":"success","is_error":false,"permission_denials":[{"tool_use_id":"x","tool_name":"Write"}]}
`
	id, _ := importClaude(t, data, false)
	r := claudeReport(t, id)
	s := r.Snapshot
	if len(s.Calls) != 1 || s.Calls[0].Agent == 0 || s.Calls[0].Response != "unknown" || s.Gaps != 2 ||
		len(r.Entries) != 5 || r.Entries[3].Event.Kind != "gap" {
		t.Fatal(r)
	}
}

func TestClaudeRejectsASecondSession(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	data := claudeHeader + `{"type":"result","session_id":"DEMO_SECRET","is_error":false,"subtype":"success"}
`
	var out, diag bytes.Buffer
	if cli.Run(t.Context(), []string{"watch", "--client", "claude-code", "--stdin", "--json"}, strings.NewReader(data), &out, &diag) != 2 || strings.Contains(out.String()+diag.String(), "DEMO_SECRET") {
		t.Fatal("session boundary")
	}
	var h saved
	if err := json.NewDecoder(&out).Decode(&h); err != nil {
		t.Fatal(err)
	}
	s := claudeReport(t, strconv.FormatInt(h.Session, 10)).Snapshot
	if len(s.Turns) != 1 || s.Turns[0].Status != "open" || s.Disconnects != 1 {
		t.Fatal(s)
	}
}
