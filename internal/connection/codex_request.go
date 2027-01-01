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
	if !s.codexOrigin(m) {
		return false
	}
	// Codex can also encode its turn description as JSON inside a string.
	// Reject conflicting provenance even when the outer IDs are correct.
	const key = "x-codex-turn-metadata"
	if m[key] != nil {
		return s.codexOrigin(stream.Object([]byte(m.Bounded(key, 16<<10))))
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
