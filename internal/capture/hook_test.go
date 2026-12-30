package capture

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/trace"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func private(t *testing.T) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	must(t, os.Chmod(d, 0700))
	return d
}

type fixture struct {
	root, store string
	r           *journal.Registry
	c           journal.Checkout
}

func (f *fixture) open(t *testing.T) {
	r, err := journal.OpenRegistry(t.Context(), f.store)
	must(t, err)
	f.r = r
	t.Cleanup(func() { r.Close() })
}

func enrolled(t *testing.T, text bool) *fixture {
	t.Helper()
	f := &fixture{root: private(t), store: private(t)}
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "start", "--allow-empty"}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = f.root
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		must(t, cmd.Run())
	}
	f.open(t)
	c, err := f.r.Enroll(t.Context(), f.root, journal.Options{Capture: true, Conversations: text})
	must(t, err)
	f.c = c
	return f
}

func (f *fixture) recent(t *testing.T, n int) []journal.History {
	t.Helper()
	rows, more, err := f.c.Recent(t.Context())
	must(t, err)
	if more || len(rows) != n {
		t.Fatalf("expected %d sessions, got %d", n, len(rows))
	}
	return rows
}

func TestCallbackRecovery(t *testing.T) {
	for _, client := range []string{"codex-cli", "claude-code"} {
		t.Run(client, func(t *testing.T) {
			ctx := t.Context()
			f := enrolled(t, true)
			src := event.Live(client)
			key, err := f.c.CallbackBinding(ctx, f.root, src)
			must(t, err)
			submit := func(name, turn string, extras ...string) error {
				h := map[string]string{"session_id": "private-session", "hook_event_name": name, "cwd": f.root, "tool_input": "private-command"}
				if client == "codex-cli" {
					h["turn_id"] = turn
				} else {
					h["prompt_id"] = turn
				}
				for i := 0; i < len(extras); i += 2 {
					h[extras[i]] = extras[i+1]
				}
				data, err := json.Marshal(h)
				must(t, err)
				return Hook(ctx, f.c, f.root, src, key, bytes.NewReader(data))
			}
			if submit("SessionStart", "", "source", "resume") == nil || submit("SessionStart", "", "source", "startup", "agent_id", "child") == nil {
				t.Fatal("admitted orphan")
			}
			must(t, submit("SessionStart", "", "source", "startup"))
			if submit("Stop", "a") == nil || submit("UserPromptSubmit", "a", "cwd", f.store) == nil {
				t.Fatal("admitted wrong scope")
			}
			for range 2 {
				must(t, submit("UserPromptSubmit", "a", "prompt", "request"))
				must(t, submit("PreToolUse", "a", "tool_use_id", "private-tool", "tool_name", "Bash"))
			}
			must(t, f.r.Close())
			f.open(t)
			f.c, err = f.r.Resolve(ctx, f.root)
			must(t, err)
			must(t, submit("SessionStart", "", "source", "resume"))
			row := f.recent(t, 1)[0]
			snapshot := trace.Build(row.Entries)
			if len(row.Entries) != 2 || snapshot.UnresolvedCalls != 1 || snapshot.Turns[0].Status != "open" || row.Attempt.Exchanges[0].Reply.State != "missing" {
				t.Fatal("lost interrupted prefix")
			}
			must(t, submit("Interrupt", "a"))
			must(t, submit("UserPromptSubmit", "b", "prompt", "request"))
			for range 2 {
				must(t, submit("PostToolUse", "a", "tool_use_id", "private-tool", "tool_name", "Bash", "tool_response", "private-result"))
				must(t, submit("Stop", "b", "last_assistant_message", "visible answer"))
			}
			row = f.recent(t, 1)[0]
			snapshot = trace.Build(row.Entries)
			x := row.Attempt.Exchanges
			if len(x) != 2 || x[0].Origin != "unknown" || x[0].Reply.State != "missing" || x[1].Reply.Value.Text != "visible answer" || x[1].Request.Value.Text != "request" || x[0].ID == x[1].ID {
				t.Fatal("crossed exchanges")
			}
			if len(row.Entries) != 6 || len(snapshot.Calls) != 1 || snapshot.Calls[0].Turn != 1 || snapshot.Calls[0].Response != "ok" || snapshot.Calls[0].Exit != nil || snapshot.UnresolvedCalls != 1 {
				t.Fatalf("late return: %+v", snapshot)
			}
			raw, err := json.Marshal(row)
			must(t, err)
			if bytes.Contains(raw, []byte("private-")) {
				t.Fatal("leaked raw data")
			}
			must(t, f.r.Disable(ctx, f.root, false))
			if submit("Stop", "a") == nil {
				t.Fatal("paused write")
			}
			f.c, err = f.r.Enroll(ctx, f.root, journal.Options{Capture: true, Conversations: true})
			must(t, err)
			if submit("SessionStart", "", "source", "startup") == nil {
				t.Fatal("stale binding")
			}
			f.recent(t, 0)
		})
	}
}

