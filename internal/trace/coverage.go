package trace

import "github.com/JFusco/project-lore/internal/event"

// Coverage reports one imported session. Counts never imply a verified effect.
// A zero is meaningful only for a supported operation in a complete trace.
type Coverage struct {
	Operation string `json:"operation"`
	State     string `json:"state"`
	Calls     *int   `json:"calls,omitempty"`
}

func Imported(src event.Source, entries []event.Entry) Snapshot {
	s := Build(entries)
	if !src.IsStream() {
		return s
	}
	complete := len(s.Turns) == 1 && (s.Turns[0].Status == "completed" || s.Turns[0].Status == "failed")
	clean := s.Gaps == 0 && s.Conflicts == 0
	for _, c := range s.Calls {
		if c.Operation == "unsupported" {
			clean = false
		}
	}
	for _, op := range []string{"shell", "read", "write", "search", "mcp", "agent"} {
		item := Coverage{Operation: op, State: "unknown"}
		switch {
		case src == event.CodexCLI() && op != "shell":
			item.State = "unsupported"
		case !complete && clean:
			item.State = "pending"
		case complete && clean:
			item.State = "measured"
		}
		n := 0
		for _, c := range s.Calls {
			if c.Operation != op {
				continue
			}
			n++
			if c.Disputed {
				item.State = "unknown"
				break
			}
			if c.ResponseMissingAfterDisconnect || (complete && c.Response == "unknown") {
				item.State = "missing"
			}
		}
		if item.State == "measured" {
			item.Calls = &n
		}
		s.Coverage = append(s.Coverage, item)
	}
	return s
}
