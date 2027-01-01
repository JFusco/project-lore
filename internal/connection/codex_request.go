package connection

import "github.com/JFusco/project-lore/internal/stream"

// A matching input array alone can belong to a connection warmup, another
// thread or a delta against an earlier response. Both requests in the local
// exercise must be self-contained and belong to the original root turn.
func (s *session) codexRequest(raw []byte) bool {
	f := stream.Object(raw)
	if f == nil || s.native == "" || s.turn == "" ||
		f["previous_response_id"] != nil || f["conversation"] != nil || f["prompt"] != nil ||
		f["generate"] != nil && string(f["generate"]) != "true" ||
		f["type"] != nil && f.Text("type") != "response.create" {
		return false
	}
	m := stream.Object(f["client_metadata"])
	// Desktop and exec share an app server. Identical task and thread IDs
	// cannot override the client named in an independently observed request.
	origin := m.Text("originator")
	switch s.launch.Client {
	case "codex-desktop":
		if !s.launch.SyntheticFixture || !s.launch.IsolatedRoot || (origin != "Codex" && origin != "Codex Desktop") ||
			(s.desktopOrigin != "" && origin != s.desktopOrigin) {
			return false
		}
		for k := range f {
			switch k {
			case "type", "generate", "model", "stream", "input", "client_metadata", "tools", "instructions", "tool_choice", "parallel_tool_calls", "reasoning", "store", "include", "prompt_cache_key", "text":
			default:
				return false
			}
		}
		if !desktopFields(m, true) {
			return false
		}
	case "codex-cli":
		if m["originator"] != nil && origin != "codex_exec" && origin != "codex_cli_rs" {
			return false
		}
	default:
		return false
	}
	if !s.codexOrigin(m) {
		return false
	}
	// Codex can also encode its turn description as JSON inside a string.
	// Reject conflicting provenance even when the outer IDs are correct.
	const key = "x-codex-turn-metadata"
	if m[key] != nil {
		nested := stream.Object([]byte(m.Bounded(key, 16<<10)))
		if s.launch.Client == "codex-desktop" && !desktopFields(nested, false) {
			return false
		}
		return s.codexOrigin(nested) && (nested["originator"] == nil || origin != "" && nested.Text("originator") == origin)
	}
	return true
}

// No unclassified route or delegation metadata in the Desktop exercise.
func desktopFields(m stream.Fields, outer bool) bool {
	for key := range m {
		switch key {
		case "originator", "session_id", "thread_id", "turn_id", "root_turn_id", "request_kind", "history_initialization":
		case "x-codex-turn-metadata":
			if !outer {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (s *session) codexOrigin(m stream.Fields) bool {
	if m.Bounded("session_id", 256) != s.native || m.Bounded("thread_id", 256) != s.native ||
		m.Bounded("turn_id", 256) != s.turn {
		return false
	}
	if m["request_kind"] != nil && m.Text("request_kind") != "turn" ||
		m["history_initialization"] != nil && m.Text("history_initialization") != "new" ||
		m["root_turn_id"] != nil && m.Bounded("root_turn_id", 256) != s.turn {
		return false
	}
	for _, key := range []string{"x-codex-parent-thread-id", "x-openai-subagent", "parent_turn_id", "parent_thread_id", "forked_from_thread_id", "forked_from_ordinal_exclusive", "subagent_kind"} {
		if m[key] != nil {
			return false
		}
	}
	return true
}