func TestNestedCallbacks(t *testing.T) {
	f := enrolled(t, true)
	ctx := t.Context()
	src := event.Live("claude-code")
	key, err := f.c.CallbackBinding(ctx, f.root, src)
	must(t, err)
	send := func(h hook) {
		t.Helper()
		h.Session, h.CWD = "root", f.root
		raw, err := json.Marshal(h)
		must(t, err)
		must(t, Hook(ctx, f.c, f.root, src, key, bytes.NewReader(raw)))
	}
	send(hook{Name: "SessionStart", Source: "startup"})
	send(hook{Name: "UserPromptSubmit", PromptID: "one", Prompt: strings.Repeat("x", 5000) + " password"})
	for i, item := range []string{"first", "second", "first", "edit"} {
		h := hook{Name: "PreToolUse", PromptID: "one", Tool: "mcp__fixture__wait", Item: item}
		if i == 2 {
			h.Agent = "child"
		}
		if i == 3 {
			h.Tool = "Edit"
		}
		send(h)
		h.Name = "PostToolUse"
		switch i {
		case 0:
			h.Response = json.RawMessage("{\"isError\":true}")
		case 1:
			h.Response = json.RawMessage("[]")
		case 2:
			h.Name = "PostToolUseFailure"
			h.Interrupted = true
		case 3:
			h.Name = "PermissionDenied"
		}
		send(h)
		send(h)
	}
	send(hook{Name: "Stop", PromptID: "one", Answer: "I cannot do that."})
	row := f.recent(t, 1)[0]
	calls := trace.Build(row.Entries).Calls
	if len(calls) != 4 || calls[0].ID == calls[1].ID || calls[0].ID == calls[2].ID || calls[2].Agent == 0 || calls[0].Target != calls[1].Target {
		t.Fatal("conflated operations")
	}
	for i, want := range []string{"error", "ok", "interrupted", "denied"} {
		if calls[i].Response != want || calls[i].Check != "unknown" {
			t.Fatalf("call %+v", calls[i])
		}
	}
	x := row.Attempt.Exchanges
	if len(x) != 1 || x[0].Request.State != "redacted" || x[0].Reply.Value.Text != "I cannot do that." {
		t.Fatal("lost refusal or disclosed input")
	}
	if _, err = f.c.CallbackBinding(ctx, f.root, event.Live("other-cli")); !errors.Is(err, journal.ErrDenied) {
		t.Fatal("unqualified client")
	}
}

func TestCallbackIdentity(t *testing.T) {
	f := enrolled(t, true)
	src := event.Live("codex-cli")
	ctx := t.Context()
	binding, err := f.c.CallbackBinding(ctx, f.root, src)
	must(t, err)
	for _, extra := range []string{
		`"isReplay":true`, `"is_replay":true`, `"agent_type":"child"`, `"parent_tool_use_id":"child"`,
		`"session_id":"other"`, `"tool_use_id":"tool"`,
	} {
		raw := `{"hook_event_name":"SessionStart","source":"startup","session_id":"session","cwd":"` + f.root + `",` + extra + `}`
		if Hook(ctx, f.c, f.root, src, binding, strings.NewReader(raw)) == nil {
			t.Fatal("admitted ambiguous startup")
		}
	}
	f.recent(t, 0)
	if _, err := f.c.CallbackBinding(ctx, f.store, src); !errors.Is(err, journal.ErrDenied) {
		t.Fatal("binding accepted outside project")
	}
}

