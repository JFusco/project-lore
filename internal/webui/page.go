package webui

import (
	"context"
	"slices"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/trace"
)

type Page struct {
	Demo     bool                 `json:"demo"`
	More     bool                 `json:"more"`
	Sessions []session            `json:"sessions"`
	History  *journal.SeedHistory `json:"history,omitempty"`
}

type session struct {
	Repair     *journal.RepairDetail   `json:"repair,omitempty"`
	Attempt    *journal.Attempt        `json:"attempt,omitempty"`
	Links      []journal.CheckLink     `json:"checks,omitempty"`
	ID         int64                   `json:"id"`
	ReceivedMS *int64                  `json:"received_ms,omitempty"`
	Client     string                  `json:"client"`
	Title      string                  `json:"title,omitempty"`
	Project    *int                    `json:"project,omitempty"`
	Values     map[int64]content.Value `json:"values,omitempty"`
	Entries    []event.Entry           `json:"entries"`
	Snapshot   trace.Snapshot          `json:"snapshot"`
	Status     string                  `json:"status"`
	Tone       string                  `json:"tone"`
}

func recent(checkout journal.Checkout) Load {
	return func(ctx context.Context) (Page, error) {
		rows, more, err := checkout.Recent(ctx)
		if err != nil {
			return Page{}, err
		}
		p := Page{More: more, Sessions: make([]session, 0, len(rows))}
		history, err := checkout.SeedHistory(ctx)
		if err != nil {
			return Page{}, err
		}
		p.History = &history
		for _, r := range rows {
			s := session{Attempt: r.Attempt, Links: r.Links, ID: r.ID, ReceivedMS: &r.ReceivedMS, Client: r.Source.Client, Entries: r.Entries, Snapshot: trace.Imported(r.Source, r.Entries)}
			if s.Entries == nil {
				s.Entries = []event.Entry{}
			}
			s.Status, s.Tone = label(s.Snapshot)
			if r.Attempt != nil {
				s.Status, s.Tone = attemptLabel(r.Attempt, s.Snapshot)
			}
			if r.Repair != nil {
				s.Repair = r.Repair
				s.Title = "Exact file check"
				if r.Repair.Check == journal.JSONLayout {
					s.Title = "JSON layout check"
				}
				switch r.Repair.Outcome {
				case "verified_recovery":
					s.Status, s.Tone = "Verified recovery", "good"
				case "failure_persisted":
					s.Status, s.Tone = "Failure persisted", "bad"
				case "unchanged":
					s.Status, s.Tone = "Unchanged", "muted"
				case "baseline_failed":
					s.Status, s.Tone = "Baseline failed", "warn"
				default:
					s.Status, s.Tone = "Inconclusive", "muted"
				}
			}
			s.Values = r.Values
			p.Sessions = append(p.Sessions, s)
		}
		return p, nil
	}
}

func summarize(id int64, client string, entries []event.Entry) session {
	if entries == nil {
		entries = []event.Entry{}
	}
	s := session{ID: id, Client: client, Entries: entries, Snapshot: trace.Build(entries)}
	s.Status, s.Tone = label(s.Snapshot)
	return s
}

// A closed turn can contain an unsuccessful or unresolved command.
func label(s trace.Snapshot) (string, string) {
	switch {
	case s.Conflicts > 0:
		return "Disputed", "warn"
	case len(s.Turns) > 0 && s.Turns[len(s.Turns)-1].Status == "interrupted":
		return "Interrupted", "warn"
	case len(s.Turns) > 0 && s.Turns[len(s.Turns)-1].Status == "failed":
		return "Turn failed", "bad"
	case slices.ContainsFunc(s.Calls, func(c trace.Call) bool { return c.ResponseMissingAfterDisconnect }):
		return "Result missing", "warn"
	case s.UnresolvedCalls > 0:
		return "Unresolved", "warn"
	case len(s.Turns) == 0 && s.Gaps > 0:
		return "Missing evidence", "warn"
	case len(s.Turns) == 0:
		return "No events", "muted"
	}
	t := s.Turns[len(s.Turns)-1]
	switch t.Status {
	case "open":
		if s.Disconnects > 0 {
			return "Disconnected", "warn"
		}
		return "Open turn", "info"
	}
	for _, c := range s.Calls {
		if c.Operation == "unsupported" {
			return "Unsupported tool", "warn"
		}
		if c.Check == "failed" || c.Check == "wrong_target" {
			return "Check failed", "bad"
		}
		if c.Exit != nil && *c.Exit != 0 {
			return "Nonzero exit", "warn"
		}
		if c.Response == "denied" {
			return "Denied", "warn"
		}
		if c.Response == "error" {
			return "Tool error", "bad"
		}
	}
	if s.Gaps > 0 {
		return "Evidence gaps", "warn"
	}
	return "Turn complete", "good"
}

// A newer complete turn cannot settle an earlier gap or interrupted wait.
func attemptLabel(a *journal.Attempt, s trace.Snapshot) (string, string) {
	switch {
	case a.Desktop != nil:
		tone := "muted"
		if a.Desktop.Drift {
			tone = "warn"
		}
		return a.Desktop.Status(), tone
	case a.Disputed:
		return "Disputed", "warn"
	case a.Gap || s.Gaps > 0:
		return "Missing evidence", "warn"
	case a.Declined:
		return "Declined", "muted"
	case len(s.Turns) == 0 && s.Conflicts == 0 && s.Gaps == 0:
		return "Pending", "info"
	case slices.ContainsFunc(a.Exchanges, func(x journal.Exchange) bool { return x.Disputed }):
		return "Disputed", "warn"
	}
	status, tone := label(s)
	if tone == "good" {
		for _, turn := range s.Turns {
			if turn.Status != "completed" {
				return "Earlier turn unresolved", "warn"
			}
		}
		for _, x := range a.Exchanges {
			if x.Request.State == "missing" || x.Reply.State == "missing" {
				return "Incomplete exchange", "warn"
			}
		}
		return "Turn ended", "muted"
	}
	return status, tone
}
