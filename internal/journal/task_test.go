package journal

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/trace"
)

var recorder = event.Live("codex-cli")

func staged(t *testing.T, r *Registry, root string, options Options) (Checkout, Session) {
	t.Helper()
	c, err := r.Enroll(t.Context(), root, options)
	must(t, err)
	s, err := c.Stage(t.Context(), recorder, "private-controller-key", nil)
	must(t, err)
	return c, s
}

func history(t *testing.T, c Checkout, s Session) History {
	t.Helper()
	rows, _, err := c.Recent(t.Context())
	must(t, err)
	for _, r := range rows {
		if r.ID == s.ID() {
			return r
		}
	}
	t.Fatal("missing session")
	return History{}
}

func turn(seq, number int64, kind string) event.Event {
	return event.Event{Version: 1, Seq: seq, Turn: number, Kind: kind}
}

func live(t *testing.T, s Session, e event.Event, k LiveRef) {
	t.Helper()
	ok, err := s.RecordLive(t.Context(), e, k)
	must(t, err)
	if !ok {
		t.Fatal("missing receipt")
	}
}

func TestLiveStopRestart(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	c, s := staged(t, r, root, Options{Capture: true, Handoff: true})
	imported, err := c.OpenStream(ctx, event.CodexCLI(), "private-controller-key")
	must(t, err)
	if imported.id == s.id || history(t, c, imported).Attempt != nil {
		t.Fatal("mixed sources")
	}
	if _, err := c.Resume(ctx, event.CodexCLI(), s.id); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	first := turn(1, 1, "turn.started")
	if _, err := s.RecordLive(ctx, turn(2, 1, "turn.completed"), LiveRef{}); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	live(t, s, first, LiveRef{})
	start := turn(2, 1, "call.started")
	start.Op = "shell"
	original := LiveRef{Reference: Reference{Item: "private-tool-key"}}
	live(t, s, start, original)
	returned := turn(3, 1, "call.returned")
	returned.Owner = 1
	returned.Result = "ok"
	live(t, s, returned, original)
	running := turn(4, 1, "process.running")
	running.Owner = 1
	live(t, s, running, original)
	live(t, s, turn(5, 1, "turn.interrupted"), LiveRef{})
	if err := s.Backup(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	receiver, err := s.Receive(ctx, event.Live("claude-code"), "receiver")
	must(t, err)
	must(t, r.Close())
	r = registry(t, path)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	s, err = c.Resume(ctx, recorder, s.id)
	must(t, err)
	again, err := s.Receive(ctx, event.Live("claude-code"), "receiver")
	must(t, err)
	a, b := history(t, c, s), history(t, c, again)
	if receiver.id != again.id || a.Attempt.ID != b.Attempt.Parent || a.Attempt.Task != b.Attempt.Task || len(b.Entries) != 0 {
		t.Fatal("pending receiver changed")
	}
	pending := trace.Build(a.Entries)
	if pending.Cursor != 5 || pending.Turns[0].Status != "interrupted" || pending.UnresolvedCalls != 1 || pending.Calls[0].Exit != nil {
		t.Fatal(pending)
	}
	if ok, err := s.RecordLive(ctx, start, original); err != nil || ok {
		t.Fatal("action replay", ok, err)
	}
	live(t, s, turn(6, 2, "turn.started"), LiveRef{})
	start.Turn = 2
	start.Seq = 7
	live(t, s, start, original)
	late := turn(8, 2, "process.exited")
	late.Owner = 1
	late.Exit = new(0)
	live(t, s, late, original)
	if ok, err := s.RecordLive(ctx, late, original); ok || err != nil {
		t.Fatal("late replay", ok, err)
	}
	got := trace.Build(history(t, c, s).Entries)
	if got.Cursor != 8 || len(got.Calls) != 2 || got.Calls[0].ExitedOn != 2 || got.Calls[1].Exit != nil || got.UnresolvedCalls != 1 || got.Turns[1].Status != "open" {
		t.Fatal(got)
	}
	if len(history(t, c, again).Entries) != 0 {
		t.Fatal("late result settled receiver")
	}
	t.Log("Stop on turn 1 · restart · one late exit on turn 2 · pending receiver unchanged")
	late.Exit = new(1)
	for _, code := range []int{1, 0} {
		late.Exit = &code
		if _, err := s.RecordLive(ctx, late, original); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
	}
	if got := trace.Build(history(t, c, s).Entries); got.Conflicts != 1 || !got.Calls[0].Disputed || got.Calls[0].Exit != nil {
		t.Fatal(got)
	}
}

func TestLiveRollbackAndConcurrentCollectors(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	_, s := staged(t, r, root, Options{Capture: true})
	first := turn(1, 1, "turn.started")
	_, err := r.j.db.ExecContext(ctx, `CREATE TEMP TRIGGER abort_receipt BEFORE UPDATE OF size ON sessions BEGIN SELECT RAISE(ABORT,'fixture'); END;`)
	must(t, err)
	if _, err = s.RecordLive(ctx, first, LiveRef{}); err == nil {
		t.Fatal("fault committed")
	}
	must(t, r.Close())
	writers := []Session{}
	for range 2 {
		db := registry(t, path)
		c, err := db.Resolve(ctx, root)
		must(t, err)
		w, err := c.Stage(ctx, recorder, "private-controller-key", nil)
		must(t, err)
		if w.id != s.id || len(history(t, c, w).Entries) != 0 {
			t.Fatal("allocation changed or partial commit")
		}
		writers = append(writers, w)
	}
	type result struct {
		added bool
		err   error
	}
	results := make(chan result, 2)
	for _, w := range writers {
		go func() { ok, err := w.RecordLive(ctx, first, LiveRef{}); results <- result{ok, err} }()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.added == b.added {
		t.Fatal(a, b)
	}
	entries, err := writers[0].Read(ctx)
	must(t, err)
	if len(entries) != 1 || entries[0].Conflicted {
		t.Fatal(entries)
	}
	t.Log("Rollback kept cursor 0 · two collectors committed one receipt")
}

func TestLiveFailureLineage(t *testing.T) {
	ctx := t.Context()
	root := fixtureRepo(t)
	r := registry(t, dir(t))
	write := func(value string) {
		must(t, os.WriteFile(filepath.Join(root, "target.txt"), []byte(value), 0600))
		fixtureGit(t, root, "add", "target.txt", "profile.txt")
		fixtureCommit(t, root, "change")
	}
	must(t, os.WriteFile(filepath.Join(root, "profile.txt"), []byte("one"), 0600))
	write("pending")
	enroll := func() Checkout {
		c, err := r.Enroll(ctx, root, Options{Capture: true, Handoff: true})
		must(t, err)
		return c
	}
	c := enroll()
	q := Condition{Path: "target.txt", Expected: "ready", Prerequisite: "profile.txt", Goal: "Check marker"}
	s, err := c.Stage(ctx, recorder, "first", &q)
	must(t, err)
	original := history(t, c, s).Attempt
	declined, err := s.Receive(ctx, event.Live("claude-code"), "other")
	must(t, err)
	must(t, declined.Decline(ctx))
	if _, err := declined.RecordLive(ctx, turn(1, 1, "turn.started"), LiveRef{}); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	again, err := s.Receive(ctx, event.Live("claude-code"), "other")
	must(t, err)
	if !history(t, c, again).Attempt.Declined {
		t.Fatal("decline lost")
	}
	next, err := s.Receive(ctx, event.Live("claude-code"), "retry")
	must(t, err)
	must(t, s.Forget(ctx))
	if h := history(t, c, next); h.Attempt.Task != original.Task || h.Attempt.ID == original.ID {
		t.Fatal("lost lineage")
	}
	write("ready")
	if err := c.ObserveChange(ctx, q); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	child := enroll()
	must(t, child.ObserveChange(ctx, q))
	must(t, child.ObserveChange(ctx, q))
	if _, err := child.Stage(ctx, recorder, "passing", &q); !errors.Is(err, ErrCheck) {
		t.Fatal(err)
	}
	write("pending")
	re := enroll()
	q.Goal = "A different wording"
	redo, err := re.Stage(ctx, recorder, "redo", &q)
	must(t, err)
	if history(t, re, redo).Attempt.Task != original.Task {
		t.Fatal("revert manufactured independence")
	}
	if _, err := re.Resume(ctx, recorder, s.id); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	write("ready")
	if err := enroll().ObserveChange(ctx, q); !errors.Is(err, ErrCheck) {
		t.Fatal(err)
	}
	var base, observed []byte
	must(t, r.j.db.QueryRowContext(ctx, "SELECT base,transition FROM tasks WHERE id=?", original.Task).Scan(&base, &observed))
	if !bytes.Equal(base, c.identity.Revision[:]) || !bytes.Equal(observed, child.identity.Revision[:]) {
		t.Fatal("replaced original")
	}
	must(t, r.Forget(ctx, root))
	checkEmpty(t, ctx, r, "tasks", "attempts", "exchanges", "conversation_grants")
	t.Log("Decline, changed goal, revert and redo preserved the original transition")
}

func checkEmpty(t *testing.T, ctx context.Context, r *Registry, tables ...string) {
	t.Helper()
	for _, table := range tables {
		var n int
		must(t, r.j.db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&n))
		if n != 0 {
			t.Fatalf("retained %s", table)
		}
	}
}

func TestLiveUpgradeRetainsImport(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	c, err := r.Enroll(ctx, root, Options{Capture: true, Text: true})
	must(t, err)
	prior, err := c.OpenStream(ctx, event.CodexCLI(), "legacy")
	must(t, err)
	_, _, err = prior.RecordStream(ctx, turn(1, 1, "turn.started"), Reference{}, 0, content.Value{})
	must(t, err)
	must(t, prior.Backup(ctx))
	_, err = r.j.db.ExecContext(ctx, `DROP TRIGGER retire_attempt; DROP TRIGGER retire_conversations;
 DROP TRIGGER retire_exchange_activity; DROP TABLE exchange_activity;
 DROP TABLE exchanges; DROP TABLE attempts; DROP TABLE tasks; DROP TABLE conversation_grants; PRAGMA user_version=2;`)
	must(t, err)
	must(t, r.Close())
	r = registry(t, path)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	if c.options.Conversations {
		t.Fatal("legacy grant expanded")
	}
	s, err := c.Stage(ctx, recorder, "legacy", nil)
	must(t, err)
	var version int
	must(t, r.j.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if version != 3 || s.id == prior.id {
		t.Fatal("migration")
	}
	prior, err = c.Resume(ctx, event.CodexCLI(), prior.id)
	must(t, err)
	must(t, prior.Restore(ctx))
	if got := history(t, c, prior); len(got.Entries) != 1 || got.Attempt != nil {
		t.Fatal("changed import")
	}
	if err = s.QueueExport(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	t.Log("Version 2 import restored after upgrade · new session isolated · content off")
}

func TestLivePendingConflictAndGaps(t *testing.T) {
	ctx := t.Context()
	c, s := staged(t, registry(t, dir(t)), fixtureRepo(t), Options{Capture: true, Handoff: true})
	other, err := c.Stage(ctx, recorder, "other", nil)
	must(t, err)
	child, err := s.Receive(ctx, recorder, "new-attempt")
	must(t, err)
	for _, p := range []Session{other, s} {
		if _, err := p.Receive(ctx, recorder, "new-attempt"); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
	}
	if !history(t, c, child).Attempt.Disputed {
		t.Fatal("lost conflict")
	}
	if _, err := child.RecordLive(ctx, turn(1, 1, "turn.started"), LiveRef{}); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	gap := turn(4, 1, "turn.completed")
	if _, err := s.RecordLive(ctx, gap, LiveRef{}); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	for i, agent := range []string{"left", "right"} {
		start := turn(int64(i+2), 1, "call.started")
		start.Op = "shell"
		live(t, s, start, LiveRef{Reference: Reference{Agent: agent, Item: "same"}})
	}
	if !history(t, c, s).Attempt.Gap {
		t.Fatal("gap hidden")
	}
	live(t, s, gap, LiveRef{})
	h := history(t, c, s)
	snap := trace.Build(h.Entries)
	if h.Attempt.Gap || snap.Cursor != 4 || len(snap.Calls) != 2 || snap.Calls[0].ID == snap.Calls[1].ID || snap.UnresolvedCalls != 2 {
		t.Fatal(snap)
	}
	t.Log("Conflicting handoff stayed disputed · gap reconciled · two unresolved children")
}

func liveAliasCount(t *testing.T, s Session) int {
	t.Helper()
	var count int
	must(t, s.parent.registry.j.db.QueryRowContext(t.Context(), "SELECT count(*) FROM stream_keys WHERE session=?", s.id).Scan(&count))
	return count
}

func TestLiveInvalidReceiptsDoNotPersistGaps(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	c, s := staged(t, r, root, Options{Capture: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	aliases := liveAliasCount(t, s)
	gap := turn(3, 1, "call.started")
	gap.Op = "wait"
	ref := LiveRef{Reference: Reference{Item: "wait", Target: "process"}, WaitFor: "command"}
	badVersion, badSequence := gap, gap
	badVersion.Version = 2
	badSequence.Seq = 2147483648
	for _, invalid := range []event.Event{badVersion, badSequence} {
		if added, err := s.RecordLive(ctx, invalid, ref); added || !errors.Is(err, event.ErrInvalid) {
			t.Fatal("invalid receipt", invalid.Seq, added, err)
		}
	}

	reopen := func() {
		t.Helper()
		must(t, r.Close())
		r = registry(t, path)
		var err error
		c, err = r.Resolve(ctx, root)
		must(t, err)
		s, err = c.Resume(ctx, recorder, s.id)
		must(t, err)
	}
	checkPrefix := func(wantGap bool) {
		t.Helper()
		h := history(t, c, s)
		if h.Attempt.Gap != wantGap || len(h.Entries) != 1 || h.Entries[0].Event.Seq != 1 || liveAliasCount(t, s) != aliases {
			t.Fatal("unexpected change to gap, cursor or aliases", h)
		}
	}
	reopen()
	checkPrefix(false)
	if added, err := s.RecordLive(ctx, gap, ref); added || !errors.Is(err, ErrGap) {
		t.Fatal("expected missing prefix", added, err)
	}
	reopen()
	checkPrefix(true)
	start := turn(2, 1, "call.started")
	start.Op = "shell"
	live(t, s, start, LiveRef{Reference: Reference{Item: "command"}})
	if !history(t, c, s).Attempt.Gap {
		t.Fatal("gap cleared before the out-of-order receipt arrived")
	}
	live(t, s, gap, ref)
	h := history(t, c, s)
	if h.Attempt.Gap || len(h.Entries) != 3 || h.Entries[2].Event.Seq != 3 {
		t.Fatal("valid gap did not reconcile", h)
	}
}

func TestLiveWaitReplayDisputesDistinctUnseenKeys(t *testing.T) {
	ctx := t.Context()
	path, root := dir(t), fixtureRepo(t)
	r := registry(t, path)
	c, s := staged(t, r, root, Options{Capture: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	start := turn(2, 1, "call.started")
	start.Op = "shell"
	live(t, s, start, LiveRef{Reference: Reference{Item: "command"}})
	wait := turn(3, 1, "call.started")
	wait.Op = "wait"
	ref := LiveRef{Reference: Reference{Item: "wait", Target: "process"}, WaitFor: "command"}
	live(t, s, wait, ref)
	original := history(t, c, s).Entries[2].Event
	aliases := liveAliasCount(t, s)

	changed := ref
	changed.Item, changed.WaitFor = "other-wait", "other-command"
	selfWait := changed
	selfWait.WaitFor = selfWait.Item
	if added, err := s.RecordLive(ctx, wait, selfWait); added || !errors.Is(err, event.ErrInvalid) {
		t.Fatal("self-wait accepted", added, err)
	}
	if history(t, c, s).Entries[2].Conflicted {
		t.Fatal("invalid self-wait disputed the original")
	}
	if added, err := s.RecordLive(ctx, wait, changed); added || !errors.Is(err, ErrConflict) {
		t.Fatal("expected a conflicting position", added, err)
	}

	must(t, r.Close())
	r = registry(t, path)
	c, err := r.Resolve(ctx, root)
	must(t, err)
	s, err = c.Resume(ctx, recorder, s.id)
	must(t, err)
	entries := history(t, c, s).Entries
	if len(entries) != 3 || !entries[2].Conflicted || entries[2].Event != original || liveAliasCount(t, s) != aliases {
		t.Fatal("original dispute or aliases changed", entries)
	}
	if added, err := s.RecordLive(ctx, wait, ref); added || !errors.Is(err, ErrConflict) {
		t.Fatal("original redelivery cleared dispute", added, err)
	}
}