func TestCallbackEnvelope(t *testing.T) {
	f := enrolled(t, true)
	ctx := t.Context()
	src := event.Live("claude-code")
	binding, err := f.c.CallbackBinding(ctx, f.root, src)
	must(t, err)
	send := func(fields string) error {
		raw := `{"cwd":"` + f.root + `",` + fields + `}`
		return Hook(ctx, f.c, f.root, src, binding, strings.NewReader(raw))
	}
	const start = `"hook_event_name":"SessionStart","source":"startup","session_id":`
	if send(start+`"\ud800"`) == nil || send(start+`"s","AGENT_ID":"child"`) == nil {
		t.Fatal("ambiguous startup")
	}
	f.recent(t, 0)
	must(t, send(start+`"\ud83d\udce6"`))
	const session = `"session_id":"📦",`
	const turn = session + `"prompt_id":"turn",`
	if send(session+`"hook_event_name":"UserPromptSubmit","prompt_id":"\udfff"`) == nil {
		t.Fatal("lossy turn")
	}
	must(t, send(turn+`"hook_event_name":"UserPromptSubmit","prompt":"request"`))
	for _, name := range []string{`"mcp__sample__\ud800"`, `"mcp__sample__\udfff"`} {
		if send(turn+`"hook_event_name":"PreToolUse","tool_name":`+name+`,"tool_use_id":"lossy"`) == nil {
			t.Fatal("lossy tool identifier")
		}
	}
	const pre = turn + `"hook_event_name":"PreToolUse","tool_name":"Bash",`
	for _, bad := range []string{`"tool_use_id":"\ud800"`, `"tool_use_id":"a","agent_id":"\udfff"`, `"tool_use_id":"a","agent_id":"child","parent_tool_use_id":"extra"`} {
		if send(pre+bad) == nil {
			t.Fatal("invalid tool identity")
		}
	}
	for range 2 {
		must(t, send(pre+`"tool_use_id":"a"`))
		must(t, send(pre+`"tool_use_id":"a","agent_id":"child"`))
	}
	const post = turn + `"hook_event_name":"PostToolUse","tool_use_id":"a","tool_name":"Bash","tool_response":`
	for _, bad := range []string{`{"isError":true,"isError":false}`, `{"is_error":true,"is_error":false}`, `{"isError":false,"is_error":true}`, `{"is_error":false,"isError":true}`, `{"is_error":false,"isError":false}`} {
		if send(post+bad) == nil {
			t.Fatal("ambiguous tool result")
		}
	}
	must(t, send(post+`{"isError":true}`))
	must(t, send(turn+`"hook_event_name":"PostToolUse","tool_use_id":"a","agent_id":"child","tool_name":"Bash","tool_response":{"is_error":false,"nested":{"isError":true}}`))
	row := f.recent(t, 1)[0]
	calls := trace.Build(row.Entries).Calls
	if len(row.Entries) != 5 || len(calls) != 2 || calls[1].Response != "ok" || calls[0].Response != "error" || calls[1].Agent == 0 {
		t.Fatal("lost nested identity or recorded invalid input")
	}
}

func TestCallbackCodexOptionalReply(t *testing.T) {
	ctx := t.Context()
	f := enrolled(t, true)
	src := event.Live("codex-cli")
	key, err := f.c.CallbackBinding(ctx, f.root, src)
	must(t, err)
	send := func(name string, fields map[string]any) {
		t.Helper()
		h := map[string]any{"hook_event_name": name, "session_id": "chat", "turn_id": "turn", "cwd": f.root}
		for k, v := range fields {
			h[k] = v
		}
		raw, err := json.Marshal(h)
		must(t, err)
		must(t, Hook(ctx, f.c, f.root, src, key, bytes.NewReader(raw)))
	}
	send("SessionStart", map[string]any{"source": "startup"})
	send("UserPromptSubmit", map[string]any{"prompt": "request"})
	send("Stop", map[string]any{"last_assistant_message": nil})
	first := f.recent(t, 1)[0]
	if len(first.Entries) != 2 || first.Attempt.Exchanges[0].Reply.State != "missing" {
		t.Fatal("missing message supplied an answer")
	}
	send("Stop", map[string]any{"last_assistant_message": "visible"})
	send("Stop", map[string]any{"last_assistant_message": nil})
	row := f.recent(t, 1)[0]
	x := row.Attempt.Exchanges[0]
	if len(row.Entries) != 2 || x.Disputed || x.Reply.Value == nil || x.Reply.Value.Text != "visible" {
		t.Fatal("no reply displaced real evidence")
	}
}
