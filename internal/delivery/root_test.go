package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/project"
	"github.com/JFusco/project-lore/internal/repair"
)

func TestMatch(t *testing.T) {
	resume := &journal.Progress{Goal: "repair", Focus: "validation"}
	route := Route{"Review the failed build", journal.Intent{Resume: resume}}
	for _, tc := range []struct {
		phrase string
		want   bool
	}{
		{"review a different build", false}, {"Do not resume repair validation", false},
		{"Resume repair validation.", true}, {"CONTINUE repair validation", true},
		{"Resume repair validation and write", false}, {"Review the failed build.", true},
		{"The note says: Review the failed build", false},
	} {
		i, err := match(tc.phrase, []Route{route})
		if err != nil || (i.Resume != nil) != tc.want || i.Resume != nil && *i.Resume != *resume {
			t.Fatal(tc.phrase, err)
		}
	}
	if _, err := match(route.Phrase, []Route{route, route}); err == nil {
		t.Fatal("ambiguous route")
	}
}

func TestRoot(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	store := t.TempDir()
	must(os.Chmod(store, 0700))
	root, err := filepath.EvalSymlinks(t.TempDir())
	must(err)
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "test: empty project", "--allow-empty"}} {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = root
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		must(cmd.Run())
	}
	reg, err := journal.OpenRegistry(ctx, store)
	must(err)
	defer reg.Close()
	c, err := reg.Enroll(ctx, root, journal.Options{Capture: true, Handoff: true})
	must(err)
	const prompt = "Resume repair validation."
	raw := func(id, name string, attrs ...string) []byte {
		fields := map[string]string{"cwd": root, "session_id": id, "hook_event_name": name}
		for i := 0; i < len(attrs); i += 2 {
			fields[attrs[i]] = attrs[i+1]
		}
		b, err := json.Marshal(fields)
		must(err)
		return b
	}
	for _, client := range []string{"codex-cli", "claude-code"} {
		other, turn := "claude-code", "turn_id"
		if client == "claude-code" {
			other, turn = "codex-cli", "prompt_id"
		}
		s, err := c.OpenCallback(ctx, event.Live(other), "sender", true)
		must(err)
		progress := journal.Progress{Goal: "repair", Focus: "validation", Failures: 2}
		path := filepath.Join(root, other)
		must(os.WriteFile(path, nil, 0600))
		change := project.FileChange{Path: other, After: "two failures\n"}
		sender, err := s.StartHandoff(ctx, journal.Callback{Kind: "turn.started", Turn: "sender-turn"}, progress, &change)
		must(err)
		ref := journal.LiveRef{Reference: journal.Reference{Item: "append", Target: other}}
		must(s.RecordCallback(ctx, journal.Callback{Kind: "call.started", Turn: "sender-turn", Op: "write", Ref: ref}))
		pending, err := sender.Finish(ctx, journal.Callback{Kind: "turn.interrupted", Turn: "sender-turn"}, journal.Settlement{})
		must(err)
		if pending.State != "recovery" || pending.Progress != nil {
			t.Fatal("interrupted work offered")
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
		must(err)
		_, err = f.WriteString("two failures\n")
		must(err)
		must(f.Close())
		ref.Target = ""
		must(s.RecordCallback(ctx, journal.Callback{Kind: "call.returned", Turn: "sender-turn", Result: "ok", Ref: ref}))
		id, err := project.Inspect(ctx, root)
		must(err)
		stamp, err := project.Workspace(ctx, root, id)
		must(err)
		checkpoint, err := sender.Reconcile(ctx, journal.Settlement{WriteItem: "append", WritersSettled: true, Observations: 4, Workspace: stamp})
		must(err)
		if checkpoint.Task != pending.Task || checkpoint.Generation != 2 || checkpoint.State != "offer" || checkpoint.Progress == nil || *checkpoint.Progress != progress {
			t.Fatal(checkpoint)
		}
		l := Launch{Client: client, Root: root, Prompt: prompt, Policy: journal.EnvelopePolicy{Limit: 1000, Inline: true}}
		start := func(id string) []byte { return raw(id, "SessionStart", "source", "startup") }
		submit := func(id string, attrs ...string) []byte {
			return raw(id, "UserPromptSubmit", append([]string{"prompt", prompt, turn, "first"}, attrs...)...)
		}
		if _, err = Start(ctx, c, l, nil, start("untrusted")); err == nil {
			t.Fatal("unwitnessed start")
		}
		l.IsolatedRoot = true
		for _, bad := range [][]byte{raw("s", "SessionStart", "source", "resume"), raw("s", "SessionStart", "source", "startup", "agent_id", "child"), raw("s", "SessionStart", "source", "startup", "cwd", store)} {
			if _, err = Start(ctx, c, l, nil, bad); err == nil {
				t.Fatal("invalid start")
			}
		}
		for key, evt := range map[string][]byte{
			"early": raw("early", "PreToolUse"), "wrong": submit("some-other-session"), "child": submit("child", "agent_type", "reviewer"),
			"replay": submit("replay", "isReplay", "true"), "empty": submit("empty", turn, ""), "changed": submit("changed", "prompt", "other"), "expired": submit("expired"),
		} {
			r, err := Start(ctx, c, l, nil, start(key))
			must(err)
			window, cancel := context.WithCancel(ctx)
			if key == "expired" {
				cancel()
			}
			out, _ := r.Hook(window, evt)
			cancel()
			if len(out) > 0 {
				t.Fatal("unexpected context", key)
			}
			if out, _ := r.Hook(ctx, submit(key)); len(out) > 0 {
				t.Fatal("late delivery", key)
			}
		}
		var response struct {
			HookSpecificOutput struct{ HookEventName, AdditionalContext string }
		}
		observed := sha256.Sum256([]byte(prompt))
		// Use a reference so each control can receive context without
		// reserving the checkpoint needed by the successful offer below.
		limited := l
		limited.Policy.Limit = 110
		for _, tc := range []struct {
			id     string
			digest [32]byte
		}{{"missing-input", [32]byte{}}, {"changed-input", sha256.Sum256([]byte("different request"))}} {
			r, err := Start(ctx, c, limited, nil, start(tc.id))
			must(err)
			out, err := r.Hook(ctx, submit(tc.id))
			must(err)
			must(json.Unmarshal(out, &response))
			proof := journal.FirstRequest{Client: client, Native: tc.id, Turn: "first", Context: response.HookSpecificOutput.AdditionalContext, BeforeAction: true, Number: 1, Copies: 1, PromptDigest: tc.digest}
			if proof.Context == "" {
				t.Fatal("missing reference for", client, tc.id)
			}
			if err := r.Confirm(ctx, proof); !errors.Is(err, journal.ErrDenied) {
				t.Fatalf("%s %s confirmed: %v", client, tc.id, err)
			}
			proof.PromptDigest = observed
			if err := r.Confirm(ctx, proof); !errors.Is(err, journal.ErrDenied) {
				t.Fatalf("%s %s reopened the window: %v", client, tc.id, err)
			}
		}
		r, err := Start(ctx, c, l, nil, start("new"))
		must(err)
		if r.policy.Inline {
			t.Fatal("inline advice enabled for a non-synthetic launch", client)
		}
		if _, err = Start(ctx, c, l, nil, start("new")); err == nil {
			t.Fatal("duplicate start")
		}
		out, err := r.Hook(ctx, submit("new"))
		must(err)
		must(json.Unmarshal(out, &response))
		h := response.HookSpecificOutput
		if h.HookEventName != "UserPromptSubmit" || !strings.Contains(h.AdditionalContext, `"reported_failures":2`) || !strings.Contains(h.AdditionalContext, "Continue") || strings.Contains(h.AdditionalContext, prompt) {
			t.Fatal("wrong offer")
		}
		proof := journal.FirstRequest{Client: client, Native: "new", Turn: "first", Context: h.AdditionalContext, BeforeAction: true, Number: 1, Copies: 1, PromptDigest: observed}
		decision := journal.Launch{Task: checkpoint.Task, Generation: checkpoint.Generation, Client: client}
		if _, err := c.DecideHandoff(ctx, decision, true); !errors.Is(err, journal.ErrDenied) {
			t.Fatal("unconfirmed", err)
		}
		must(r.Confirm(ctx, proof))
		if err = r.Confirm(ctx, proof); err == nil {
			t.Fatal("proof replay")
		}
		for _, evt := range [][]byte{submit("new"), raw("new", "SessionStart", "source", "compact"), raw("new", "SessionStart", "source", "resume")} {
			out, err = r.Hook(ctx, evt)
			must(err)
			if len(out) != 0 {
				t.Fatal("repeated delivery")
			}
		}
		if _, err := c.OpenCallback(ctx, event.Live(client), "new", false); !errors.Is(err, journal.ErrDenied) {
			t.Fatal("bound before Continue", err)
		}
		continued, err := c.DecideHandoff(ctx, decision, true)
		must(err)
		if _, err := c.DecideHandoff(ctx, decision, true); err == nil {
			t.Fatal("repeated decision")
		}
		bound, err := c.OpenCallback(ctx, event.Live(client), "new", false)
		must(err)
		if continued.ID() != bound.ID() || bound.ID() != r.receipt.SessionID() {
			t.Fatal("different attempt")
		}
		must(bound.RecordCallback(ctx, journal.Callback{Kind: "turn.started", Turn: "continue"}))
		read := journal.LiveRef{Reference: journal.Reference{Item: "check", Target: other}}
		must(bound.RecordCallback(ctx, journal.Callback{Kind: "call.started", Turn: "continue", Op: "read", Ref: read}))
		contents, err := os.ReadFile(path)
		must(err)
		if string(contents) != "two failures\n" {
			t.Fatal("lost or repeated effect")
		}
		read.Target = ""
		must(bound.RecordCallback(ctx, journal.Callback{Kind: "call.returned", Turn: "continue", Result: "ok", Ref: read}))
		must(bound.RecordCallback(ctx, journal.Callback{Kind: "turn.completed", Turn: "continue"}))
		sources, err := c.HandoffSources(ctx)
		must(err)
		found := false
		for _, source := range sources {
			if source.Session == bound.ID() && source.Task == checkpoint.Task {
				found = true
			}
		}
		if !found {
			t.Fatal("continuation lost task identity")
		}
		checkRecovery := func(when string) {
			t.Helper()
			next, err := c.SaveHandoff(ctx, bound.ID(), checkpoint.Generation, progress, true)
			if err != nil || next.State != "recovery" || next.Progress != nil || next.Generation != checkpoint.Generation {
				t.Fatalf("%s to %s %s forgetting sender: got state %q, generation %d, progress %v, error %v",
					other, client, when, next.State, next.Generation, next.Progress, err)
			}
		}
		checkRecovery("before")
		must(s.Forget(ctx))
		checkRecovery("after")
		t.Logf("%s to %s, two reported failures, one append, confirmed offer, explicit Continue, one read", other, client)
	}
}

