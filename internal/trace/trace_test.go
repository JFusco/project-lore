package trace

import (
	"testing"

	"github.com/JFusco/project-lore/internal/event"
)

var (
	start    = event.Event{Turn: 1, Kind: "turn.started"}
	call     = event.Event{Turn: 1, Kind: "call.started", Call: 1, Op: "search", Target: 1}
	returned = event.Event{Turn: 1, Owner: 1, Call: 1, Kind: "call.returned", Result: "ok"}
	verified = event.Event{Turn: 1, Owner: 1, Call: 1, Kind: "check.finished", Result: "passed", Target: 1}
)

func exit(n int) event.Event {
	return event.Event{Turn: 1, Kind: "process.exited", Owner: 1, Call: 1, Exit: &n}
}

func project(es ...event.Event) Snapshot {
	return Build(journalEntries(es...))
}

func journalEntries(es ...event.Event) []event.Entry {
	rows := make([]event.Entry, len(es))
	for i, e := range es {
		e.Seq = int64(i + 1)
		rows[i] = event.Entry{Event: e}
	}
	return rows
}

func TestNonmatchAndWrongTarget(t *testing.T) {
	match := verified
	match.Target = 2
	for _, tc := range []struct {
		name  string
		n     int
		check event.Event
		want  string
	}{
		{"wrong file", 0, match, "wrong_target"},
		{"expected miss", 1, verified, "passed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := project(start, call, returned, exit(tc.n), tc.check)
			c := s.Calls[0]
			if c.Check != tc.want || c.Exit == nil || *c.Exit != tc.n || s.Conflicts != 0 {
				t.Fatal(s)
			}
		})
	}
}

func TestInterruptAndDisconnectDoNotManufactureExits(t *testing.T) {
	for _, tc := range []struct {
		kind, status      string
		gaps, disconnects int
	}{
		{"turn.interrupted", "interrupted", 0, 0},
		{"stream.lost", "open", 1, 1},
		{"turn.completed", "completed", 0, 0},
	} {
		s := project(start, call, event.Event{Kind: "wrapper.returned", Turn: 1}, event.Event{Kind: "hook.started", Turn: 1}, event.Event{Kind: "hook.returned", Turn: 1}, event.Event{Kind: tc.kind, Turn: 1})
		if len(s.Calls) != 1 || s.Calls[0].Exit != nil || s.Calls[0].Response != "unknown" || s.UnresolvedCalls != 1 || s.Gaps != tc.gaps || s.Disconnects != tc.disconnects || s.Turns[0].Status != tc.status {
			t.Fatal(s)
		}
	}
	s := project(event.Event{Kind: "stream.lost", Turn: 1})
	if s.Disconnects != 1 || s.Gaps != 1 || len(s.Turns) != 0 {
		t.Fatal(s)
	}
}

func TestLaterEvidenceNeedsMatchingScope(t *testing.T) {
	second := call
	second.Turn = 2
	late := verified
	late.Turn = 2
	s := project(start, call, event.Event{Kind: "turn.interrupted", Turn: 1}, event.Event{Kind: "turn.started", Turn: 2}, second, late)
	if s.Calls[0].Check != "passed" || s.Calls[0].Exit != nil || s.Calls[1].Check != "unknown" || s.Turns[0].Status != "interrupted" {
		t.Fatal(s)
	}
	s = project(start, returned)
	if len(s.Calls) != 0 || s.Gaps != 1 {
		t.Fatal(s)
	}
	s = project(start, returned, call)
	if s.Calls[0].Response != "ok" || s.Gaps != 0 {
		t.Fatal(s)
	}
}

func TestContradictionsStayVisible(t *testing.T) {
	failed := verified
	failed.Result = "failed"
	s := project(start, call, exit(0), exit(1), exit(0), verified, failed, verified)
	if !s.Calls[0].Disputed || s.Calls[0].Exit != nil || s.Calls[0].Check != "conflict" || s.Conflicts != 1 || s.UnresolvedCalls != 1 {
		t.Fatal(s)
	}
	s = project(start, call, call, returned)
	if !s.Calls[0].Disputed || s.Calls[0].Response != "unknown" {
		t.Fatal(s)
	}
	denied := returned
	denied.Result = "denied"
	s = project(start, call, denied, verified)
	if !s.Calls[0].Disputed {
		t.Fatal(s)
	}
}

func TestUnknownWriteEffect(t *testing.T) {
	write := call
	write.Op = "write"
	prefix := []event.Event{start, write, returned, exit(0)}
	s := project(prefix...)
	if s.UnresolvedCalls != 1 || s.Calls[0].Check != "unknown" {
		t.Fatal(s)
	}
	wrongTarget := verified
	wrongTarget.Target = 2
	for _, tc := range []struct {
		check      event.Event
		verdict    string
		unresolved int
	}{
		{verified, "passed", 0},
		{wrongTarget, "wrong_target", 1},
	} {
		t.Run(tc.verdict, func(t *testing.T) {
			s := project(append(prefix, tc.check)...)
			if s.UnresolvedCalls != tc.unresolved || s.Calls[0].Check != tc.verdict {
				t.Fatal(s)
			}
		})
	}
}

