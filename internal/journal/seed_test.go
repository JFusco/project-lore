package journal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
)

func seedSource(rows ...SeedRow) SeedReader {
	return func(context.Context, SeedBatch) (SeedInput, error) {
		body, err := json.Marshal(rows)
		return SeedInput{Rows: rows, Digest: sha256.Sum256(body)}, err
	}
}

func selectedSeed(c Checkout, client string) (SeedSelection, SeedRow) {
	sel := SeedSelection{SeedScope: HistoryScope(c.identity), Source: client, Days: 30, Content: true}
	row := SeedRow{Dispatch: Dispatch{Workflow: "conversation", Role: "assistant", Client: client, Stage: "conversation", Origin: "unknown"},
		Native: "fixture", At: c.registry.now().Add(-time.Hour).UnixMilli(), Turn: 1,
		Request: SeedSide{Kind: "prompt", Text: "Count the flowers."}, Reply: SeedSide{Kind: "answer", Text: "Four."}}
	return sel, row
}

func selectedSeedReview(c Checkout) (SeedSelection, SeedRow) {
	sel, row := selectedSeed(c, "claude-code")
	row.Dispatch = reviewDispatch()
	sel.Source = row.Workflow
	row.Native = "review-run"
	row.Call = "002-review"
	row.Turn = 2
	row.Request.Kind = "dispatch"
	row.Reply.Kind = "structured"
	return sel, row
}

func importSeed(t *testing.T, c Checkout, sel SeedSelection, rows ...SeedRow) SeedBatch {
	t.Helper()
	ctx := t.Context()
	read := seedSource(rows...)
	b, err := c.PreviewSeed(ctx, sel, "one", read)
	must(t, err)
	b, err = c.ContinueSeed(ctx, b.ID, "one", 64, read)
	must(t, err)
	return b
}

func TestSeedCommitAndResume(t *testing.T) {
	ctx := t.Context()
	root, path := fixtureRepo(t), dir(t)
	r := registry(t, path)
	c, err := r.Enroll(ctx, root, Options{Capture: true, Conversations: true})
	must(t, err)
	sel, row := selectedSeed(c, "codex-cli")
	second, third := row, row
	second.Turn = 2
	second.Request = SeedSide{Kind: "partial", Text: strings.Repeat("Count the flowers. ", 256)}
	second.Reply = SeedSide{Kind: "partial", Text: "Tw"}
	third.Turn = 3
	third.Request.Text = "password=private"
	third.Reply.Text = ""
	read := seedSource(row, second, third)
	b, err := c.PreviewSeed(ctx, sel, "fixture", read)
	must(t, err)
	b, err = c.ContinueSeed(ctx, b.ID, "fixture", 1, read)
	must(t, err)
	if b.Cursor != 1 || b.State != "paused" {
		t.Fatal(b)
	}
	must(t, r.Close())
	r = registry(t, path)
	c, err = r.Resolve(ctx, root)
	must(t, err)
	_, err = c.ContinueSeed(ctx, b.ID, "fixture", 2, seedSource(second, third, row))
	if !errors.Is(err, ErrSeed) {
		t.Fatal("rotation accepted", err)
	}
	// Reject the second insert of a page. Neither that page's first insert
	// nor its cursor may survive the failed transaction.
	_, err = r.j.db.Exec(`CREATE TRIGGER fail_page BEFORE INSERT ON seed_records WHEN NEW.position=3
 BEGIN SELECT RAISE(ABORT,'fixture'); END`)
	must(t, err)
	if _, err = c.ContinueSeed(ctx, b.ID, "fixture", 2, read); err == nil {
		t.Fatal("missed fault")
	}
	h, err := c.SeedHistory(ctx)
	must(t, err)
	if len(h.Records) != 1 || h.Batches[0].Cursor != 1 {
		t.Fatal("partial commit")
	}
	_, err = r.j.db.Exec("DROP TRIGGER fail_page")
	must(t, err)
	b, err = c.ContinueSeed(ctx, b.ID, "fixture", 2, read)
	must(t, err)
	if b.State != "complete" || b.Added != 3 || b.Cursor != 3 {
		t.Fatal(b)
	}
	again, err := c.PreviewSeed(ctx, sel, "other", read)
	must(t, err)
	again, err = c.ContinueSeed(ctx, again.ID, "other", 64, read)
	must(t, err)
	if again.Added != 0 {
		t.Fatal("duplicate import")
	}
	h, err = c.SeedHistory(ctx)
	must(t, err)
	if len(h.Records) != 3 {
		t.Fatal("expected one copy")
	}
	for _, item := range h.Records {
		if item.Turn == 2 && (item.Reply.State != "partial" || item.Request.Kind != "partial" ||
			item.Request.State != "truncated" || item.Request.Value == nil || len(item.Request.Value.Text) != 4096) ||
			item.Turn == 3 && (item.Request.State != "redacted" || item.Request.Value != nil || item.Reply.State != "missing") {
			t.Fatal("wrong side state")
		}
	}
	if live, _, err := c.Recent(ctx); err != nil || len(live) != 0 {
		t.Fatal("historical evidence became live")
	}
	for _, table := range []string{"sessions", "tasks", "attempts", "proposals", "lessons", "recovery.snapshot", "export_queue", "checkpoints"} {
		var n int
		must(t, r.j.db.QueryRow("SELECT count(*) FROM "+table).Scan(&n))
		if n != 0 {
			t.Fatal("unexpected evidence", table)
		}
	}
	must(t, c.ForgetSeed(ctx, b.ID))
	if _, err = c.ContinueSeed(ctx, b.ID, "fixture", 64, read); !errors.Is(err, ErrDenied) {
		t.Fatal("deleted job resumed")
	}
	h, err = c.SeedHistory(ctx)
	must(t, err)
	if len(h.Records) != 0 {
		t.Fatal("repeated import retained a hidden copy")
	}
}

