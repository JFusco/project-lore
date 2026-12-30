package delivery

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func witnessedLayout(l journal.Lesson) LayoutChannel {
	return LayoutChannel{Version: journal.LayoutVersion{ID: l.ID, Revision: l.Revision}, WitnessedUserStart: true, ExclusiveSupplier: true, ObserveFirstRequest: true, FenceTools: true, WitnessWriter: true}
}

// Inputs and witness reports below are generated entirely by this test.
func exerciseLayout(t *testing.T, c journal.Checkout, launch Launch, routes []Route, lesson journal.Lesson) {
	t.Helper()
	ctx := t.Context()
	launch.SyntheticFixture = false
	launch.Policy.Inline = false
	channel := witnessedLayout(lesson)
	launch.Layout = &channel
	raw := func(id, name string, fields ...string) []byte {
		m := map[string]string{"session_id": id, "cwd": launch.Root, "hook_event_name": name}
		for i := 0; i < len(fields); i += 2 {
			m[fields[i]] = fields[i+1]
		}
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	startup := func(id string) []byte { return raw(id, "SessionStart", "source", "startup") }
	for _, flag := range []*bool{&channel.WitnessedUserStart, &channel.ExclusiveSupplier, &channel.ObserveFirstRequest, &channel.FenceTools, &channel.WitnessWriter} {
		*flag = false
		if _, err := Start(ctx, c, launch, routes, startup("incomplete")); err == nil {
			t.Fatal("incomplete host")
		}
		*flag = true
	}
	for _, extra := range []string{"agent_id", "is_replay", "isReplay", "IsReplay", "fork", "parent_session_id", "turn_id", "additionalContext"} {
		if _, err := Start(ctx, c, launch, routes, raw("incomplete", "SessionStart", "source", "startup", extra, "x")); err == nil {
			t.Fatal("unexpected field", extra)
		}
	}
	for _, source := range []string{"clear", "compact", "resume", "fork"} {
		if _, err := Start(ctx, c, launch, routes, raw("incomplete", "SessionStart", "source", source)); err == nil {
			t.Fatal(source)
		}
	}
	for _, prompt := range []string{"Weather today?", "Do not " + launch.Prompt} {
		other := launch
		other.Prompt = prompt
		if _, err := Start(ctx, c, other, routes, startup("incomplete")); err == nil {
			t.Fatal("unrelated prompt")
		}
	}
	for _, id := range []string{"replay", "delegated", "wrong-version", "partial", "deadline", "duplicate", "mismatch", "different-request", "claude"} {
		next := launch
		turn := "turn_id"
		if id == "claude" {
			next.Client = "claude-code"
			turn = "prompt_id"
		}
		pin := channel
		next.Layout = &pin
		if id == "wrong-version" {
			pin.Version.Revision++
		}
		if id == "partial" {
			next.Policy.Limit = 180
		}
		r, err := Start(ctx, c, next, routes, startup(id))
		if err != nil {
			t.Fatal(id, err)
		}
		pin.Version.Revision++
		fields := []string{"prompt", launch.Prompt, turn, "first"}
		switch id {
		case "replay":
			fields = append(fields, "is_replay", "true")
		case "delegated":
			fields = append(fields, "parent_tool_use_id", "other")
		case "deadline":
			r.CloseWindow()
		}
		submit := raw(id, "UserPromptSubmit", fields...)
		b, err := r.Hook(ctx, submit)
		switch id {
		case "replay", "delegated", "wrong-version", "partial", "deadline":
			if len(b) != 0 {
				t.Fatal(id, "sent advice or reference")
			}
			if again, _ := r.Hook(ctx, raw(id, "UserPromptSubmit", fields[:4]...)); len(again) > 0 {
				t.Fatal("retry sent context")
			}
			continue
		}
		var result struct {
			HookSpecificOutput struct{ AdditionalContext string }
		}
		if err != nil || json.Unmarshal(b, &result) != nil {
			t.Fatal(id, err)
		}
		body := result.HookSpecificOutput.AdditionalContext
		if strings.Count(body, lesson.Advice) != 1 {
			t.Fatal("missing exact advice")
		}
		proof := journal.FirstRequest{Client: next.Client, Native: id, Turn: "first", Number: 1, Copies: 1, BeforeAction: true, Context: body, PromptDigest: sha256.Sum256([]byte(next.Prompt))}
		switch id {
		case "duplicate":
			proof.Copies = 2
		case "mismatch":
			proof.Context += "!"
		case "different-request":
			other := proof
			other.PromptDigest = sha256.Sum256([]byte("Weather today?"))
			if err := r.Confirm(ctx, other); !errors.Is(err, journal.ErrDenied) {
				t.Fatal("confirmation of a different observed request", err)
			}
		}
		err = r.Confirm(ctx, proof)
		if id == "different-request" {
			if !errors.Is(err, journal.ErrDenied) {
				t.Fatal("confirmation reopened with the original request", err)
			}
		} else if (err == nil) != (id == "claude") {
			t.Fatal("confirmation", id, err)
		}
		if again, _ := r.Hook(ctx, submit); len(again) != 0 {
			t.Fatal("context repeated")
		}
	}
}
