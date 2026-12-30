package webui

import (
	"bytes"
	"context"
	"time"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
)

// Demo uses only bounded synthetic observations. Never open the registry or
// mix fictional project names with captured sessions.
func Demo(desktop []byte) (App, error) {
	var stop []event.Event
	for line := range bytes.Lines(desktop) {
		e, err := event.Decode(bytes.TrimSpace(line))
		if err != nil {
			return App{}, err
		}
		stop = append(stop, e)
	}
	if len(stop) < 16 {
		return App{}, event.ErrInvalid
	}
	now := time.Now().Truncate(time.Second)
	page := Page{Demo: true}
	add := func(id int64, client, title string, project int, age time.Duration, events []event.Event) {
		rows := make([]event.Entry, len(events))
		for i, e := range events {
			e.Version, e.Seq = 1, int64(i+1)
			if e.Turn == 0 {
				e.Turn = 1
			}
			when := now.Add(-age - time.Duration(len(events)-1-i)*2*time.Second)
			rows[i] = event.Entry{Event: e, ReceivedMS: when.UnixMilli()}
		}
		s := summarize(id, client, rows)
		s.Title = title
		s.Project = &project
		if client == "codex-desktop" {
			s.Values = map[int64]content.Value{}
			for _, row := range rows {
				if v := desktopText[row.Event.Seq]; v != "" {
					s.Values[row.Event.Seq] = content.Filter(v)
				}
			}
		}
		if id == 117 {
			s.Values = map[int64]content.Value{
				1: content.Filter("Check the catalog schema types and report any errors."),
				3: content.Filter("npm run typecheck"), 4: content.Filter("Type check complete."),
				7: content.Filter("The type check finished with no reported errors."),
			}
			v := s.Values[7]
			in, out := uint32(320), uint32(19)
			v.Input, v.Output = &in, &out
			s.Values[7] = v
		}
		page.Sessions = append(page.Sessions, s)
	}
	const desk = "codex-desktop"
	cli := event.CodexCLI().Client
	add(118, desk, "Continue after Stop", 0, time.Minute, stop[:15])
	add(117, cli, "Check schema types", 1, 12*time.Minute, command("ok"))
	add(116, cli, "Refresh catalog fields", 2, 30*time.Minute, command("denied"))
	add(115, desk, "Update a checkout marker", 0, 45*time.Minute, stop)
	add(114, cli, "Rebuild the search index", 2, time.Hour, command("lost"))
	add(113, cli, "Verify package exports", 1, 2*time.Hour, command("ok"))
	add(112, desk, "Wait for a background write", 0, 25*time.Hour, stop[:10])
	add(111, cli, "Run the import check", 2, 27*time.Hour, command("failed"))
	add(103, "claude-code", "Repair the price conversion", 0, 30*time.Hour, []event.Event{
		{Kind: "turn.started"}, {Kind: "call.started", Call: 3, Op: "write", Target: 1},
		{Kind: "call.returned", Call: 3, Owner: 1, Result: "ok"}, {Kind: "turn.completed"},
	})
	page.Sessions[len(page.Sessions)-1].Links = []journal.CheckLink{{Group: 21, Case: 41, Call: 3}}
	return App{recent: func(context.Context) (Page, error) { return page, nil }, examples: demoDrafts()}, nil
}

// The demo text describes the fixture and is never supplied to the live adapter.
var desktopText = map[int64]string{
	1: "Update the checkout marker and check the result.",
	2: "Read the current checkout marker", 3: "Marker not found",
	4: "Write the new checkout marker", 6: "Write submitted. Process still running.",
	7: "Wait for the original write", 8: "Wait interrupted",
	11: "Check whether the marker was written before I stopped the last turn. Don’t repeat the write.",
	12: "Read the checkout marker", 13: "Marker present",
	15: "The marker is present. I checked the file without repeating the write.",
}

func command(result string) []event.Event {
	events := []event.Event{{Kind: "turn.started"}, {Kind: "wrapper.started"}, {Kind: "call.started", Op: "shell", Call: 1}}
	if result == "lost" {
		return append(events, event.Event{Kind: "stream.lost"})
	}
	code := 0
	if result == "failed" {
		code = 1
		result = "error"
	}
	events = append(events, event.Event{Kind: "call.returned", Owner: 1, Call: 1, Result: result})
	if result != "denied" {
		events = append(events, event.Event{Kind: "process.exited", Owner: 1, Call: 1, Exit: &code})
	}
	return append(events, event.Event{Kind: "wrapper.returned"}, event.Event{Kind: "turn.completed"})
}
