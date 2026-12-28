package webui

import (
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/trace"
	"testing"
)

func TestLivePresentation(t *testing.T) {
	var a journal.Attempt
	var s trace.Snapshot
	check := func(want string) {
		t.Helper()
		if label, tone := attemptLabel(&a, s); label != want || tone == "good" {
			t.Fatal(label, tone)
		}
	}
	check("Pending")
	a.Declined = true
	check("Declined")
	a.Declined = false
	s.Turns = []trace.Turn{{ID: 1, Status: "open"}, {ID: 2, Status: "completed"}}
	check("Earlier turn unresolved")
	s.Turns[0].Status = "completed"
	check("Turn ended")
	a.Gap = true
	check("Missing evidence")
	a.Gap = false
	a.Exchanges = []journal.Exchange{{Reply: journal.Message{State: "missing"}}}
	check("Incomplete exchange")
	a.Exchanges[0].Disputed = true
	check("Disputed")
}

func TestDesktopPresentation(t *testing.T) {
	for _, tc := range []struct {
		check journal.DesktopRecovery
		label string
	}{
		{journal.DesktopRecovery{}, "Awaiting check"},
		{journal.DesktopRecovery{Checked: true, StopReported: true}, "No change observed"},
		{journal.DesktopRecovery{Checked: true, Drift: true}, "Drift observed"},
		{journal.DesktopRecovery{Checked: true, Drift: true, Disputed: true}, "Drift disputed"},
	} {
		got, tone := attemptLabel(&journal.Attempt{Desktop: &tc.check}, trace.Snapshot{})
		if got != tc.label || tone == "good" {
			t.Fatal(got, tone)
		}
	}
}
