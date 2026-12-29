package journal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func prepared(t *testing.T) (Checkout, Session, Launch, string) {
	t.Helper()
	return preparedAt(t, dir(t))
}

func preparedAt(t *testing.T, path string) (Checkout, Session, Launch, string) {
	t.Helper()
	ctx := t.Context()
	c, s := handoffFixture(t, path, "turn.completed")
	h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
	must(t, err)
	l := Launch{Task: h.Task, Generation: h.Generation, Client: "claude-code"}
	token, err := c.PrepareHandoff(ctx, l)
	must(t, err)
	return c, s, l, token
}

func TestHandoffDecisions(t *testing.T) {
	ctx := t.Context()
	for _, accept := range []bool{true, false} {
		c, sender, l, token := prepared(t)
		if _, err := c.PrepareHandoff(ctx, l); err == nil {
			t.Fatal("duplicated launch")
		}
		if _, err := c.DecideHandoff(ctx, l, true); err == nil {
			t.Fatal("continued before offer")
		}
		offer := func(session string, start bool) string {
			msg, err := c.Deliver(ctx, l.Client, token, session, start)
			must(t, err)
			return msg
		}
		if msg := offer("receiver", true); !strings.Contains(msg, "reported failures 2") || len(msg) > 700 {
			t.Fatal(msg)
		}
		if offer("receiver", true) != "" || offer("receiver", false) != "" {
			t.Fatal("duplicate offer")
		}
		if msg, err := c.Deliver(ctx, l.Client, token, "other", true); err == nil || msg != "" {
			t.Fatal("wrong root")
		}
		child, err := c.DecideHandoff(ctx, l, accept)
		must(t, err)
		if _, err = c.DecideHandoff(ctx, l, true); err == nil {
			t.Fatal("decision replay")
		}
		if offer("receiver", false) != "" {
			t.Fatal("reoffered")
		}
		if accept {
			current, err := c.OpenCallback(ctx, event.Live(l.Client), "receiver", true)
			must(t, err)
			attempt := history(t, c, current).Attempt
			if current.ID() != child.ID() || attempt.Task != l.Task || attempt.Parent != history(t, c, sender).Attempt.ID || attempt.Disputed {
				t.Fatal("startup replay changed the accepted attempt", attempt)
			}
			must(t, current.RecordCallback(ctx, Callback{Turn: "b", Kind: "turn.started"}))
			must(t, current.RecordCallback(ctx, Callback{Turn: "b", Kind: "turn.completed"}))
			next, err := c.SaveHandoff(ctx, current.ID(), l.Generation, repair, true)
			must(t, err)
			if next.Task != l.Task || next.Generation != 2 || next.Source != l.Client || next.State != "offer" {
				t.Fatal(next)
			}
			reverse := Launch{Task: next.Task, Generation: next.Generation, Client: l.Client}
			if binding, err := c.PrepareHandoff(ctx, reverse); !errors.Is(err, ErrDenied) || binding != "" {
				t.Fatal("same-client preparation", err)
			}
			reverse.Client = "codex-cli"
			binding, err := c.PrepareHandoff(ctx, reverse)
			must(t, err)
			if msg, err := c.Deliver(ctx, reverse.Client, binding, "sender", true); !errors.Is(err, ErrDenied) || msg != "" {
				t.Fatal("another attempt claimed the offer", msg, err)
			}
			msg, err := c.Deliver(ctx, reverse.Client, binding, "return-receiver", true)
			must(t, err)
			if !strings.Contains(msg, "generation 2") || !strings.Contains(msg, l.Client) || !strings.Contains(msg, "status offer") {
				t.Fatal(msg)
			}
			msg, err = c.Deliver(ctx, reverse.Client, binding, "return-receiver", false)
			must(t, err)
			if msg != "" {
				t.Fatal("repeated return offer")
			}
			returned, err := c.DecideHandoff(ctx, reverse, true)
			must(t, err)
			notice := offer("receiver", false)
			if !strings.Contains(notice, "recovery") || strings.Contains(notice, repair.Focus) || strings.Contains(notice, repair.Goal) || offer("receiver", false) != "" {
				t.Fatal("stale accepted receiver", notice)
			}
			resumed, err := c.OpenCallback(ctx, event.Live(reverse.Client), "return-receiver", false)
			must(t, err)
			if resumed.ID() != returned.ID() || history(t, c, resumed).Attempt.Task != l.Task {
				t.Fatal("return receiver lost its task binding")
			}
			if _, err := returned.Receive(ctx, event.Live(l.Client), "hook:receiver"); !errors.Is(err, ErrConflict) || !history(t, c, current).Attempt.Disputed {
				t.Fatal("lost contradictory parent evidence", err)
			}
			must(t, current.Forget(ctx))
			if _, err = c.Handoff(ctx, l.Task); err == nil {
				t.Fatal("revived earlier generation")
			}
		} else {
			if err := child.RecordCallback(ctx, Callback{Turn: "b", Kind: "turn.started"}); err == nil {
				t.Fatal("declined receiver recorded a callback")
			}
			sources, err := c.HandoffSources(ctx)
			must(t, err)
			if len(sources) != 1 || sources[0].Session != sender.ID() || sources[0].Generation != l.Generation {
				t.Fatal(sources)
			}
			next, err := c.SaveHandoff(ctx, sender.ID(), l.Generation, repair, true)
			must(t, err)
			if next.Task != l.Task || next.Generation != 2 || next.State != "offer" {
				t.Fatal(next)
			}
			_, err = c.PrepareHandoff(ctx, Launch{Task: next.Task, Generation: next.Generation, Client: l.Client})
			must(t, err)
			if _, err := c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
				t.Fatal("continued declined generation", err)
			}
		}
	}
}

