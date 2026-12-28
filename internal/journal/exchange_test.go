package journal

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func reviewDispatch() Dispatch {
	return Dispatch{Client: "claude-code", Workflow: "review-implementation", Role: "reviewer", Stage: "review", Origin: "delegated"}
}

func TestLiveParallelReviews(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	c, s := staged(t, r, root, Options{Capture: true, Conversations: true})
	d := reviewDispatch()
	record := func(key, side, kind, model, text string) error {
		return s.RecordMessage(ctx, 1, key, d, side, kind, model, text)
	}
	if err := record("early", "request", "prompt", "", "early"); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	for _, key := range []string{"first-key", "second-key", "retry-key", "retry-key"} {
		must(t, record(key, "request", "dispatch", "claude-opus-5-6", "Check the fixture."))
	}
	must(t, record("second-key", "reply", "structured", "claude-opus-5-6", "Second answer"))
	live(t, s, turn(2, 1, "turn.interrupted"), LiveRef{})
	must(t, r.Close())
	r = registry(t, path)
	c, err := r.Resolve(ctx, root)
	must(t, err)
	s, err = c.Resume(ctx, recorder, s.id)
	must(t, err)
	live(t, s, turn(3, 2, "turn.started"), LiveRef{})
	must(t, record("first-key", "reply", "structured", "claude-fable-5-2", "Late first answer"))
	must(t, record("first-key", "reply", "structured", "claude-fable-5-2", "Late first answer"))
	a := history(t, c, s)
	pairs := a.Attempt.Exchanges
	if len(pairs) != 3 || len(a.Entries) != 3 || pairs[0].Reply.Value.Text != "Late first answer" || pairs[1].Reply.Value.Text != "Second answer" || pairs[2].Reply.State != "missing" || pairs[0].Request.Model == pairs[0].Reply.Model || pairs[0].Turn != 1 {
		t.Fatal("mismatched answers")
	}
	must(t, record("retry-key", "reply", "refusal", "", "Declined"))
	d.Workflow = "review-plan"
	must(t, record("unpaired", "reply", "answer", "", "No prompt received"))
	d.Workflow = "review-implementation"
	for _, v := range []string{"Contradiction", "Second answer"} {
		if err := record("second-key", "reply", "structured", "claude-opus-5-6", v); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
	}
	pairs = history(t, c, s).Attempt.Exchanges
	if !pairs[1].Disputed || pairs[1].Request.Value != nil || pairs[1].Reply.Value != nil || pairs[3].Request.State != "missing" || pairs[2].Reply.Kind != "refusal" || pairs[0].Disputed {
		t.Fatal("conflict not isolated")
	}
	if _, err := c.Submit(ctx, s.id, "correction", "Synthetic", "This must not count."); !errors.Is(err, ErrDenied) {
		t.Fatal("unexpected lesson route", err)
	}
	t.Log("Two identical prompts · reverse replies · restart · late reply · refusal · isolated dispute")
}

