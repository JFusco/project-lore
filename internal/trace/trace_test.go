package trace

import (
	"testing"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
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
	var rows []journal.Entry
	for i, e := range es {
		e.Seq = int64(i + 1)
		rows = append(rows, journal.Entry{Event: e})
	}
	return Build(rows)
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
		kind, status string
		gaps         int
	}{
		{"turn.interrupted", "interrupted", 0}, {"stream.lost", "open", 1}, {"turn.completed", "completed", 0},
	} {
		s := project(start, call, event.Event{Kind: "wrapper.returned", Turn: 1}, event.Event{Kind: "hook.started", Turn: 1}, event.Event{Kind: "hook.returned", Turn: 1}, event.Event{Kind: tc.kind, Turn: 1})
		if len(s.Calls) != 1 || s.Calls[0].Exit != nil || s.Calls[0].Response != "unknown" || s.UnresolvedCalls != 1 || s.Gaps != tc.gaps || s.Turns[0].Status != tc.status {
			t.Fatal(s)
		}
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
	s := project(start, write, returned, exit(0))
	if s.UnresolvedCalls != 1 || s.Calls[0].Check != "unknown" {
		t.Fatal(s)
	}
}

func TestContradictoryTurnsStayDisputed(t *testing.T) {
	completed := event.Event{Kind: "turn.completed", Turn: 1}
	for _, other := range []event.Event{start, {Kind: "turn.interrupted", Turn: 1}} {
		s := project(start, other, completed, completed)
		if len(s.Turns) != 1 || s.Turns[0].Status != "conflict" || s.Conflicts != 1 {
			t.Fatal(s)
		}
	}
}