func TestSeedOverlappingLive(t *testing.T) {
	ctx := t.Context()
	root := fixtureRepo(t)
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, root, Options{Capture: true, Conversations: true})
	must(t, err)
	for _, nested := range []bool{false, true} {
		sel, row := selectedSeed(c, "claude-code")
		src := event.Live("claude-code")
		var s Session
		if nested {
			sel, row = selectedSeedReview(c)
		}
		stage := func() {
			key := "main"
			if nested {
				s, err = c.StageReview(ctx, src, row.Native, row.Call)
				key = row.Call
			} else {
				s, err = c.OpenCallback(ctx, src, row.Native, true)
			}
			must(t, err)
			live(t, s, turn(1, 1, "turn.started"), LiveRef{})
			must(t, s.RecordMessage(ctx, 1, key, row.Dispatch, "request", row.Request.Kind, "", row.Request.Text))
			must(t, s.RecordMessage(ctx, 1, key, row.Dispatch, "reply", row.Reply.Kind, "", row.Reply.Text))
		}
		if nested {
			stage()
		}
		first := importSeed(t, c, sel, row)
		if !nested {
			stage()
		}
		h, err := c.SeedHistory(ctx)
		must(t, err)
		if len(h.Records) != 1 || h.Records[0].Live != s.ID() || h.Records[0].Disputed {
			t.Fatal("lost shared identity")
		}
		partial := row
		partial.Reply = SeedSide{Kind: "partial", Text: "Fo"}
		p := importSeed(t, c, sel, partial)
		h, err = c.SeedHistory(ctx)
		must(t, err)
		if len(h.Records) != 1 || len(h.Records[0].Copies) != 1 || h.Records[0].Disputed || h.Records[0].Copies[0].Disputed || h.Records[0].Batch != first.ID || h.Records[0].Copies[0].Batch != p.ID {
			t.Fatal("partial reply disputed against a fuller copy")
		}
		must(t, c.ForgetSeed(ctx, p.ID))
		row.Reply.Text = "Conflicting"
		second := importSeed(t, c, sel, row)
		h, err = c.SeedHistory(ctx)
		must(t, err)
		if len(h.Records) != 1 || len(h.Records[0].Copies) != 1 || !h.Records[0].Disputed || !h.Records[0].Copies[0].Disputed {
			t.Fatal("variants not disputed")
		}
		must(t, c.ForgetSeed(ctx, first.ID))
		h, err = c.SeedHistory(ctx)
		must(t, err)
		if len(h.Records) != 1 || !h.Records[0].Disputed {
			t.Fatal("live disagreement lost")
		}
		must(t, c.ForgetSeed(ctx, second.ID))
		got := history(t, c, s).Attempt
		if got.Disputed || len(got.Exchanges) != 1 || got.Exchanges[0].Reply.Value.Text != "Four." {
			t.Fatal("import changed live evidence")
		}
	}
}