func TestLiveConversationScope(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	manual, err := r.Approve(ctx, root)
	must(t, err)
	if _, err = manual.Stage(ctx, recorder, "trial", nil); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	c, s := staged(t, r, root, Options{Capture: true, Text: true})
	d := reviewDispatch()
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	must(t, s.RecordMessage(ctx, 1, "meta", d, "request", "dispatch", "", "PRIVATE-PROBE"))
	if item := history(t, c, s).Attempt.Exchanges[0]; item.Request.State != "withheld" || item.Request.Value != nil {
		t.Fatal("metadata only")
	}
	if _, err = s.Receive(ctx, recorder, "receiver"); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	if _, err = c.Stage(ctx, event.Source{Client: "codex-cli", Transport: "live", Version: 2}, "trial", nil); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	c, b := staged(t, r, root, Options{Capture: true, Conversations: true})
	if _, err = s.Read(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("stale handle")
	}
	live(t, b, turn(1, 1, "turn.started"), LiveRef{})
	put := func(key, kind, text string) error {
		return b.RecordMessage(ctx, 1, key, d, "reply", kind, "private-provider-alias", text)
	}
	must(t, put("masked", "answer", strings.Repeat("one ", 1100)+"password=PRIVATE-PROBE"))
	must(t, put("packet", "structured", "{\"body\":\"PRIVATE-PROBE\"}"))
	must(t, put("shortened", "answer", strings.Repeat("one ", 1100)))
	must(t, put("unknown", "unsupported", "PRIVATE-PROBE"))
	must(t, put("visible", "answer", "filtered value"))
	pairs := history(t, c, b).Attempt.Exchanges
	for i, state := range []string{"redacted", "redacted", "truncated", "unsupported", "available"} {
		if pairs[i].Reply.State != state || pairs[i].Reply.Model != "unknown" {
			t.Fatal("unsafe display", i)
		}
	}
	if !pairs[2].Reply.Value.Truncated || len(pairs[2].Reply.Value.Text) > 4096 {
		t.Fatal("missing bound")
	}
	other, _ := staged(t, r, fixtureRepo(t), Options{Capture: true, Conversations: true})
	if _, err := other.Resume(ctx, recorder, b.id); !errors.Is(err, ErrDenied) {
		t.Fatal("cross checkout", err)
	}
	if _, err := b.RecordLive(ctx, turn(3, 2, "turn.started"), LiveRef{}); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	if err := b.Restore(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("restored partial image")
	}
	for _, name := range []string{"registry.sqlite", "recovery.sqlite"} {
		raw, err := os.ReadFile(filepath.Join(path, name))
		must(t, err)
		for _, v := range []string{"PRIVATE-PROBE", "private-controller-key", "private-provider-alias"} {
			if bytes.Contains(raw, []byte(v)) {
				t.Fatal("private value persisted")
			}
		}
	}
	must(t, r.Disable(ctx, root, false))
	if err := put("denied", "answer", "no"); !errors.Is(err, ErrDenied) {
		t.Fatal("paused", err)
	}
	if _, _, err := c.Recent(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("stale text", err)
	}
	must(t, r.Disable(ctx, root, true))
	if _, err := b.Read(ctx); !errors.Is(err, ErrDenied) {
		t.Fatal("revoked", err)
	}
	must(t, r.Forget(ctx, root))
	checkEmpty(t, ctx, r, "exchanges", "exchange_activity")
	t.Log("Text permission distinct · masked packets and credentials · paused and revoked access blocked")
}

