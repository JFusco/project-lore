package journal

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
)

func TestLaterApplication(t *testing.T) {
	for _, tc := range []struct {
		name, client, advice, after, action, state string
		result                                     evidence.Outcome
	}{
		{"to_codex", "codex-cli", LayoutAdvice, "[\n  3\n]\n", "matched", "approved", evidence.Recovered},
		{"to_claude", "claude-code", LayoutAdvice, "[\n  3\n]\n", "matched", "approved", evidence.Recovered},
		{"gap", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"conflict", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"explicit_gap", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"terminal_conflict", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"exchange_conflict", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"exchange_replay", "codex-cli", PreserveEnding, "[\n  3\n]", "matched", "contradicted", evidence.Persisted},
		{"callback_gap", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"refused_callback", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"mixed_receipt_gap", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"opaque", "claude-code", PreserveEnding, "[\n  3\n]", "matched", "contradicted", evidence.Persisted},
		{"two_opaque", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"foreign_turn", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"different_target", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"shell", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"mcp", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"agent", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"search", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"read_write", "claude-code", PreserveEnding, "[\n  3\n]", "matched", "contradicted", evidence.Persisted},
		{"read_opaque", "claude-code", PreserveEnding, "[\n  3\n]", "matched", "contradicted", evidence.Persisted},
		{"extra_write", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"call_error", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"call_denied", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"call_interrupted", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"call_ok", "claude-code", PreserveEnding, "[\n  3\n]", "matched", "contradicted", evidence.Persisted},
		{"process_running", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"process_failed", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"receiver_failed", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"receiver_interrupted", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"reconciled", "codex-cli", PreserveEnding, "[\n  3\n]", "matched", "contradicted", evidence.Persisted},
		{"contradiction", "claude-code", PreserveEnding, "[\n  3\n]", "matched", "contradicted", evidence.Persisted},
		{"unlaunched_edit_receipt", "codex-cli", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"launched_without_witness", "claude-code", PreserveEnding, "[\n  3\n]", "unknown", "approved", evidence.Persisted},
		{"wrong_rule", "codex-cli", LayoutAdvice, "[3]\n", "different", "approved", evidence.Persisted},
		{"different_data", "codex-cli", LayoutAdvice, "[4]\n", "unknown", "approved", evidence.Inconclusive},
		{"unchanged", "claude-code", LayoutAdvice, "[3]", "unknown", "approved", evidence.Unchanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, location := t.Context(), dir(t)
			c, rule, old := deliveryFixture(t, location)
			d, err := c.ReviewDetail(ctx, old.Group)
			must(t, err)
			l, err := c.Decide(ctx, d.ID, Decision{"replace", d.Review, tc.advice})
			must(t, err)
			if strings.HasPrefix(tc.name, "exchange_") {
				c, err = c.registry.Enroll(ctx, c.root, Options{Capture: true, Handoff: true, Injection: true, Conversations: true})
				must(t, err)
			}
			r, err := c.StartReceiver(ctx, tc.client, "root")
			must(t, err)
			text, delivery, err := r.First(ctx, "turn", Intent{Rules: []PromptRule{rule}}, inline)
			must(t, err)
			if _, err = delivery.PrepareOutcome(ctx, "new"); !errors.Is(err, ErrReview) {
				t.Fatal("unwitnessed", err)
			}
			must(t, delivery.Confirm(ctx, FirstRequest{Client: tc.client, Native: "root", Turn: "turn", Context: text, Copies: 1, BeforeAction: true, Number: 1}))
			if _, err = delivery.PrepareOutcome(ctx, "1"); !errors.Is(err, ErrReview) {
				t.Fatal("source task reused", err)
			}
			ticket, err := delivery.PrepareOutcome(ctx, "new")
			must(t, err)
			if _, err = delivery.PrepareOutcome(ctx, "another"); err == nil {
				t.Fatal("second attribution")
			}
			stream := codexEdit
			if tc.client == "claude-code" {
				stream = claudeEdit
			}
			if tc.name == "read_write" || tc.name == "read_opaque" {
				lines := strings.Split(claudeEdit, "\n")
				read := strings.ReplaceAll(strings.Join(lines[1:3], "\n"), `"x"`, `"reader"`)
				stream = strings.Replace(claudeEdit, "\n", "\n"+strings.Replace(read, "Edit", "Read", 1)+"\n", 1)
			}
			stream = strings.ReplaceAll(stream, `"a"`, `"root"`)
			stream = strings.ReplaceAll(stream, "state", rule.Condition.Path)
			digest := sha256.Sum256([]byte(tc.after))
			var native NativeEdit
			if tc.name == "unlaunched_edit_receipt" {
				copyOfTicket := ticket
				launchCtx, cancel := context.WithCancel(ctx)
				cancel()
				if _, err := ticket.BeginLaunch(launchCtx); !errors.Is(err, context.Canceled) {
					t.Fatal("canceled launch", err)
				}
				if _, err := copyOfTicket.WitnessEdit([]byte(stream), "/work", digest); !errors.Is(err, ErrCheck) {
					t.Fatal("witness after canceled launch", err)
				}
				if _, err := copyOfTicket.BeginLaunch(ctx); !errors.Is(err, ErrDenied) {
					t.Fatal("replayed canceled launch", err)
				}
			} else {
				_, err = ticket.BeginLaunch(ctx)
				must(t, err)
				if tc.name != "launched_without_witness" {
					native, err = ticket.WitnessEdit([]byte(stream), "/work", digest)
					must(t, err)
				}
			}
			switch tc.name {
			case "explicit_gap":
				s := delivery.session
				live(t, s, turn(1, 1, "turn.started"), LiveRef{})
				live(t, s, turn(2, 1, "gap"), LiveRef{})
				live(t, s, turn(3, 1, "turn.completed"), LiveRef{})
			case "terminal_conflict":
				s := delivery.session
				live(t, s, turn(1, 1, "turn.started"), LiveRef{})
				live(t, s, turn(2, 1, "turn.completed"), LiveRef{})
				live(t, s, turn(3, 1, "turn.failed"), LiveRef{})
			case "exchange_conflict", "exchange_replay":
				s := delivery.session
				start := Callback{Turn: "turn", Kind: "turn.started", Text: "Synthetic A"}
				must(t, s.RecordCallback(ctx, start))
				if tc.name == "exchange_conflict" {
					start.Text = "Synthetic B"
					if err := s.RecordCallback(ctx, start); !errors.Is(err, ErrConflict) {
						t.Fatal("conflicting request", err)
					}
					x := history(t, c, s).Attempt.Exchanges
					if len(x) != 1 || x[0].Request.State != "disputed" {
						t.Fatal("missing request dispute")
					}
				} else {
					must(t, s.RecordCallback(ctx, start))
					must(t, s.RecordCallback(ctx, Callback{Turn: "turn", Kind: "turn.completed"}))
					h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
					must(t, err)
					if h.State != "offer" || h.Progress == nil {
						t.Fatal("withheld a clean handoff")
					}
				}
			case "callback_gap":
				s := delivery.session
				missing := Callback{Kind: "call.returned", Turn: "unknown", Result: "error", Ref: LiveRef{Reference: Reference{Item: "lost"}}}
				if err := s.RecordCallback(ctx, missing); !errors.Is(err, ErrGap) {
					t.Fatal("missing turn start", err)
				}
				if entries, err := s.Read(ctx); err != nil || len(entries) != 0 {
					t.Fatal("invented an observation", err)
				}
				must(t, s.RecordCallback(ctx, Callback{Turn: "turn", Kind: "turn.started"}))
				must(t, s.RecordCallback(ctx, Callback{Turn: "turn", Kind: "turn.completed"}))
				if h := history(t, c, s); !h.Attempt.Gap || len(h.Entries) != 2 {
					t.Fatal("lost permanent gap or changed cursor")
				}
				h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
				must(t, err)
				if h.State != "recovery" || h.Progress != nil {
					t.Fatal("offered progress after a missing callback")
				}
			case "refused_callback":
				s := delivery.session
				end := turn(2, 1, "turn.completed")
				if _, err := s.RecordLive(ctx, end, LiveRef{}); !errors.Is(err, ErrGap) {
					t.Fatal("missing numbered start", err)
				}
				if err := s.RecordCallback(ctx, Callback{Turn: "turn", Kind: "turn.failed"}); !errors.Is(err, ErrGap) {
					t.Fatal("adverse callback without a position", err)
				}
				live(t, s, turn(1, 1, "turn.started"), LiveRef{})
				live(t, s, end, LiveRef{})
				if h := history(t, c, s); !h.Attempt.Gap || len(h.Entries) != 2 {
					t.Error("numbered replay masked a refused callback")
				}
			case "mixed_receipt_gap":
				s := delivery.session
				if added, err := s.RecordLive(ctx, turn(2, 1, "turn.failed"), LiveRef{}); added || !errors.Is(err, ErrGap) {
					t.Fatal("numbered failure without its prefix", added, err)
				}
				for _, kind := range []string{"turn.started", "turn.completed"} {
					if err := s.RecordCallback(ctx, Callback{Turn: "turn", Kind: kind}); !errors.Is(err, ErrGap) {
						t.Error("callback at a missing numbered position", kind, err)
					}
				}
				if h := history(t, c, s); !h.Attempt.Gap || len(h.Entries) != 0 {
					t.Error("callback advanced the cursor or cleared the numbered gap")
				}
				h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
				if !errors.Is(err, ErrDenied) || h.Progress != nil {
					t.Error("handoff with a missing numbered prefix", h.State, err)
				}
			case "opaque", "two_opaque", "foreign_turn", "different_target", "shell", "mcp", "agent", "search", "read_write", "read_opaque", "extra_write":
				s, turnID := delivery.session, "turn"
				ops := []string{tc.name}
				switch tc.name {
				case "foreign_turn":
					turnID, ops = "other", nil
				case "opaque":
					ops = []string{"unsupported"}
				case "two_opaque", "read_opaque":
					ops = []string{"unsupported", "unsupported"}
				case "extra_write":
					ops = []string{"write", "write"}
				case "different_target":
					ops = []string{"write"}
				case "read_write":
					ops = []string{"read", "write"}
				}
				must(t, s.RecordCallback(ctx, Callback{Turn: turnID, Kind: "turn.started"}))
				for i, op := range ops {
					ref := LiveRef{Reference: Reference{Item: []string{"first", "second"}[i]}}
					if op == "write" || op == "read" || op == "search" || op == "mcp" {
						ref.Target = rule.Condition.Path
					}
					if tc.name == "different_target" {
						ref.Target = "different.txt"
					}
					must(t, s.RecordCallback(ctx, Callback{Turn: turnID, Kind: "call.started", Op: op, Ref: ref}))
					ref.Target = ""
					must(t, s.RecordCallback(ctx, Callback{Turn: turnID, Kind: "call.returned", Result: "ok", Ref: ref}))
				}
				must(t, s.RecordCallback(ctx, Callback{Turn: turnID, Kind: "turn.completed"}))
			case "call_error", "call_denied", "call_interrupted", "call_ok", "process_running", "process_failed":
				s := delivery.session
				live(t, s, turn(1, 1, "turn.started"), LiveRef{})
				start := turn(2, 1, "call.started")
				start.Op = "write"
				ref := LiveRef{Reference: Reference{Item: "edit", Target: rule.Condition.Path}}
				live(t, s, start, ref)
				reply := turn(3, 1, "call.returned")
				reply.Owner = 1
				switch tc.name {
				case "call_denied":
					reply.Kind = "permission.denied"
				case "process_running":
					reply.Kind = "process.running"
				case "process_failed":
					reply.Kind, reply.Exit = "process.exited", new(1)
				default:
					reply.Result = strings.TrimPrefix(tc.name, "call_")
				}
				live(t, s, reply, LiveRef{Reference: Reference{Item: "edit"}})
				live(t, s, turn(4, 1, "turn.completed"), LiveRef{})
			case "receiver_failed", "receiver_interrupted":
				s := delivery.session
				live(t, s, turn(1, 1, "turn.started"), LiveRef{})
				live(t, s, turn(2, 1, "turn."+strings.TrimPrefix(tc.name, "receiver_")), LiveRef{})
			case "gap", "reconciled", "conflict":
				s := delivery.session
				live(t, s, turn(1, 1, "turn.started"), LiveRef{})
				last := turn(3, 1, "turn.completed")
				if _, err := s.RecordLive(ctx, last, LiveRef{}); !errors.Is(err, ErrGap) {
					t.Fatal(err)
				}
				if tc.name != "gap" {
					start := turn(2, 1, "call.started")
					start.Op = "write"
					ref := LiveRef{Reference: Reference{Item: "write", Target: "state.txt"}}
					live(t, s, start, ref)
					live(t, s, last, LiveRef{})
					if tc.name == "conflict" {
						ref.Target = "different.txt"
						if _, err := s.RecordLive(ctx, start, ref); !errors.Is(err, ErrConflict) {
							t.Fatal(err)
						}
					}
				}
			}
			edit := editFixture(t, ticket, tc.after)
			edit.Native = native
			got, err := ticket.Verify(ctx, edit)
			must(t, err)
			if got != tc.result {
				t.Fatal(got)
			}
			if _, err = c.ReviewDetail(ctx, d.ID); err == nil {
				t.Fatal("child grant advanced")
			}
			must(t, c.registry.Close())
			reg := registry(t, location)
			c, err = reg.Enroll(ctx, c.root, Options{Capture: true, Injection: true})
			must(t, err)
			detail, err := c.ReviewDetail(ctx, d.ID)
			must(t, err)
			if len(detail.Support) != 2 || len(detail.Failures) != 0 || len(detail.Cases) != 3 || len(detail.Reviewed) != 2 || detail.State != tc.state {
				t.Fatal("receiver changed support or state", detail.State, len(detail.Cases))
			}
			item := detail.Cases[2]
			want := Application{Lesson: l.ID, Receiver: delivery.SessionID(), Version: 2, Action: tc.action, State: tc.state}
			if item.Application == nil || *item.Application != want || item.Client != tc.client || item.Outcome != string(got) {
				t.Fatal("review lost trail", item)
			}
			rows, _, err := c.Recent(ctx)
			must(t, err)
			if len(rows) == 0 || rows[0].Repair == nil || rows[0].Repair.Outcome != string(got) ||
				rows[0].Repair.Application == nil || *rows[0].Repair.Application != want {
				t.Fatal("repair lost trail")
			}
			t.Logf("v%d -> %s . action %s . check %s . %s . support %d", l.Revision, item.Client, tc.action, got, detail.State, len(detail.Support))
			commitReviewState(t, c.root, "[5]")
			c, err = reg.Enroll(ctx, c.root, Options{Capture: true, Injection: true})
			must(t, err)
			next, err := c.StartReceiver(ctx, tc.client, "next")
			must(t, err)
			body, _, err := next.First(ctx, "next", Intent{Rules: []PromptRule{rule}}, inline)
			must(t, err)
			if (body == "") != (tc.state == "contradicted") {
				t.Fatal("unexpected next delivery")
			}
			must(t, c.ForgetLesson(ctx, l.ID))
			var n int
			must(t, reg.j.db.QueryRow("SELECT count(*) FROM applications").Scan(&n))
			if n != 0 {
				t.Fatal("orphan attribution")
			}
			if tc.name == "callback_gap" {
				must(t, reg.Forget(ctx, c.root))
				must(t, reg.j.db.QueryRow("SELECT count(*) FROM receiver_gaps").Scan(&n))
				if n != 0 {
					t.Fatal("retained missing callback after forgetting receiver")
				}
			}
		})
	}
	t.Run("gap_retention", func(t *testing.T) {
		ctx, r := t.Context(), registry(t, dir(t))
		c, err := r.Enroll(ctx, fixtureRepo(t), Options{Capture: true, Injection: true})
		must(t, err)
		now := time.Now()
		r.now = func() time.Time { return now }
		r.limit = 512
		old, err := c.StartReceiver(ctx, "codex-cli", "first")
		must(t, err)
		now = now.Add(time.Second)
		newer, err := c.StartReceiver(ctx, "codex-cli", "second")
		must(t, err)
		for range 2 {
			err = newer.session.RecordCallback(ctx, Callback{Turn: "lost", Kind: "turn.completed"})
			if !errors.Is(err, ErrGap) {
				t.Fatal(err)
			}
			if entries, err := newer.session.Read(ctx); err != nil || len(entries) != 0 {
				t.Fatal("unexpected gap cursor", err)
			}
			var gaps int
			must(t, r.j.db.QueryRow("SELECT count(*) FROM receiver_gaps WHERE session=?", newer.session.id).Scan(&gaps))
			if gaps != 1 {
				t.Fatal("wrong gap count", gaps)
			}
		}
		if _, err := old.session.Read(ctx); err == nil {
			t.Fatal("old receiver survived gap retention")
		}
	})
	t.Run("exact_file_conflict", func(t *testing.T) {
		ctx := t.Context()
		reg, root := registry(t, dir(t)), fixtureRepo(t)
		plan := markerPlan()
		plan.Condition.Prerequisite = "profile.txt"
		for i, initial := range []string{"first failure", "second failure"} {
			c := repairBase(t, reg, root, initial)
			plan.Task = initial
			plan.Client = []string{"codex-cli", "claude-code"}[i]
			ticket, err := c.PrepareRepair(ctx, plan)
			must(t, err)
			got, err := ticket.Verify(ctx, editFixture(t, ticket, plan.Condition.Expected))
			must(t, err)
			if got != evidence.Recovered {
				t.Fatal(got)
			}
		}
		commitReviewState(t, root, "later failure")
		opts := Options{Capture: true, Injection: true}
		c, err := reg.Enroll(ctx, root, opts)
		must(t, err)
		drafts, err := c.Drafts(ctx, 0, false)
		must(t, err)
		if len(drafts) != 1 {
			t.Fatal("missing exact-file draft")
		}
		d, err := c.ReviewDetail(ctx, drafts[0].ID)
		must(t, err)
		_, err = c.Decide(ctx, d.ID, Decision{"approve", d.Review, d.Suggestion})
		must(t, err)
		intent := Intent{Rules: []PromptRule{{Check: ExactFile, Condition: plan.Condition}}}
		first := func(c Checkout, native string) (string, Delivery) {
			t.Helper()
			r, err := c.StartReceiver(ctx, "codex-cli", native)
			must(t, err)
			body, delivery, err := r.First(ctx, "first", intent, inline)
			must(t, err)
			return body, delivery
		}
		body, delivery := first(c, "exposed")
		if body == "" {
			t.Fatal("approved exact-file lesson was withheld before conflict")
		}
		must(t, delivery.Confirm(ctx, FirstRequest{Client: "codex-cli", Native: "exposed", Turn: "first", Context: body, Copies: 1, BeforeAction: true, Number: 1}))
		plan.Client, plan.Task, plan.Origin = "codex-cli", "later task", "exposed"
		ticket, err := c.PrepareRepair(ctx, plan)
		must(t, err)
		got, err := ticket.Verify(ctx, editFixture(t, ticket, "still failing"))
		must(t, err)
		if got != evidence.Persisted {
			t.Fatal(got)
		}
		c, err = reg.Enroll(ctx, root, opts)
		must(t, err)
		if body, _ = first(c, "fresh"); body != "" {
			t.Fatal("delivered conflicting exact-file advice")
		}
	})
}

func TestLateAttribution(t *testing.T) {
	ctx := t.Context()
	c, rule, l := deliveryFixture(t, dir(t))
	d, err := c.ReviewDetail(ctx, l.Group)
	must(t, err)
	_, err = c.Decide(ctx, d.ID, Decision{"replace", d.Review, LayoutAdvice})
	must(t, err)
	r, err := c.StartReceiver(ctx, "codex-cli", "root")
	must(t, err)
	text, delivery, err := r.First(ctx, "turn", Intent{Rules: []PromptRule{rule}}, inline)
	must(t, err)
	must(t, delivery.Confirm(ctx, FirstRequest{Client: "codex-cli", Native: "root", Turn: "turn", Context: text, Copies: 1, BeforeAction: true, Number: 1}))
	s, err := c.OpenCallback(ctx, event.Live("codex-cli"), "root", false)
	must(t, err)
	must(t, s.RecordCallback(ctx, Callback{Kind: "turn.started", Turn: "turn"}))
	if _, err = delivery.PrepareOutcome(ctx, "late"); !errors.Is(err, ErrReview) {
		t.Fatal("retrospective attribution", err)
	}
}