func TestSeedMetadataOverlap(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	sel, row := selectedSeed(c, "codex-cli")
	metadata := sel
	metadata.Content = false
	for _, kind := range []string{"ordinary", "explicit redaction", "filtered", "both redacted"} {
		row := row
		switch kind {
		case "explicit redaction":
			row.Request = SeedSide{Kind: "redacted"}
		case "filtered":
			row.Request.Text = "token"
			row.Reply.Text = "password"
		case "both redacted":
			row.Request = SeedSide{Kind: "redacted"}
			row.Reply = SeedSide{Kind: "redacted"}
		}
		minimal := row
		minimal.Request.Text, minimal.Reply.Text = "", ""
		for _, metadataFirst := range []bool{true, false} {
			var full, withheld SeedBatch
			if metadataFirst {
				withheld = importSeed(t, c, metadata, minimal)
				full = importSeed(t, c, sel, row)
			} else {
				full = importSeed(t, c, sel, row)
				withheld = importSeed(t, c, metadata, minimal)
			}
			h, err := c.SeedHistory(ctx)
			must(t, err)
			if len(h.Records) != 1 || h.Records[0].Batch != full.ID || h.Records[0].Disputed || len(h.Records[0].Copies) != 1 || h.Records[0].Copies[0].Batch != withheld.ID || h.Records[0].Request.State == "withheld" || h.Records[0].Reply.State == "withheld" {
				t.Fatalf("content and withheld copies did not reconcile, metadata first = %t", metadataFirst)
			}
			must(t, c.ForgetSeed(ctx, full.ID))
			h, err = c.SeedHistory(ctx)
			must(t, err)
			if len(h.Records) != 1 || h.Records[0].Batch != withheld.ID || h.Records[0].Disputed || h.Records[0].Reply.State != "withheld" {
				t.Fatal("the independently owned metadata copy did not reappear")
			}
			must(t, c.ForgetSeed(ctx, withheld.ID))
		}
	}
}

func TestSeedParentAcrossRevisions(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	current, first := selectedSeed(c, "codex-cli")
	older := current
	older.Revision = strings.Repeat("ab", 32)
	second, other := first, first
	second.Turn = 2
	other.Native, other.Turn = "another-session", 3

	importSeed(t, c, older, first)
	importSeed(t, c, current, second, other)
	h, err := c.SeedHistory(ctx)
	must(t, err)
	parents := make(map[int64]string)
	for _, item := range h.Records {
		parents[item.Turn] = item.Parent
	}
	if len(h.Records) != 3 || parents[1] == "" || parents[1] != parents[2] || parents[3] == "" || parents[1] == parents[3] {
		t.Fatal("parent did not follow the native session across revisions")
	}
}

func TestSeedRevisionConflicts(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	now := r.now()
	r.now = func() time.Time { return now }
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	current, row := selectedSeed(c, "codex-cli")
	older := current
	older.Revision = strings.Repeat("ab", 32)
	s, err := c.OpenCallback(ctx, event.Live(current.Source), row.Native, true)
	must(t, err)
	must(t, s.RecordCallback(ctx, Callback{Kind: "turn.started", Turn: "fixture-turn", Text: row.Request.Text}))
	must(t, s.RecordCallback(ctx, Callback{Kind: "turn.completed", Turn: "fixture-turn", Text: row.Reply.Text}))

	for _, order := range [][2]SeedSelection{{current, older}, {older, current}} {
		first := importSeed(t, c, order[0], row)
		now = now.Add(time.Millisecond)
		second := importSeed(t, c, order[1], row)
		for _, sel := range order {
			repeat := importSeed(t, c, sel, row)
			if repeat.Added != 0 {
				t.Fatal("same revision added a duplicate")
			}
			must(t, c.ForgetSeed(ctx, repeat.ID))
		}
		h, err := c.SeedHistory(ctx)
		must(t, err)
		if first.Added != 1 || second.Added != 1 || len(h.Records) != 1 || len(h.Records[0].Copies) != 1 {
			t.Fatal("expected one exchange with two separately retained versions")
		}
		check := func(item Imported, b SeedBatch, disputed bool) {
			t.Helper()
			var wantLive int64
			if b.Revision == current.Revision {
				wantLive = s.ID()
			}
			if item.Batch != b.ID || item.Revision != b.Revision || item.Disputed != disputed || item.Live != wantLive {
				t.Fatal("wrong version provenance, dispute or live link")
			}
		}
		check(h.Records[0], second, true)
		check(h.Records[0].Copies[0], first, true)
		must(t, c.ForgetSeed(ctx, first.ID))
		h, err = c.SeedHistory(ctx)
		must(t, err)
		if len(h.Records) != 1 || len(h.Records[0].Copies) != 0 {
			t.Fatal("forgotten revision still appears")
		}
		check(h.Records[0], second, false)
		must(t, c.ForgetSeed(ctx, second.ID))
	}
	got := history(t, c, s).Attempt.Exchanges
	if len(got) != 1 || got[0].Disputed || got[0].Reply.Value == nil || got[0].Reply.Value.Text != row.Reply.Text {
		t.Fatal("forgetting imported revisions changed live evidence")
	}
}

