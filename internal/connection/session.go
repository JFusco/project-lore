package connection

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/JFusco/project-lore/internal/delivery"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

type phase uint8

const (
	startup phase = iota
	submit
	firstRequest
	stop
	complete
	invalid
)

// One per process. The listener serializes callbacks and the provider request.
// No listener endpoint accepts a delivery receipt or a user-selected session.
type session struct {
	desktopReceipt      journal.Delivery
	desktopOrigin       string
	checkout            journal.Checkout
	approved            journal.Lesson
	launch              delivery.Launch
	receiver            *delivery.Root
	phase               phase
	native, turn, block string
	producer            bool
}

func (s *session) hook(ctx context.Context, raw []byte) ([]byte, error) {
	f := stream.Object(raw)
	if f.Bounded("cwd", 4096) != s.launch.Root {
		return nil, errConnection
	}
	if s.launch.Client == "codex-desktop" && (f["background_tasks"] != nil || f["session_crons"] != nil) {
		return nil, errConnection
	}
	name, id := f.Text("hook_event_name"), f.Bounded("session_id", 256)
	key := "prompt_id"
	if s.launch.Client == "codex-cli" || s.launch.Client == "codex-desktop" {
		key = "turn_id"
	}
	turn := f.Bounded(key, 256)
	// Fail on unrecognized fields, including new delegation or replay markers.
	// Never open the transcript or interpret the assistant's answer as proof.
	for k := range f {
		switch k {
		case "hook_event_name", "session_id", "cwd", "permission_mode", "model", "transcript_path":
		case "source":
			if s.phase != startup {
				return nil, errConnection
			}
		case "prompt":
			if s.phase != submit {
				return nil, errConnection
			}
		case key:
			if s.phase != submit && s.phase != stop {
				return nil, errConnection
			}
		case "last_assistant_message", "stop_hook_active", "context_window", "effort", "background_tasks", "session_crons":
			if s.phase != stop {
				return nil, errConnection
			}
		default:
			return nil, errConnection
		}
	}
	switch s.phase {
	case startup:
		if name != "SessionStart" || f.Text("source") != "startup" || id == "" || f["turn_id"] != nil || f["prompt_id"] != nil {
			return nil, errConnection
		}
		if s.launch.Client == "codex-desktop" && id != s.native {
			return nil, errConnection
		}
		if s.producer || s.launch.Client == "codex-desktop" {
			s.native, s.phase = id, submit
			return nil, nil
		}
		rule := journal.PromptRule{Check: journal.JSONLayout, Condition: condition()}
		routes := []delivery.Route{{Phrase: task, Intent: journal.Intent{Rules: []journal.PromptRule{rule}}}}
		r, err := delivery.Start(ctx, s.checkout, s.launch, routes, raw)
		if err != nil {
			return nil, err
		}
		s.receiver, s.native, s.phase = r, id, submit
	case submit:
		if name != "UserPromptSubmit" || s.native != id || turn == "" || f.Text("prompt") != s.launch.Prompt {
			return nil, errConnection
		}
		if s.producer {
			s.turn, s.phase = turn, firstRequest
			return nil, nil
		}
		reply, err := s.submitHook(ctx, raw, turn)
		if err != nil {
			return nil, err
		}
		if s.launch.Prompt == task {
			// Accept only the one version approved for this exercise, never a
			// reference, offer, fallback message or arbitrary rendered text.
			response := stream.Object(stream.Object(reply)["hookSpecificOutput"])
			text := response.Bounded("additionalContext", 1152)
			var envelope struct {
				Lore     int
				Guidance []struct {
					Lesson  int64
					Version int
					Advice  string
				}
			}
			if response.Text("hookEventName") != name || json.Unmarshal([]byte(text), &envelope) != nil || envelope.Lore != 1 || len(envelope.Guidance) != 1 {
				return nil, errConnection
			}
			v := envelope.Guidance[0]
			if v.Lesson != s.approved.ID || v.Version != s.approved.Revision || v.Advice != journal.LayoutAdvice || strings.Count(text, journal.LayoutAdvice) != 1 {
				return nil, errConnection
			}
			s.block = text
		} else if len(reply) != 0 {
			return nil, errConnection
		}
		s.turn, s.phase = turn, firstRequest
		return reply, nil
	case stop:
		if name != "Stop" || id != s.native || turn != s.turn {
			return nil, errConnection
		}
		s.phase = complete
	default:
		return nil, errConnection
	}
	return nil, nil
}

func (s *session) submitHook(ctx context.Context, raw []byte, turn string) ([]byte, error) {
	if s.launch.Client != "codex-desktop" {
		return s.receiver.Hook(ctx, raw)
	}
	if !s.launch.IsolatedRoot || !s.launch.SyntheticFixture || s.launch.Prompt != task || s.approved.Advice != journal.LayoutAdvice {
		return nil, errConnection
	}
	v := journal.LayoutVersion{ID: s.approved.ID, Revision: s.approved.Revision}
	text, d, err := s.checkout.DesktopLayout(ctx, s.native, turn, condition(), v, s.launch.Policy.Limit)
	if err != nil || text == "" {
		return nil, errConnection
	}
	s.desktopReceipt = d
	return json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "UserPromptSubmit", "additionalContext": text}})
}

func (s *session) request(ctx context.Context, raw []byte) error {
	if err := s.confirm(ctx, raw); err != nil {
		return err
	}
	s.receiver.CloseWindow()
	s.phase = stop
	return nil
}

func (s *session) confirm(ctx context.Context, raw []byte) error {
	if s.phase != firstRequest || s.launch.Client != "claude-code" && !s.codexRequest(raw) {
		return errConnection
	}
	digest, err := observe(raw, s.launch.Client, s.launch.Prompt, s.block, s.launch.Root)
	if err != nil {
		return err
	}
	if s.launch.Client == "codex-desktop" {
		s.desktopOrigin = stream.Object(stream.Object(raw)["client_metadata"]).Text("originator")
	}
	if s.block != "" {
		proof := journal.FirstRequest{Client: s.launch.Client, Native: s.native, Turn: s.turn, Context: s.block, PromptDigest: digest, Number: 1, Copies: 1, BeforeAction: true}
		if s.launch.Client == "codex-desktop" {
			return s.desktopReceipt.Confirm(ctx, proof)
		}
		if err = s.receiver.Confirm(ctx, proof); err != nil {
			return err
		}
	}
	return nil
}

// Verify the recorded attempt before disposing of the scratch registry.
// There must be exactly one receiving session, even for the negative case.
func (s *session) result(ctx context.Context) (int, error) {
	rows, more, err := s.checkout.Recent(ctx)
	if err != nil || more || s.phase != complete {
		return 0, errConnection
	}
	var status *journal.PromptStatus
	for _, row := range rows {
		if row.Repair != nil {
			continue
		}
		if status != nil || row.Source != event.Live(s.launch.Client) || row.Attempt == nil || row.Attempt.Prompt == nil {
			return 0, errConnection
		}
		status = row.Attempt.Prompt
	}
	if status == nil {
		return 0, errConnection
	}
	if s.launch.Prompt == unrelated && s.block == "" && status.State == "empty" && !status.Confirmed && len(status.Lessons) == 0 {
		return 0, nil
	}
	if s.launch.Prompt != task || s.block == "" || status.State != "context" || !status.Confirmed || len(status.Lessons) != 1 {
		return 0, errConnection
	}
	v := status.Lessons[0]
	if !v.Sent || v.ID != s.approved.ID || v.Version != s.approved.Revision {
		return 0, errConnection
	}
	return len(status.Lessons), nil
}
