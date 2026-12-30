// Package trace derives evidence without performing actions or assigning credit.
package trace

import "github.com/JFusco/project-lore/internal/event"

type Turn struct {
	ID     int64  `json:"turn"`
	Status string `json:"status"`
}

type Call struct {
	Turn      int64  `json:"turn"`
	ID        int64  `json:"call"`
	Operation string `json:"operation"`
	Agent     int64  `json:"agent,omitempty"`
	Target    int64  `json:"target,omitempty"`
	WaitFor   int64  `json:"wait_for,omitempty"`
	Response  string `json:"tool_response"`
	Process   string `json:"process"`
	Exit      *int   `json:"exit,omitempty"`
	ExitedOn  int64  `json:"exited_on_turn,omitempty"`
	HasWait   bool   `json:"has_wait,omitempty"`
	Check     string `json:"effect_check"`
	CheckedOn int64  `json:"checked_on_turn,omitempty"`
	Disputed  bool   `json:"disputed"`
	// An undisputed disconnect followed this start and the response is unknown.
	ResponseMissingAfterDisconnect bool `json:"-"`
	startSeq                       int64
}

// ReturnIssue describes receipt order and identity only. It never supplies
// an outcome, a new call, or the time at which a tool ran.
type ReturnIssue struct {
	Seq    int64  `json:"seq"`
	Turn   int64  `json:"turn"`
	Owner  int64  `json:"owner"`
	Call   int64  `json:"call"`
	Reason string `json:"reason"`
}

type Snapshot struct {
	ReturnIssues    []ReturnIssue `json:"return_issues,omitempty"`
	Coverage        []Coverage    `json:"coverage,omitempty"`
	Cursor          int64         `json:"cursor"`
	Turns           []Turn        `json:"turns"`
	Calls           []Call        `json:"calls"`
	Disconnects     int           `json:"disconnects"`
	Gaps            int           `json:"gaps"`
	Conflicts       int           `json:"conflicts"`
	UnresolvedCalls int           `json:"unresolved_calls"`
}

type key struct{ turn, id int64 }