func TestSeedLegacyIdentity(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	sel, row := selectedSeed(c, "codex-cli")
	b := importSeed(t, c, sel, row)

	// Simulate a row written before revisions became per-version provenance.
	var raw []byte
	must(t, r.j.db.QueryRow("SELECT body FROM seed_records WHERE batch=?", b.ID).Scan(&raw))
	var item Imported
	must(t, json.Unmarshal(raw, &item))
	item.Parent = hex.EncodeToString(c.rule("seed-parent", sel.Source, sel.Revision, row.Native)[:8])
	item.Revision = ""
	raw, err = json.Marshal(item)
	must(t, err)
	identity := c.rule("seed-item", sel.Revision, sel.Source, "hook:"+row.Native, "1")
	variant := sha256.Sum256(raw)
	_, err = r.j.db.Exec("UPDATE seed_records SET identity=?,variant=?,body=? WHERE batch=?", identity, variant[:], raw, b.ID)
	must(t, err)

	repeat := importSeed(t, c, sel, row)
	h, err := c.SeedHistory(ctx)
	must(t, err)
	if repeat.Added != 0 || len(h.Records) != 1 || len(h.Records[0].Copies) != 0 ||
		h.Records[0].Batch != b.ID || h.Records[0].Revision != sel.Revision {
		t.Fatal("legacy repeat changed count, ownership or provenance")
	}
}

func TestSeedReplyKindConflict(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	sel, answer := selectedSeed(c, "codex-cli")
	answer.Reply.Text = "Declined"
	refusal := answer
	refusal.Reply.Kind = "refusal"
	for _, order := range [][2]SeedRow{{answer, refusal}, {refusal, answer}} {
		first := importSeed(t, c, sel, order[0])
		second := importSeed(t, c, sel, order[1])
		h, err := c.SeedHistory(ctx)
		must(t, err)
		if len(h.Records) != 1 || len(h.Records[0].Copies) != 1 {
			t.Fatal("expected one exchange with both outcomes")
		}
		main, copy := h.Records[0], h.Records[0].Copies[0]
		if !main.Disputed || !copy.Disputed || main.Reply.Kind == copy.Reply.Kind {
			t.Fatal("answer and refusal did not retain their conflicting outcomes")
		}
		must(t, c.ForgetSeed(ctx, first.ID))
		must(t, c.ForgetSeed(ctx, second.ID))
	}
}

func TestSeedCallbackSessionLink(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	sel, first := selectedSeed(c, "codex-cli")
	second := first
	second.Turn, second.Request.Text = 2, "Count the trees."
	s, err := c.OpenCallback(ctx, event.Live(sel.Source), first.Native, true)
	must(t, err)
	must(t, s.RecordCallback(ctx, Callback{Kind: "turn.started", Turn: "native-second", Text: second.Request.Text}))
	must(t, s.RecordCallback(ctx, Callback{Kind: "turn.completed", Turn: "native-second", Text: second.Reply.Text}))
	live := history(t, c, s).Attempt.Exchanges
	if len(live) != 1 || live[0].Turn != 1 || live[0].Request.Value == nil || live[0].Request.Value.Text != second.Request.Text {
		t.Fatal("expected the second native turn at the first callback position")
	}
	importSeed(t, c, sel, first, second)
	h, err := c.SeedHistory(ctx)
	must(t, err)
	if len(h.Records) != 2 {
		t.Fatal("expected two native turns")
	}
	for _, item := range h.Records {
		if item.Live != s.ID() || item.Disputed {
			t.Fatalf("native turn %d lost its session link or inherited a false dispute", item.Turn)
		}
	}
}

