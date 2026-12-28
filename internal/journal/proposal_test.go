package journal

import (
	"errors"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

func TestProposalFollowsRetainedSessions(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	now := time.Now()
	r.now = func() time.Time { return now }
	c, err := r.Approve(ctx, fixtureRepo(t))
	must(t, err)
	add := func(thread string) Session {
		s, err := c.OpenStream(ctx, event.CodexCLI(), thread)
		must(t, err)
		_, _, err = s.RecordStream(ctx, event.Event{Version: 1, Seq: 1, Turn: 1, Kind: "turn.started"}, Reference{}, 0, content.Value{})
		must(t, err)
		return s
	}
	submit := func(s Session) (Draft, error) {
		return c.Submit(ctx, s.ID(), "decision", "Use UTC for storage.", "Localize on display.")
	}
	first := add("one")
	d, err := submit(first)
	must(t, err)
	now = now.Add(time.Hour)
	second := add("two")
	next, err := submit(second)
	must(t, err)
	if d.ID != next.ID || len(next.Cases) != 2 {
		t.Fatal(next)
	}
	now = now.Add(30*24*time.Hour - time.Hour)
	rows, err := c.Drafts(ctx, d.ID, false)
	must(t, err)
	if len(rows) != 1 || len(rows[0].Cases) != 1 || rows[0].Cases[0].Session != second.ID() {
		t.Fatal(rows)
	}
	must(t, second.Forget(ctx))
	if _, err := c.Drafts(ctx, d.ID, false); !errors.Is(err, ErrDenied) {
		t.Fatal("forgotten proposal remained readable", err)
	}
	third := add("three")
	r.limit = int64(len(`{"v":1,"seq":1,"turn":1,"kind":"turn.started"}`) + 1)
	if _, err := submit(third); !errors.Is(err, ErrExpired) {
		t.Fatal("proposal text did not count towards retention", err)
	}
	rows, err = c.Drafts(ctx, 0, true)
	must(t, err)
	if len(rows) != 0 {
		t.Fatal("orphaned proposal after eviction")
	}
}
