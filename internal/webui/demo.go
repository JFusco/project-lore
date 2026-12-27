package webui

import (
	"bytes"
	"context"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

// Demo uses only bounded synthetic observations. Never open the registry or
// mix fictional project names with captured sessions.
func Demo(desktop []byte) (Load, error) {
	var stop []event.Event
	for line := range bytes.Lines(desktop) {
		e, err := event.Decode(bytes.TrimSpace(line))
		if err != nil {
			return nil, err
		}
		stop = append(stop, e)
	}
	if len(stop) < 16 {
		return nil, event.ErrInvalid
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
	return func(context.Context) (Page, error) { return page, nil }, nil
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