func TestSeedLiveSonnetReplay(t *testing.T) {
	r := registry(t, dir(t))
	c, err := r.Enroll(t.Context(), fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	for _, tc := range []struct {
		native, model, text string
		conflict            bool
	}{
		{"legacy-replay", "unknown", "Count the flowers.", false},
		{"changed-prompt", "unknown", "Count the trees.", true},
		{"recognized-model", "claude-opus-5-6", "Count the flowers.", true},
	} {
		t.Run(tc.native, func(t *testing.T) {
			ctx := t.Context()
			s, err := c.OpenCallback(ctx, event.Live("claude-code"), tc.native, true)
			must(t, err)
			prompt := Callback{Kind: "turn.started", Turn: "fixture-turn", Model: tc.model, Text: "Count the flowers."}
			must(t, s.RecordCallback(ctx, prompt))
			must(t, s.RecordCallback(ctx, Callback{Kind: "turn.completed", Turn: prompt.Turn, Text: "Four."}))
			before := history(t, c, s)
			exchanges := before.Attempt.Exchanges
			if len(exchanges) != 1 || exchanges[0].Disputed || exchanges[0].Request.Model != tc.model ||
				exchanges[0].Request.Value == nil || exchanges[0].Reply.Value == nil {
				t.Fatal("expected a retained prompt and reply before replay")
			}

			prompt.Model, prompt.Text = "claude-sonnet-4-6", tc.text
			err = s.RecordCallback(ctx, prompt)
			after := history(t, c, s)
			if tc.conflict {
				got := after.Attempt.Exchanges
				if !errors.Is(err, ErrConflict) || len(got) != 1 || !got[0].Disputed {
					t.Fatal("changed live message did not dispute the exchange", err)
				}
			} else {
				must(t, err)
				if !reflect.DeepEqual(after.Attempt.Exchanges, exchanges) || !reflect.DeepEqual(after.Entries, before.Entries) {
					t.Fatal("identical Sonnet replay changed the original receipts or exchange")
				}
			}
		})
	}
}

func TestSeedReviewModelConflicts(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	sel, row := selectedSeedReview(c)
	s, err := c.StageReview(ctx, event.Live(row.Client), row.Native, row.Call)
	must(t, err)
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	const opus, sonnet = "claude-opus-5-6", "claude-sonnet-4-6"
	must(t, s.RecordMessage(ctx, 1, row.Call, row.Dispatch, "request", row.Request.Kind, opus, row.Request.Text))
	must(t, s.RecordMessage(ctx, 1, row.Call, row.Dispatch, "reply", row.Reply.Kind, sonnet, row.Reply.Text))
	for _, tc := range []struct {
		name, requested, observed string
		disputed                  bool
	}{
		{"same models", opus, sonnet, false},
		{"requested disagreement", sonnet, sonnet, true},
		{"observed disagreement", opus, opus, true},
		{"unknown and absent", "unknown-alias", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := row
			item.Request.Model, item.Reply.Model = tc.requested, tc.observed
			b := importSeed(t, c, sel, item)
			h, err := c.SeedHistory(t.Context())
			must(t, err)
			if len(h.Records) != 1 || h.Records[0].Live != s.ID() || h.Records[0].Disputed != tc.disputed {
				t.Fatal("unexpected live model comparison")
			}
			must(t, c.ForgetSeed(t.Context(), b.ID))
		})
	}
	got := history(t, c, s).Attempt.Exchanges
	if len(got) != 1 || got[0].Disputed || got[0].Request.Model != opus || got[0].Reply.Model != sonnet {
		t.Fatal("import changed live model evidence")
	}

	row.Native = "another-review-run"
	row.Reply.Model = sonnet
	importSeed(t, c, sel, row)
	row.Reply.Model, row.Request.Text, row.Reply.Text = opus, "", ""
	importSeed(t, c, sel, row)
	h, err := c.SeedHistory(ctx)
	must(t, err)
	if len(h.Records) != 1 || len(h.Records[0].Copies) != 1 || !h.Records[0].Disputed || !h.Records[0].Copies[0].Disputed {
		t.Fatal("imported model disagreement disappeared when text was absent")
	}
}