func TestHandoffAcceptedWarningAfterExpiry(t *testing.T) {
	for _, action := range []string{"resume", "long turn", "revoke", "forget source", "forget receiver"} {
		t.Run(action, func(t *testing.T) {
			path, ctx := dir(t), t.Context()
			c, sender, l, token := preparedAt(t, path)
			first, err := c.Handoff(ctx, l.Task)
			must(t, err)
			native := strings.Repeat("r", 256)
			msg, err := c.Deliver(ctx, l.Client, token, native, true)
			must(t, err)
			if !strings.Contains(msg, "status offer") {
				t.Fatal(msg)
			}
			receiver, err := c.DecideHandoff(ctx, l, true)
			must(t, err)
			publishAt := time.UnixMilli(first.Created).Add(30 * time.Minute)
			if action == "long turn" {
				// Expiry is swept before this receiver has a successor.
				publishAt = time.UnixMilli(first.Expires).Add(time.Minute)
				c.registry.now = func() time.Time { return publishAt }
				if msg, err := c.Deliver(ctx, l.Client, token, native, false); !errors.Is(err, ErrDenied) || msg != "" {
					t.Fatal("warning without a newer checkpoint", msg, err)
				}
			}
			for _, kind := range []string{"turn.started", "turn.completed"} {
				must(t, receiver.RecordCallback(ctx, Callback{Turn: "b", Kind: kind}))
			}
			c.registry.now = func() time.Time { return publishAt }
			next, err := c.SaveHandoff(ctx, receiver.ID(), l.Generation, Progress{Goal: "test", Focus: "api"}, true)
			must(t, err)
			reverse := Launch{Task: next.Task, Generation: next.Generation, Client: "codex-cli"}
			binding, err := c.PrepareHandoff(ctx, reverse)
			must(t, err)
			_, err = c.Deliver(ctx, reverse.Client, binding, "return-receiver", true)
			must(t, err)
			_, err = c.DecideHandoff(ctx, reverse, true)
			must(t, err)
			if action == "resume" {
				// Reopen with the trigger installed by the previous version.
				_, err = c.registry.j.db.ExecContext(ctx, `CREATE TRIGGER retire_handoff_launch AFTER DELETE ON checkpoints BEGIN
 UPDATE handoff_launches SET binding=NULL,receiver=NULL,delivered='' WHERE task=OLD.task AND generation=OLD.generation;
END;`)
				must(t, err)
				must(t, c.registry.Close())
				c, err = registry(t, path).Resolve(ctx, c.root)
				must(t, err)
			}
			c.registry.now = func() time.Time { return time.UnixMilli(max(first.Expires, next.Created)).Add(time.Millisecond) }
			current, err := c.Handoff(ctx, l.Task)
			must(t, err)
			if current.Generation != 2 || current.State != "consumed" || current.Progress != nil {
				t.Fatal(current)
			}
			var expired int
			must(t, c.registry.j.db.QueryRowContext(ctx, "SELECT count(*) FROM checkpoints WHERE task=? AND generation=?", l.Task, l.Generation).Scan(&expired))
			if expired != 0 {
				t.Fatal("expired checkpoint retained")
			}
			if _, err := c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
				t.Fatal("expired Continue", err)
			}
			switch action {
			case "revoke":
				must(t, c.registry.Disable(ctx, c.root, false))
			case "forget source":
				must(t, sender.Forget(ctx))
			case "forget receiver":
				must(t, receiver.Forget(ctx))
			}
			deny := func(session string, start bool) {
				t.Helper()
				if msg, err := c.Deliver(ctx, l.Client, token, session, start); !errors.Is(err, ErrDenied) || msg != "" {
					t.Fatal("unauthorized warning", msg, err)
				}
			}
			if action != "resume" && action != "long turn" {
				deny(native, false)
				return
			}
			_, err = c.OpenCallback(ctx, event.Live(l.Client), "another-attempt", true)
			must(t, err)
			deny("another-attempt", true)
			notice, err := c.Deliver(ctx, l.Client, token, native, false)
			must(t, err)
			if !strings.Contains(notice, "Discard earlier suggestions") || strings.Contains(notice, "goal") || strings.Contains(notice, "turns") {
				t.Fatal("stale warning included progress or was missing", notice)
			}
			if msg, err := c.Deliver(ctx, l.Client, token, native, false); err != nil || msg != "" {
				t.Fatal("repeated stale warning", msg, err)
			}
			c.registry.now = func() time.Time { return time.UnixMilli(next.Expires) }
			deny(native, false)
			resumed, err := c.OpenCallback(ctx, event.Live(l.Client), native, true)
			must(t, err)
			if resumed.ID() != receiver.ID() {
				t.Fatal("startup replay lost the accepted receiver after expiry")
			}
		})
	}
}