func TestJournalDisputesKeepCallsUnresolved(t *testing.T) {
	write := call
	write.Op = "write"
	finished := []event.Event{start, write, returned, verified, exit(0)}
	second := event.Event{Kind: "turn.started", Turn: 2}
	late := verified
	late.Turn, late.Result = 2, "failed"
	for _, tc := range []struct {
		name            string
		events          []event.Event
		conflicted      int
		response, check string
	}{
		{"call start", finished, 1, "unknown", "unknown"},
		{"process exit", finished, 4, "ok", "passed"},
		{"late check", []event.Event{start, write, returned, verified, second, late}, 5, "ok", "passed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := journalEntries(tc.events...)
			rows[tc.conflicted].Conflicted = true
			s := Build(rows)
			if len(s.Calls) != 1 || s.UnresolvedCalls != 1 || s.Conflicts != 1 {
				t.Fatal(s)
			}
			c := s.Calls[0]
			if c.Turn != write.Turn || c.ID != write.Call || !c.Disputed || c.Exit != nil ||
				c.Process != "unknown" || c.Response != tc.response || c.Check != tc.check {
				t.Fatal(c)
			}
		})
	}
}

func TestContradictoryTurnsStayDisputed(t *testing.T) {
	completed := event.Event{Kind: "turn.completed", Turn: 1}
	interrupted := event.Event{Kind: "turn.interrupted", Turn: 1}
	for _, other := range []event.Event{start, interrupted} {
		s := project(start, other, completed, completed)
		if len(s.Turns) != 1 || s.Turns[0].Status != "conflict" || s.Conflicts != 1 {
			t.Fatal(s)
		}
	}
	otherStart := event.Event{Kind: "turn.started", Turn: 2}
	otherCompleted := event.Event{Kind: "turn.completed", Turn: 2}
	for i := range 2 {
		rows := journalEntries(start, completed, completed, otherStart, otherCompleted)
		rows[i+1].Event.Kind = interrupted.Kind
		rows[i+1].Conflicted = true
		s := Build(rows)
		if len(s.Turns) != 2 || s.Turns[0] != (Turn{1, "conflict"}) ||
			s.Turns[1] != (Turn{2, "completed"}) || s.Conflicts != 1 {
			t.Fatal(s)
		}
	}
}

func TestDisputedTurnStartNeedsIndependentStart(t *testing.T) {
	interrupted := event.Event{Turn: 1, Kind: "turn.interrupted"}
	rows := journalEntries(start, interrupted)
	rows[0].Conflicted = true
	s := Build(rows)
	if len(s.Turns) != 0 || s.Conflicts != 1 || s.Gaps != 1 {
		t.Fatal(s)
	}
	late := returned
	late.Turn = 2
	rows = journalEntries(start, call, interrupted, event.Event{Turn: 2, Kind: "turn.started"}, late)
	rows[0].Conflicted = true
	s = Build(rows)
	if len(s.Turns) != 1 || s.Turns[0].ID != 2 || s.Conflicts != 1 || s.Gaps != 3 || len(s.Calls) != 1 || s.Calls[0].Response != "unknown" || s.UnresolvedCalls != 1 {
		t.Fatal(s)
	}
	rows = append(rows, event.Entry{Event: start})
	s = Build(rows)
	if len(s.Turns) != 2 || s.Turns[1] != (Turn{1, "interrupted"}) || s.Conflicts != 1 || s.Gaps != 0 || s.Calls[0].Response != "ok" {
		t.Fatal(s)
	}
}

func TestReturnIssues(t *testing.T) {
	second := event.Event{Kind: "turn.started", Turn: 2}
	late := returned
	late.Turn = 2
	reused := call
	reused.Turn = 2
	rows := journalEntries(start, second, reused, late)
	s := Build(rows)
	if len(s.ReturnIssues) != 1 || s.ReturnIssues[0] != (ReturnIssue{4, 2, 1, 1, "missing_start"}) ||
		s.Gaps != 1 || len(s.Calls) != 1 || s.Calls[0].Response != "unknown" {
		t.Fatal(s)
	}
	rows = journalEntries(start, second, reused, late, call)
	s = Build(rows)
	if len(s.ReturnIssues) != 1 || s.ReturnIssues[0] != (ReturnIssue{4, 2, 1, 1, "start_received_later"}) ||
		s.Gaps != 0 || s.Calls[1].Response != "ok" || s.Calls[1].Process != "unknown" || s.Calls[0].Response != "unknown" {
		t.Fatal(s)
	}
	if s := project(start, call, second, late); len(s.ReturnIssues) != 0 {
		t.Fatal("ordinary late return flagged", s)
	}
	for pos, reason := range map[int]string{0: "missing_turn", 1: "missing_turn", 3: "disputed_return", 4: "disputed_start"} {
		bad := append([]event.Entry(nil), rows...)
		bad[pos].Conflicted = true
		s := Build(bad)
		if len(s.ReturnIssues) != 1 || s.ReturnIssues[0].Reason != reason || s.Calls[1].Response != "unknown" || s.Conflicts != 1 {
			t.Fatal(pos, s)
		}
	}
}