func TestLiveExpiryAndBudget(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	root := fixtureRepo(t)
	now := time.Now()
	r.now = func() time.Time { return now }
	c, s := staged(t, r, root, Options{Capture: true, Handoff: true, Conversations: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	must(t, s.RecordMessage(ctx, 1, "first", reviewDispatch(), "reply", "answer", "", "visible"))
	task := history(t, c, s).Attempt.Task
	now = now.Add(time.Hour)
	next, err := s.Receive(ctx, recorder, "new")
	must(t, err)
	now = now.Add(maxAge - time.Hour)
	c, err = r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	checkEmpty(t, ctx, r, "exchanges")
	var retained int64
	must(t, r.j.db.QueryRowContext(ctx, "SELECT task FROM attempts WHERE session=?", next.ID()).Scan(&retained))
	if retained != task {
		t.Fatal("expired active sibling")
	}
	now = now.Add(time.Hour)
	_, _, err = c.Recent(ctx)
	must(t, err)
	checkEmpty(t, ctx, r, "attempts", "tasks")
	c, s = staged(t, r, root, Options{Capture: true, Conversations: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	r.limit = 128
	if err = s.RecordMessage(ctx, 1, "text", reviewDispatch(), "reply", "answer", "", strings.Repeat("example ", 80)); !errors.Is(err, ErrExpired) {
		t.Fatal("display bypassed limit", err)
	}
	checkEmpty(t, ctx, r, "attempts", "tasks", "exchanges")
}

func TestLiveContentLimit(t *testing.T) {
	ctx := t.Context()
	c, s := staged(t, registry(t, dir(t)), fixtureRepo(t), Options{Capture: true, Conversations: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	d := reviewDispatch()
	record := func(key, text string) error { return s.RecordMessage(ctx, 1, key, d, "request", "dispatch", "", text) }
	d.Origin = "tool"
	must(t, record("tool", "tool output"))
	d.Origin = "generated"
	must(t, record("private", "<THINKING>hidden</THINKING>"))
	text := strings.Repeat("one ", 1024)
	for _, key := range strings.Split("abcdefghijklmnopq", "") {
		must(t, record(key, text))
	}
	if err := record("a", "changed"); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	must(t, record("q", text))
	pairs := history(t, c, s).Attempt.Exchanges
	if len(pairs) != 19 || pairs[0].Request.State != "redacted" || pairs[1].Request.State != "redacted" || pairs[18].Request.State != "omitted" || pairs[18].Request.Value != nil {
		t.Fatal("content limit")
	}
}

func TestLiveMissingReplyCanArriveLate(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	c, s := staged(t, r, root, Options{Capture: true, Conversations: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	d := reviewDispatch()
	must(t, s.RecordMessage(ctx, 1, "review", d, "request", "prompt", "", "Check the fixture."))
	reply := func(text string) error {
		return s.RecordMessage(ctx, 1, "review", d, "reply", "answer", "", text)
	}
	check := func(wantReply string) {
		t.Helper()
		pair := history(t, c, s).Attempt.Exchanges[0]
		if pair.Disputed || pair.Request.Value == nil || pair.Request.Value.Text != "Check the fixture." {
			t.Fatal("original request lost", pair)
		}
		if wantReply == "" {
			if pair.Reply.State != "missing" || pair.Reply.Value != nil {
				t.Fatal("expected missing reply", pair.Reply)
			}
		} else if pair.Reply.State != "available" || pair.Reply.Value == nil || pair.Reply.Value.Text != wantReply {
			t.Fatal("late reply lost", pair.Reply)
		}
	}
	must(t, reply(""))
	check("")
	must(t, reply("Late answer"))
	check("Late answer")
	must(t, reply("   "))
	check("Late answer")

	must(t, r.Close())
	r = registry(t, path)
	c, err := r.Resolve(ctx, root)
	must(t, err)
	s, err = c.Resume(ctx, recorder, s.id)
	must(t, err)
	check("Late answer")
	if err := reply("Conflicting answer"); !errors.Is(err, ErrConflict) {
		t.Fatal("expected dispute", err)
	}
	pair := history(t, c, s).Attempt.Exchanges[0]
	if !pair.Disputed || pair.Request.State != "disputed" || pair.Reply.State != "disputed" ||
		pair.Request.Value != nil || pair.Reply.Value != nil {
		t.Fatal("dispute did not hide the pair", pair)
	}
}

func TestLiveLateReplyReturnsToRecent(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	now := time.Now()
	r.now = func() time.Time { return now }
	created := now.UnixMilli()
	c, s := staged(t, r, root, Options{Capture: true, Conversations: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	d := reviewDispatch()
	must(t, s.RecordMessage(ctx, 1, "review", d, "request", "prompt", "", "Check the fixture."))
	for i := range 25 {
		now = now.Add(time.Minute)
		_, err := c.Stage(ctx, recorder, "new-"+strconv.Itoa(i), nil)
		must(t, err)
	}
	rows, more, err := c.Recent(ctx)
	must(t, err)
	if !more || len(rows) != 25 || slices.ContainsFunc(rows, func(h History) bool { return h.ID == s.id }) {
		t.Fatal("original session should be outside the window")
	}

	now = now.Add(time.Minute)
	received := now.UnixMilli()
	reply := func() error {
		return s.RecordMessage(ctx, 1, "review", d, "reply", "answer", "", "Late answer")
	}
	check := func(index int) {
		t.Helper()
		rows, more, err := c.Recent(ctx)
		must(t, err)
		if !more || len(rows) != 25 || rows[index].ID != s.id || rows[index].ReceivedMS != received {
			t.Fatal("unexpected late reply position or timestamp")
		}
		h := rows[index]
		if len(h.Entries) != 1 || h.Entries[0].Event.Seq != 1 || h.Entries[0].ReceivedMS != created {
			t.Fatal("observation cursor or receipt changed", h.Entries)
		}
		pair := h.Attempt.Exchanges[0]
		if pair.Request.Value == nil || pair.Request.Value.Text != "Check the fixture." ||
			pair.Reply.Value == nil || pair.Reply.Value.Text != "Late answer" {
			t.Fatal("late reply was not paired", pair)
		}
	}
	must(t, reply())
	check(0)
	now = now.Add(time.Minute)
	newest, err := c.Stage(ctx, recorder, "newest", nil)
	must(t, err)
	if h := history(t, c, newest); h.ReceivedMS != now.UnixMilli() {
		t.Fatal("pending session should use its creation time")
	}
	now = now.Add(time.Minute)
	must(t, reply())
	check(1)

	must(t, r.Close())
	r = registry(t, path)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	check(1)
	var gotCreated int64
	must(t, r.j.db.QueryRowContext(ctx, "SELECT created FROM sessions WHERE id=?", s.id).Scan(&gotCreated))
	if gotCreated != created {
		t.Fatal("session creation time changed")
	}
}

func TestLiveCallbackCapacity(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	c, err := r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	s, err := c.OpenCallback(ctx, recorder, "source", true)
	must(t, err)
	for i := 1; i <= 129; i++ {
		key := strconv.Itoa(i)
		must(t, s.RecordCallback(ctx, Callback{Turn: key, Kind: "turn.started", Text: "omitted"}))
		if i == 129 {
			ref := LiveRef{Reference: Reference{Item: "late"}}
			must(t, s.RecordCallback(ctx, Callback{Turn: key, Kind: "call.started", Op: "shell", Ref: ref}))
			must(t, s.RecordCallback(ctx, Callback{Turn: key, Kind: "call.returned", Result: "ok", Ref: ref}))
		}
		must(t, s.RecordCallback(ctx, Callback{Turn: key, Kind: "turn.completed", Text: "omitted"}))
	}
	must(t, r.Close())
	r = registry(t, path)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	s, err = c.OpenCallback(ctx, recorder, "source", false)
	must(t, err)
	must(t, s.RecordCallback(ctx, Callback{Turn: "129", Kind: "turn.completed", Text: "omitted"}))
	row := history(t, c, s)
	if row.Attempt.OmittedTurns != 1 || len(row.Attempt.Exchanges) != 128 || len(row.Entries) != 260 {
		t.Fatal("lost events or omitted exchange warning")
	}
	for i, kind := range []string{"turn.started", "call.started", "call.returned", "turn.completed"} {
		e := row.Entries[256+i].Event
		if e.Kind != kind || e.Turn != 129 {
			t.Fatalf("missing turn 129 event %s", kind)
		}
	}
}

func TestLiveReferenceOrigin(t *testing.T) {
	c, s := staged(t, registry(t, dir(t)), fixtureRepo(t), Options{Capture: true, Conversations: true})
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	for _, origin := range []string{"tool", "delegated"} {
		d := reviewDispatch()
		d.Origin = origin
		must(t, s.RecordMessage(t.Context(), 1, origin, d, "request", "reference", "", "Selected reference."))
	}
	x := history(t, c, s).Attempt.Exchanges
	if x[0].Request.State != "redacted" || x[0].Request.Value != nil || x[1].Request.Value.Text != "Selected reference." {
		t.Fatal("tool origin disclosed or reference suppressed")
	}
}