func TestSeedReviewTurnStartConflict(t *testing.T) {
	ctx := t.Context()
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Conversations: true})
	must(t, err)
	sel, row := selectedSeedReview(c)
	s, err := c.StageReview(ctx, event.Live(row.Client), row.Native, row.Call)
	must(t, err)
	live(t, s, turn(1, 1, "turn.started"), LiveRef{})
	must(t, s.RecordMessage(ctx, 1, row.Call, row.Dispatch, "request", row.Request.Kind, "", row.Request.Text))
	must(t, s.RecordMessage(ctx, 1, row.Call, row.Dispatch, "reply", row.Reply.Kind, "", row.Reply.Text))
	b := importSeed(t, c, sel, row)
	if _, err := s.RecordLive(ctx, turn(1, 2, "turn.started"), LiveRef{}); !errors.Is(err, ErrConflict) {
		t.Fatal("expected disputed receipt", err)
	}
	checkLive := func() {
		t.Helper()
		exchanges := history(t, c, s).Attempt.Exchanges
		if len(exchanges) != 1 || !exchanges[0].Disputed {
			t.Fatal("live exchange lost its turn-start dispute")
		}
	}
	checkLive()
	h, err := c.SeedHistory(ctx)
	must(t, err)
	if len(h.Records) != 1 || h.Records[0].Live != s.ID() || !h.Records[0].Disputed ||
		h.Records[0].Reply.Value == nil || h.Records[0].Reply.Value.Text != row.Reply.Text {
		t.Fatal("import lost its live dispute or authorized content")
	}
	must(t, c.ForgetSeed(ctx, b.ID))
	checkLive()
}

func TestSeedGrantsAndBudget(t *testing.T) {
	ctx := t.Context()
	root := fixtureRepo(t)
	r := registry(t, dir(t))
	c, err := r.Enroll(ctx, root, Options{Capture: true, Conversations: true})
	must(t, err)
	denied := func(context.Context, SeedBatch) (SeedInput, error) {
		t.Fatal("unauthorized read")
		return SeedInput{}, nil
	}
	sel, row := selectedSeed(c, "codex-cli")
	wrong := sel
	wrong.Checkout = strings.Repeat("0", 64)
	if _, err := c.PreviewSeed(ctx, wrong, "one", denied); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	for _, revision := range []string{strings.Repeat("AB", 32), strings.Repeat("aB", 32)} {
		wrong = sel
		wrong.Revision = revision
		if _, err := c.PreviewSeed(ctx, wrong, "one", denied); !errors.Is(err, ErrDenied) {
			t.Fatal("noncanonical revision accepted", err)
		}
	}
	h, err := c.SeedHistory(ctx)
	must(t, err)
	if len(h.Batches) != 0 {
		t.Fatal("invalid selection created a batch")
	}
	var rows []SeedRow
	for n := int64(1); n <= 64; n++ {
		row.Turn = n
		rows = append(rows, row)
	}
	load := func(s SeedSelection, read SeedReader) error {
		b, err := c.PreviewSeed(ctx, s, "one", read)
		if err != nil {
			return err
		}
		_, err = c.ContinueSeed(ctx, b.ID, "one", 64, read)
		return err
	}
	must(t, load(sel, seedSource(rows...)))
	row.Turn++
	if !errors.Is(load(sel, seedSource(row)), ErrLimit) {
		t.Fatal("unbounded client")
	}
	other, record := selectedSeed(c, "claude-code")
	must(t, load(other, seedSource(record)))
	b, err := c.PreviewSeed(ctx, other, "one", seedSource(record))
	must(t, err)
	must(t, r.Disable(ctx, root, false))
	if _, err = c.ContinueSeed(ctx, b.ID, "one", 1, denied); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	c, err = r.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	if _, err = c.PreviewSeed(ctx, other, "one", denied); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	h, err = c.SeedHistory(ctx)
	must(t, err)
	if len(h.Records)+len(h.Batches) != 0 {
		t.Fatal("restored grant resurrected history")
	}
}