// Start with two independent fixes. Drive the same confirmed callback
// through the operator's native edit witness, including a wrong session.
func TestRootOutcome(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	store := t.TempDir()
	must(os.Chmod(store, 0700))
	root, err := filepath.EvalSymlinks(t.TempDir())
	must(err)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Dir = root
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		out, err := cmd.Output()
		must(err)
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	reg, err := journal.OpenRegistry(ctx, store)
	must(err)
	defer reg.Close()
	opts := journal.Options{Capture: true, Injection: true}
	q := journal.Condition{Path: "state", Prerequisite: "policy", Goal: "Check JSON formatting."}
	must(os.WriteFile(filepath.Join(root, "policy"), []byte("one"), 0600))
	git("add", "policy")
	put := func(b []byte) { must(os.WriteFile(filepath.Join(root, q.Path), b, 0600)); git("add", q.Path) }
	var c journal.Checkout
	var original string
	base := func(n string) {
		put([]byte("[" + n + "]"))
		git("commit", "-qm", "test: failing input")
		original = git("rev-parse", "HEAD")
		c, err = reg.Enroll(ctx, root, opts)
		must(err)
	}
	publish := func(_ context.Context, b []byte) ([32]byte, error) {
		put(b)
		child := git("commit-tree", git("write-tree"), "-p", original, "-m", "test: format")
		raw, err := hex.DecodeString(child)
		must(err)
		git("update-ref", "HEAD", child, original)
		return sha256.Sum256(raw), nil
	}
	for i, client := range []string{"codex-cli", "claude-code"} {
		n := string(rune('1' + i))
		base(n)
		p := journal.RepairPlan{Client: client, Task: n, Condition: q, Check: journal.JSONLayout, Origin: "independent"}
		ticket, err := c.PrepareRepair(ctx, p)
		must(err)
		fixed := []byte("[\n  " + n + "\n]\n")
		child, err := publish(ctx, fixed)
		must(err)
		got, err := ticket.Verify(ctx, journal.Edit{Production: journal.Production{Session: ticket.Session(), Case: ticket.Case(), Revision: child}, Client: client, Task: n, Target: q.Path, Settled: true, Digest: sha256.Sum256(fixed)})
		must(err)
		if got != evidence.Recovered {
			t.Fatal(got)
		}
	}
	base("3")
	drafts, err := c.Drafts(ctx, 0, false)
	must(err)
	if len(drafts) != 1 {
		t.Fatal(len(drafts))
	}
	d, err := c.ReviewDetail(ctx, drafts[0].ID)
	must(err)
	lesson, err := c.Decide(ctx, d.ID, journal.Decision{Action: "approve", Review: d.Review, Text: journal.LayoutAdvice})
	must(err)
	const prompt = "Check the JSON layout."
	l := Launch{Client: "codex-cli", Root: root, IsolatedRoot: true, SyntheticFixture: true, Prompt: prompt, Policy: journal.EnvelopePolicy{Inline: true, Limit: 1000}}
	routes := []Route{{Phrase: prompt, Intent: journal.Intent{Rules: []journal.PromptRule{{Check: journal.JSONLayout, Condition: q}}}}}
	exerciseLayout(t, c, l, routes, lesson)
	for _, id := range []string{"late", "wrong", "qualified"} {
		if id == "qualified" {
			channel := witnessedLayout(lesson)
			l.Layout = &channel
			l.SyntheticFixture = false
			l.Policy.Inline = false
		}
		raw := func(name string, more ...string) []byte {
			f := map[string]string{"cwd": root, "session_id": id, "hook_event_name": name}
			for i := 0; i < len(more); i += 2 {
				f[more[i]] = more[i+1]
			}
			b, err := json.Marshal(f)
			must(err)
			return b
		}
		r, err := Start(ctx, c, l, routes, raw("SessionStart", "source", "startup"))
		must(err)
		body, err := r.Hook(ctx, raw("UserPromptSubmit", "prompt", prompt, "turn_id", "first"))
		must(err)
		var reply struct {
			HookSpecificOutput struct{ AdditionalContext string }
		}
		must(json.Unmarshal(body, &reply))
		if _, err := r.PrepareOutcome(ctx, id); !errors.Is(err, journal.ErrDenied) {
			t.Fatal("before confirmation", err)
		}
		must(r.Confirm(ctx, journal.FirstRequest{Client: l.Client, Native: id, Turn: "first", Number: 1, Copies: 1, BeforeAction: true, Context: reply.HookSpecificOutput.AdditionalContext, PromptDigest: sha256.Sum256([]byte(prompt))}))
		if id == "late" {
			_, err = r.Hook(ctx, raw("PreToolUse"))
			must(err)
			if _, err := r.PrepareOutcome(ctx, id); !errors.Is(err, journal.ErrDenied) {
				t.Fatal("late action", err)
			}
			continue
		}
		ticket, err := r.PrepareOutcome(ctx, id)
		must(err)
		if _, err := r.PrepareOutcome(ctx, id); !errors.Is(err, journal.ErrDenied) {
			t.Fatal("second reservation", err)
		}
		input := "4"
		if id == "wrong" {
			input = "3"
		}
		calls := 0
		launch := func(context.Context) (repair.Result, error) {
			calls++
			return repair.Result{Root: "/work", Settled: true, Stream: []byte(`{"type":"thread.started","thread_id":"qualified"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"file_change","id":"x","status":"in_progress","changes":[{"kind":"update","path":"state"}]}}
{"type":"item.completed","item":{"type":"file_change","id":"x","status":"completed","changes":[{"kind":"update","path":"state"}]}}
{"type":"turn.completed"}`), Initial: sha256.Sum256([]byte("[" + input + "]")), Content: []byte("[\n  4\n]\n")}, nil
		}
		got, err := repair.RunPrepared(ctx, ticket, launch, publish)
		if _, again := repair.RunPrepared(ctx, ticket, launch, publish); !errors.Is(again, journal.ErrDenied) || calls != 1 {
			t.Fatal("writer replay", again, calls)
		}
		if id == "wrong" {
			if got != evidence.Inconclusive || !errors.Is(err, journal.ErrCheck) || git("rev-parse", "HEAD") != original {
				t.Fatal("wrong native session", got, err)
			}
			detail, err := c.ReviewDetail(ctx, d.ID)
			must(err)
			if item := detail.Cases[2].Application; item == nil || item.Action != "unknown" {
				t.Fatal(item)
			}
			base("4")
			continue
		}
		must(err)
		if got != evidence.Recovered {
			t.Fatal(got)
		}
		fresh, err := reg.Enroll(ctx, root, opts)
		must(err)
		detail, err := fresh.ReviewDetail(ctx, d.ID)
		must(err)
		if len(detail.Cases) != 4 || len(detail.Support) != 2 {
			t.Fatal("feedback into source evidence")
		}
		if item := detail.Cases[3].Application; item == nil || item.Action != "matched" || item.Lesson != lesson.ID {
			t.Fatal(item)
		}
	}
}