// Build takes a single scope in receipt order. Find starts before linking
// outcomes so late or reordered delivery never requires a guessed join.
func Build(entries []event.Entry) Snapshot {
	s := Snapshot{Turns: []Turn{}, Calls: []Call{}}
	turns := map[int64]int{}
	calls := map[key]int{}
	ambiguous := map[key]bool{}
	denied := map[int]bool{}
	var lastDisconnect int64
	for _, r := range entries {
		e := r.Event
		s.Cursor = e.Seq
		if r.Conflicted {
			s.Conflicts++
			if e.Kind != "call.started" {
				continue
			}
		}
		switch e.Kind {
		case "turn.started":
			if i, ok := turns[e.Turn]; ok {
				s.Turns[i].Status = "conflict"
				s.Conflicts++
				continue
			}
			turns[e.Turn] = len(s.Turns)
			s.Turns = append(s.Turns, Turn{e.Turn, "open"})
		case "call.started":
			ref := key{e.Turn, e.Call}
			if i, ok := calls[ref]; ok {
				// Distinct positions reusing a call alias could be retries.
				s.Calls[i].Disputed = true
				ambiguous[ref] = true
				if !r.Conflicted {
					s.Conflicts++
				}
				continue
			}
			if r.Conflicted {
				ambiguous[ref] = true
			}
			calls[ref] = len(s.Calls)
			s.Calls = append(s.Calls, Call{
				Turn: e.Turn, ID: e.Call, Operation: e.Op, Agent: e.Agent, Target: e.Target, WaitFor: e.WaitFor,
				Response: "unknown", Process: "unknown", Check: "unknown", Disputed: r.Conflicted, startSeq: e.Seq,
			})
		}
	}
	for _, r := range entries {
		e := r.Event
		if e.Kind == "call.returned" {
			ref := key{e.Owner, e.Call}
			ci, found := calls[ref]
			_, hasOwner := turns[e.Owner]
			_, observed := turns[e.Turn]
			var reason string
			switch {
			case r.Conflicted:
				reason = "disputed_return"
			case !hasOwner || !observed:
				reason = "missing_turn"
			case !found:
				reason = "missing_start"
			case ambiguous[ref]:
				reason = "disputed_start"
			case s.Calls[ci].startSeq > e.Seq:
				reason = "start_received_later"
			}
			if reason != "" {
				s.ReturnIssues = append(s.ReturnIssues, ReturnIssue{e.Seq, e.Turn, e.Owner, e.Call, reason})
			}
		}
		if r.Conflicted {
			// Use the stored identities to flag uncertainty. Ignore disputed outcomes.
			switch e.Kind {
			case "turn.interrupted", "turn.completed", "turn.failed":
				if ti, ok := turns[e.Turn]; ok {
					s.Turns[ti].Status = "conflict"
				}
			case "call.returned", "permission.denied", "process.running", "process.exited", "check.finished":
				if ci, ok := calls[key{e.Owner, e.Call}]; ok {
					s.Calls[ci].Disputed = true
				}
			}
			continue
		}
		if e.Kind == "stream.lost" || e.Kind == "stream.error" {
			lastDisconnect = e.Seq
			s.Disconnects++
			s.Gaps++
			continue
		}
		ti, ok := turns[e.Turn]
		if !ok {
			s.Gaps++
			continue
		}
		switch e.Kind {
		case "turn.interrupted", "turn.completed", "turn.failed":
			t := &s.Turns[ti]
			status := e.Kind[len("turn."):]
			if t.Status == "open" {
				t.Status = status
			} else if t.Status != status && t.Status != "conflict" {
				t.Status = "conflict"
				s.Conflicts++
			}
		case "gap":
			s.Gaps++
		case "call.returned", "permission.denied", "process.running", "process.exited", "check.finished":
			ci, found := calls[key{e.Owner, e.Call}]
			_, hasOwner := turns[e.Owner]
			if !found || !hasOwner {
				s.Gaps++
				continue
			}
			c := &s.Calls[ci]
			if ambiguous[key{e.Owner, e.Call}] {
				continue
			}
			wasDisputed := c.Disputed
			switch e.Kind {
			case "permission.denied":
				denied[ci] = true
			case "call.returned":
				if c.Response != "unknown" && c.Response != e.Result {
					c.Response = "conflict"
					c.Disputed = true
				} else {
					c.Response = e.Result
				}
			case "process.running":
				if c.Exit == nil && c.Process != "conflict" {
					c.Process = "last_seen_running"
				}
			case "process.exited":
				if c.Process == "conflict" || (c.Exit != nil && *c.Exit != *e.Exit) {
					c.Disputed = true
					c.Process = "conflict"
					c.Exit = nil
					c.ExitedOn = 0
				} else if c.Exit == nil {
					c.ExitedOn = e.Turn
					c.Exit = e.Exit
					c.Process = "exited"
				}
			case "check.finished":
				verdict := e.Result
				if c.Target != e.Target {
					verdict = "wrong_target"
				}
				if c.Check != "unknown" && c.Check != verdict {
					c.Check = "conflict"
					c.Disputed = true
				} else {
					c.Check = verdict
					c.CheckedOn = e.Turn
				}
			}
			if c.Disputed && !wasDisputed {
				s.Conflicts++
			}
		}
	}
	// Link waits before counting unresolved calls. The original action
	// normally appears first, and a missing liveness sample cannot settle it.
	for i := range s.Calls {
		wait := &s.Calls[i]
		if wait.WaitFor == 0 || ambiguous[key{wait.Turn, wait.ID}] {
			continue
		}
		ref := key{wait.Turn, wait.WaitFor}
		idx, found := calls[ref]
		if !found || s.Calls[idx].Target != wait.Target || s.Calls[idx].Operation == "wait" || ambiguous[ref] {
			s.Gaps++
			wait.Disputed = true
			continue
		}
		s.Calls[idx].HasWait = true
	}
	for i := range s.Calls {
		c := &s.Calls[i]
		// A separate permission receipt can explain a generic tool error.
		// Keep contradictory responses disputed, regardless of receipt order.
		if denied[i] {
			switch c.Response {
			case "unknown", "denied", "error":
				c.Response = "denied"
			default:
				if !c.Disputed {
					s.Conflicts++
				}
				c.Disputed = true
				c.Response = "conflict"
			}
		}
		if c.Response == "denied" && (c.Process != "unknown" || c.Check == "passed") && !c.Disputed {
			c.Disputed = true
			s.Conflicts++
		}
		c.ResponseMissingAfterDisconnect = !c.Disputed && c.Response == "unknown" && lastDisconnect > c.startSeq
		// A terminal interrupt on a wait settles only the wait. For a write,
		// missing effect evidence remains unresolved even after a clean exit.
		missingEffect := c.Operation == "write" && c.Response != "denied" && (c.Check == "unknown" || c.Check == "wrong_target")
		missingExit := (c.Operation == "shell" || c.HasWait) && c.Response != "denied" && c.Exit == nil
		if c.Disputed || c.Response == "unknown" || missingExit || missingEffect || c.Process == "last_seen_running" {
			s.UnresolvedCalls++
		}
	}
	return s
}