func TestHandoffContinueRevalidates(t *testing.T) {
	ctx := t.Context()
	for _, drift := range []string{"untracked", "duplicate preparation", "callback", "generation", "consumed generation", "revocation"} {
		t.Run(drift, func(t *testing.T) {
			c, s, l, token := prepared(t)
			delivered, err := c.Deliver(ctx, l.Client, token, "receiver", true)
			must(t, err)
			if delivered == "" {
				t.Fatal("missing offer")
			}
			file := filepath.Join(c.root, "late")
			switch drift {
			case "untracked":
				must(t, os.WriteFile(file, []byte("late"), 0600))
			case "duplicate preparation":
				must(t, os.WriteFile(file, []byte("late"), 0600))
				if binding, err := c.PrepareHandoff(ctx, l); !errors.Is(err, ErrStale) || binding != "" {
					t.Fatal("duplicate preparation", err)
				}
				must(t, os.Remove(file))
			case "callback":
				must(t, s.RecordCallback(ctx, Callback{Turn: "b", Kind: "turn.started"}))
			case "generation", "consumed generation":
				next, err := c.SaveHandoff(ctx, s.ID(), l.Generation, repair, true)
				must(t, err)
				if drift == "consumed generation" {
					newer := Launch{Task: next.Task, Generation: next.Generation, Client: l.Client}
					binding, err := c.PrepareHandoff(ctx, newer)
					must(t, err)
					msg, err := c.Deliver(ctx, newer.Client, binding, "new-receiver", true)
					must(t, err)
					if !strings.Contains(msg, "status offer") {
						t.Fatal(msg)
					}
					_, err = c.DecideHandoff(ctx, newer, true)
					must(t, err)
				}
			case "revocation":
				must(t, c.registry.Disable(ctx, c.root, false))
			}
			if _, err = c.DecideHandoff(ctx, l, true); err == nil {
				t.Fatal("stale Continue")
			}
			if drift == "duplicate preparation" {
				h, err := c.Handoff(ctx, l.Task)
				must(t, err)
				if h.State != "recovery" || h.Progress != nil {
					t.Fatal(h)
				}
			}
			if drift == "untracked" {
				must(t, os.Remove(file))
				if _, err = c.DecideHandoff(ctx, l, true); err == nil {
					t.Fatal("accepted restored bytes")
				}
			}
			notice, err := c.Deliver(ctx, l.Client, token, "receiver", false)
			if drift == "revocation" {
				if notice != "" || err == nil {
					t.Fatal("revoked launch")
				}
				return
			}
			must(t, err)
			if !strings.Contains(notice, "recovery") || strings.Contains(notice, repair.Goal) || strings.Contains(notice, repair.Focus) {
				t.Fatal(notice)
			}
			if msg, err := c.Deliver(ctx, l.Client, token, "receiver", false); err != nil || msg != "" {
				t.Fatal(msg, err)
			}
		})
	}
}

