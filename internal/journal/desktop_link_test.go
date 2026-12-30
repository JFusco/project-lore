package journal

import (
	"errors"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func TestDesktopBinding(t *testing.T) {
	ctx := t.Context()
	root, store := desktopRoot(t), dir(t)
	r := registry(t, store)
	c, err := r.Enroll(ctx, root, Options{Capture: true, Conversations: true})
	must(t, err)
	key, err := c.ArmDesktopLink(ctx)
	must(t, err)
	start := DesktopSignal{Native: "private-chat", Start: "startup"}
	request := DesktopSignal{Native: start.Native, Callback: Callback{Turn: "private-original", Kind: "turn.started", Text: DesktopRequest}}
	done := make(chan error, 1)
	go func() { done <- c.RecordDesktop(ctx, key, request) }()
	time.Sleep(75 * time.Millisecond)
	must(t, c.RecordDesktop(ctx, key, start))
	must(t, <-done)
	before, err := c.DesktopStatus(ctx, false)
	must(t, err)
	if !before.Bound || before.Trace.Cursor != 1 {
		t.Fatal(before)
	}
	if _, err := c.Resume(ctx, event.Live("codex-desktop"), before.Session); err == nil {
		t.Fatal("another writer by alias")
	}
	if _, err := c.DesktopBinding(ctx, root+"-copy", 0); err == nil {
		t.Fatal("copied project")
	}
	must(t, r.Close())
	r = registry(t, store)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	again, err := c.ArmDesktopLink(ctx)
	must(t, err)
	if again != key {
		t.Fatal("replaced binding")
	}
	must(t, c.RecordDesktop(ctx, key, DesktopSignal{Native: start.Native, Start: "resume"}))
	after, err := c.DesktopStatus(ctx, false)
	must(t, err)
	rows, more, err := c.Recent(ctx)
	must(t, err)
	if !after.Resumed || after.Session != before.Session || after.Task != before.Task || more || len(rows) != 1 || len(rows[0].Attempt.Exchanges) != 1 || rows[0].Attempt.Task != before.Task {
		t.Fatal("lost link")
	}
	x := rows[0].Attempt.Exchanges[0]
	if x.Origin != "unknown" || x.Request.Value == nil || x.Request.Value.Text != DesktopRequest || x.Reply.State != "missing" {
		t.Fatal("unverified provenance or reply")
	}
	early := DesktopSignal{Native: start.Native, Callback: Callback{Turn: "second", Kind: "turn.started", Text: DesktopContinue}}
	if !errors.Is(c.RecordDesktop(ctx, key, early), ErrDenied) {
		t.Fatal("early Continue")
	}
	sealed, err := c.DesktopStatus(ctx, false)
	must(t, err)
	if !sealed.Closed || sealed.Continued || sealed.Trace.Cursor != 1 {
		t.Fatal("early Continue left a replay window")
	}
	must(t, r.Forget(ctx, root))
	var n int
	must(t, r.j.db.QueryRowContext(ctx, "SELECT count(*) FROM desktop_links").Scan(&n))
	if n != 0 {
		t.Fatal("forgotten link retained")
	}
	c, err = r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	replacement, err := c.ArmDesktopLink(ctx)
	must(t, err)
	if replacement == key || !errors.Is(c.RecordDesktop(ctx, key, start), ErrDenied) {
		t.Fatal("reused binding")
	}
	must(t, c.RecordDesktop(ctx, replacement, start))
	other := request
	other.Text = "unrelated"
	if !errors.Is(c.RecordDesktop(ctx, replacement, other), ErrDenied) || !errors.Is(c.RecordDesktop(ctx, replacement, request), ErrDenied) {
		t.Fatal("adopted unrelated first turn")
	}
	d, err := c.DesktopStatus(ctx, false)
	must(t, err)
	if d.Bound || !d.Closed || d.Trace.Cursor != 0 {
		t.Fatal("retained unrelated content")
	}
}

func TestDesktopLinkRequiresPilot(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	for _, options := range []Options{
		{Capture: true, Handoff: true},
		{Capture: true, Injection: true},
		{Capture: true, Text: true},
	} {
		c, err := r.Enroll(ctx, desktopRoot(t), options)
		must(t, err)
		if _, err := c.ArmDesktopLink(ctx); !errors.Is(err, ErrDenied) {
			t.Fatal("combined grant")
		}
	}
	c, err := r.Enroll(ctx, desktopRoot(t), Options{Capture: true})
	must(t, err)
	_, _, err = c.ArmDesktop(ctx)
	must(t, err)
	if _, err := c.ArmDesktopLink(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("converted manual probe")
	}
}

func TestDesktopLinkRetention(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, desktopRoot(t), Options{Capture: true})
	must(t, err)
	key, err := c.ArmDesktopLink(ctx)
	must(t, err)

	// A reservation alone consumes 128 bytes even with no observations.
	r.limit = 127
	other, err := r.Enroll(ctx, desktopRoot(t), Options{Capture: true})
	must(t, err)
	if _, err := other.ArmDesktopLink(ctx); !errors.Is(err, ErrExpired) {
		t.Fatalf("arming over budget: %v", err)
	}

	var sessions, links, probes int
	must(t, r.j.db.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM sessions),
		(SELECT count(*) FROM desktop_links),
		(SELECT count(*) FROM desktop_probes)`).Scan(&sessions, &links, &probes))
	if sessions != 0 || links != 0 || probes != 0 {
		t.Fatalf("retained %d sessions, %d links and %d probes", sessions, links, probes)
	}
	if err := c.RecordDesktop(ctx, key, DesktopSignal{Native: "private-chat", Start: "startup"}); !errors.Is(err, ErrDenied) {
		t.Fatalf("retired binding: %v", err)
	}
}

func TestDesktopStopReportWithoutToolStart(t *testing.T) {
	ctx := t.Context()
	root, store := desktopRoot(t), dir(t)
	r := registry(t, store)
	c, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	key, err := c.ArmDesktopLink(ctx)
	must(t, err)
	const chat = "private-chat"
	must(t, c.RecordDesktop(ctx, key, DesktopSignal{Native: chat, Start: "startup"}))
	if _, err := c.DesktopStatus(ctx, true); !errors.Is(err, ErrDenied) {
		t.Fatalf("Stop report before binding: %v", err)
	}
	must(t, c.RecordDesktop(ctx, key, DesktopSignal{Native: chat, Callback: Callback{Turn: "first", Kind: "turn.started", Text: DesktopRequest}}))
	must(t, c.RecordDesktop(ctx, key, DesktopSignal{Native: chat, Callback: Callback{Turn: "first", Kind: "turn.interrupted"}}))
	report, err := c.DesktopStatus(ctx, true)
	must(t, err)
	if !report.StopReported || report.Starts != 0 || report.Interruptions != 1 || len(report.Trace.Calls) != 0 {
		t.Fatal(report)
	}

	must(t, r.Close())
	r = registry(t, store)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	must(t, c.RecordDesktop(ctx, key, DesktopSignal{Native: chat, Callback: Callback{Turn: "second", Kind: "turn.started", Text: DesktopContinue}}))
	reopened, err := c.DesktopStatus(ctx, false)
	must(t, err)
	if !reopened.StopReported || !reopened.Continued || reopened.Starts != 0 || len(reopened.Trace.Calls) != 0 {
		t.Fatal(reopened)
	}
}
