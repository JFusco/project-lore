package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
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
		for _, kind := range []string{"turn.started", "turn.completed"} {
			must(s.RecordCallback(ctx, journal.Callback{Kind: kind, Turn: "sender-turn"}))
		}
		_, err = c.SaveHandoff(ctx, s.ID(), 0, journal.Progress{Goal: "repair", Focus: "validation", Failures: 2}, true)
		must(err)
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
	}
}