func TestHandoffIntentToAdd(t *testing.T) {
	for _, kind := range []string{"new", "tracked"} {
		t.Run(kind, func(t *testing.T) {
			ctx := t.Context()
			root := fixtureRepo(t)
			if kind == "tracked" {
				must(t, os.WriteFile(filepath.Join(root, "empty"), []byte("original"), 0600))
				fixtureGit(t, root, "add", "empty")
				fixtureCommit(t, root, "track content")
			}
			c, s := handoffFixtureAt(t, dir(t), root, "turn.completed")
			must(t, os.WriteFile(filepath.Join(c.root, "empty"), nil, 0600))
			fixtureGit(t, c.root, "add", "empty")
			h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
			must(t, err)
			l := Launch{Task: h.Task, Generation: h.Generation, Client: "claude-code"}
			token, err := c.PrepareHandoff(ctx, l)
			must(t, err)
			msg, err := c.Deliver(ctx, l.Client, token, "receiver", true)
			must(t, err)
			if h.State != "offer" || !strings.Contains(msg, "status offer") {
				t.Fatal(h, msg)
			}
			fixtureGit(t, c.root, "rm", "--cached", "empty")
			fixtureGit(t, c.root, "add", "-N", "empty")
			current, err := c.Handoff(ctx, l.Task)
			must(t, err)
			if current.State != "recovery" || current.Progress != nil {
				t.Fatal(current)
			}
			if _, err := c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
				t.Fatal("continued after index changed", err)
			}
		})
	}
}

func TestHandoffMissingTurn(t *testing.T) {
	ctx := t.Context()
	c, s, l, token := prepared(t)
	other, err := c.OpenCallback(ctx, event.Live("codex-cli"), "separate", true)
	must(t, err)
	for _, kind := range []string{"turn.started", "turn.completed"} {
		must(t, other.RecordCallback(ctx, Callback{Kind: kind, Turn: "x"}))
	}
	independent, err := c.SaveHandoff(ctx, other.ID(), 0, repair, true)
	must(t, err)
	msg, err := c.Deliver(ctx, l.Client, token, "receiver", true)
	must(t, err)
	if !strings.Contains(msg, "status offer") {
		t.Fatal(msg)
	}
	before, err := s.Read(ctx)
	must(t, err)
	if err = s.RecordCallback(ctx, Callback{Kind: "turn.interrupted", Turn: "missed"}); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	after, err := s.Read(ctx)
	must(t, err)
	if len(before) == 0 || len(before) != len(after) || before[len(before)-1].Event.Seq != after[len(after)-1].Event.Seq {
		t.Fatal("gap moved the observation cursor")
	}
	h, err := c.Handoff(ctx, l.Task)
	must(t, err)
	if h.State != "recovery" || h.Progress != nil {
		t.Fatal("stale progress remained after a missed turn")
	}
	if _, err = c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
		t.Fatal("continued after a missed turn", err)
	}
	h, err = c.Handoff(ctx, independent.Task)
	must(t, err)
	if h.State != "offer" || h.Progress == nil {
		t.Fatal("unrelated task lost its offer")
	}
}
