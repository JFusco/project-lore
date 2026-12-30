package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var inline = EnvelopePolicy{Limit: 1100, Inline: true}

func deliveryFixture(t *testing.T, location string) (Checkout, PromptRule, Lesson) {
	t.Helper()
	ctx := t.Context()
	reg, root := registry(t, location), fixtureRepo(t)
	var c Checkout
	q := Condition{Path: "state.txt", Goal: "Format the record.", Prerequisite: "profile.txt"}
	for i, client := range []string{"codex-cli", "claude-code"} {
		n := string(rune('1' + i))
		c = repairBase(t, reg, root, "["+n+"]")
		p := RepairPlan{Client: client, Task: n, Origin: "independent", Check: JSONLayout, Condition: q}
		ticket, err := c.PrepareRepair(ctx, p)
		must(t, err)
		outcome, err := ticket.Verify(ctx, editFixture(t, ticket, "[\n  "+n+"\n]\n"))
		must(t, err)
		if outcome != evidence.Recovered {
			t.Fatal(outcome)
		}
	}
	commitReviewState(t, root, "[3]")
	c, err := reg.Enroll(ctx, root, Options{Capture: true, Injection: true, Handoff: true})
	must(t, err)
	drafts, err := c.Drafts(ctx, 0, false)
	must(t, err)
	if len(drafts) != 1 {
		t.Fatal("missing pending draft")
	}
	d, err := c.ReviewDetail(ctx, drafts[0].ID)
	must(t, err)
	lesson, err := c.Decide(ctx, d.Draft.ID, Decision{"approve", d.Draft.Review, "Keep layout consistent."})
	must(t, err)
	return c, PromptRule{JSONLayout, q}, lesson
}

func TestFirstRequest(t *testing.T) {
	ctx, location := t.Context(), dir(t)
	c, rule, old := deliveryFixture(t, location)
	for _, client := range []string{"codex-cli", "claude-code"} {
		r, err := c.StartReceiver(ctx, client, "root")
		must(t, err)
		if _, err = c.StartReceiver(ctx, client, "root"); err == nil {
			t.Fatal("duplicate root")
		}
		if client == "codex-cli" {
			d, err := c.ReviewDetail(ctx, old.Group)
			must(t, err)
			old, err = c.Decide(ctx, old.Group, Decision{"replace", d.Draft.Review, "Keep the original keys."})
			must(t, err)
		}
		text, d, err := r.First(ctx, "first", Intent{Rules: []PromptRule{rule}}, inline)
		must(t, err)
		var e envelope
		must(t, json.Unmarshal([]byte(text), &e))
		if len(e.Advice) != 1 || e.Advice[0] != (promptAdvice{old.ID, 2, old.Advice}) || strings.Contains(text, rule.Condition.Path) {
			t.Fatal("wrong advice")
		}
		if got, _, err := r.First(ctx, "next", Intent{Rules: []PromptRule{rule}}, inline); err == nil || got != "" {
			t.Fatal("second attempt")
		}
		s, err := c.OpenCallback(ctx, event.Live(client), "root", false)
		must(t, err)
		st := history(t, c, s).Attempt.Prompt
		if s.ID() != d.SessionID() || st == nil || st.Confirmed || st.State != "context" || len(st.Lessons) != 1 || !st.Lessons[0].Sent {
			t.Fatal("unobserved receipt", st)
		}
		p := FirstRequest{Client: client, Native: "root", Turn: "first", Number: 1, Copies: 1, BeforeAction: true, Context: text}
		for _, change := range []func(*FirstRequest){
			func(v *FirstRequest) { v.Copies = 2 }, func(v *FirstRequest) { v.Number = 2 }, func(v *FirstRequest) { v.BeforeAction = false },
			func(v *FirstRequest) { v.Native = "foreign" }, func(v *FirstRequest) { v.Client = "other" }, func(v *FirstRequest) { v.Context += "." }, func(v *FirstRequest) { v.Turn = "other" },
		} {
			bad := p
			change(&bad)
			if d.Confirm(ctx, bad) == nil {
				t.Fatal("unqualified receipt")
			}
		}
		if client == "codex-cli" {
			must(t, d.Confirm(ctx, p))
			if d.Confirm(ctx, p) == nil {
				t.Fatal("confirmation replay")
			}
		} else {
			must(t, s.RecordCallback(ctx, Callback{Kind: "turn.started", Turn: "first"}))
			if d.Confirm(ctx, p) == nil {
				t.Fatal("late confirmation")
			}
		}
	}
	must(t, c.registry.Close())
	reg := registry(t, location)
	c, err := reg.Resolve(ctx, c.root)
	must(t, err)
	for _, client := range []string{"codex-cli", "claude-code"} {
		s, err := c.OpenCallback(ctx, event.Live(client), "root", false)
		must(t, err)
		if history(t, c, s).Attempt.Prompt.Confirmed != (client == "codex-cli") {
			t.Fatal("receipt lost or invented")
		}
	}
	must(t, c.ForgetLesson(ctx, old.ID))
	var n int
	must(t, reg.j.db.QueryRow("SELECT count(*) FROM prompt_lessons").Scan(&n))
	if n != 0 {
		t.Fatal("retained selection")
	}
	must(t, reg.Forget(ctx, c.root))
	must(t, reg.j.db.QueryRow("SELECT count(*) FROM first_requests").Scan(&n))
	if n != 0 {
		t.Fatal("retained receiver")
	}
}

func TestDeliveryGates(t *testing.T) {
	ctx := t.Context()
	c, rule, l := deliveryFixture(t, dir(t))
	attempt := func(key string, rules []PromptRule, policy EnvelopePolicy) (string, *PromptStatus) {
		r, err := c.StartReceiver(ctx, "claude-code", key)
		must(t, err)
		text, _, err := r.First(ctx, "one", Intent{Rules: rules}, policy)
		must(t, err)
		return text, history(t, c, r.session).Attempt.Prompt
	}
	rules := []PromptRule{rule}
	if text, status := attempt("unrelated", nil, inline); text != "" || status.State != "empty" {
		t.Fatal("unrelated context")
	}
	text, status := attempt("inline", rules, inline)
	var e envelope
	must(t, json.Unmarshal([]byte(text), &e))
	if len(e.Advice) != 1 || e.Advice[0] != (promptAdvice{l.ID, l.Revision, l.Advice}) ||
		status.State != "context" || len(status.Lessons) != 1 || status.Lessons[0] != (PromptVersion{ID: l.ID, Version: l.Revision, Sent: true}) {
		t.Fatal("inline fixture advice was not sent")
	}
	text, status = attempt("reference", rules, EnvelopePolicy{Limit: inline.Limit})
	e = envelope{}
	must(t, json.Unmarshal([]byte(text), &e))
	if len(e.Advice) != 0 || strings.Contains(text, l.Advice) ||
		status.State != "reference" || len(status.Lessons) != 1 || status.Lessons[0] != (PromptVersion{ID: l.ID, Version: l.Revision}) {
		t.Fatal("unsafe role")
	}
	other := rule
	other.Condition.Prerequisite = ""
	if text, _ := attempt("mismatch", []PromptRule{other}, inline); text != "" {
		t.Fatal("wrong prerequisite")
	}
	if _, err := c.StartReceiver(ctx, "codex-desktop", "unsupported"); err == nil {
		t.Fatal("unqualified client")
	}
	r, err := c.StartReceiver(ctx, "claude-code", "busy")
	must(t, err)
	must(t, c.Suspend(ctx, l.ID))
	if text, _, err := r.First(ctx, "one", Intent{Rules: rules}, inline); err != nil || text != "" {
		t.Fatal("suspended", err)
	}
	r, err = c.StartReceiver(ctx, "codex-cli", "paused")
	must(t, err)
	must(t, c.registry.Disable(ctx, c.root, false))
	if text, _, err := r.First(ctx, "one", Intent{Rules: rules}, inline); err == nil || text != "" {
		t.Fatal("revoked")
	}
}

func TestReceiverHandoff(t *testing.T) {
	ctx := t.Context()
	c, s := handoffFixture(t, dir(t), "turn.completed")
	h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
	must(t, err)
	client := "claude-code"
	r, err := c.StartReceiver(ctx, client, "receiver")
	must(t, err)
	prebound, err := c.OpenCallback(ctx, event.Live(client), "receiver", false)
	must(t, err)
	i := Intent{Resume: &Progress{Goal: repair.Goal, Focus: repair.Focus}}
	text, d, err := r.First(ctx, "request", i, inline)
	must(t, err)
	var e envelope
	must(t, json.Unmarshal([]byte(text), &e))
	if e.Offer == nil || e.Offer.Progress == nil || *e.Offer.Progress != repair || e.Offer.Task != h.Task || !strings.Contains(text, "Continue") {
		t.Fatal("missing failure context")
	}
	if err := prebound.RecordCallback(ctx, Callback{Kind: "turn.started", Turn: "early"}); !errors.Is(err, ErrDenied) {
		t.Fatal("capture before Continue", err)
	}
	// An out-of-order terminal used to invalidate the checkpoint even
	// though this callback was refused. Continue below must still work.
	if err := prebound.RecordCallback(ctx, Callback{Kind: "turn.completed", Turn: "missing"}); !errors.Is(err, ErrDenied) {
		t.Fatal("terminal before Continue", err)
	}
	var positions int
	must(t, c.registry.j.db.QueryRowContext(ctx, "SELECT count(*) FROM callback_positions WHERE session=?", prebound.ID()).Scan(&positions))
	if positions != 0 {
		t.Fatal("denied callback left a position")
	}
	for _, e := range []event.Event{turn(1, 1, "turn.started"), turn(3, 1, "turn.completed")} {
		if inserted, err := prebound.RecordLive(ctx, e, LiveRef{}); inserted || !errors.Is(err, ErrDenied) {
			t.Fatalf("recorded or failed to deny direct event %d before Continue: %v", e.Seq, err)
		}
	}
	var high, current, observations int
	must(t, c.registry.j.db.QueryRowContext(ctx, `SELECT high,turn,(SELECT count(*) FROM observations o WHERE o.session=a.session)
 FROM attempts a WHERE a.session=?`, prebound.ID()).Scan(&high, &current, &observations))
	if high != 0 || current != 0 || observations != 0 {
		t.Fatalf("denied live event changed high=%d, turn=%d or observations=%d", high, current, observations)
	}
	for _, start := range []bool{true, false} {
		if _, err = c.OpenCallback(ctx, event.Live(client), "receiver", start); err == nil {
			t.Fatal("premature receiver")
		}
	}
	l := Launch{h.Task, h.Generation, client}
	if _, err := c.DecideHandoff(ctx, l, true); !errors.Is(err, ErrDenied) {
		t.Fatal("prepared offer allowed Continue without first-request confirmation", err)
	}
	must(t, d.Confirm(ctx, FirstRequest{Client: client, Native: "receiver", Turn: "request", Number: 1, Copies: 1, BeforeAction: true, Context: text}))
	receiver, err := c.DecideHandoff(ctx, l, true)
	must(t, err)
	bound, err := c.OpenCallback(ctx, event.Live(client), "receiver", true)
	must(t, err)
	if bound.ID() != d.SessionID() || receiver.ID() != bound.ID() || history(t, c, bound).Attempt.Task != h.Task {
		t.Fatal("lost lineage")
	}
	if msg, err := d.Recheck(ctx, "receiver"); err != nil || msg != "" {
		t.Fatal("duplicate offer", err)
	}
	must(t, bound.RecordCallback(ctx, Callback{Kind: "turn.started", Turn: "continued"}))
	entries, err := bound.Read(ctx)
	must(t, err)
	if len(entries) != 1 || entries[0].Event.Seq != 1 || entries[0].Event.Turn != 1 {
		t.Fatal("accepted start did not establish the first position", entries)
	}
	late := Callback{Kind: "call.started", Turn: "early", Op: "read", Ref: LiveRef{Reference: Reference{Item: "late"}}}
	if err := bound.RecordCallback(ctx, late); err != errMissingPrefix {
		t.Fatal("refused turn supplied a prefix", err)
	}
}

func TestReceiverChanges(t *testing.T) {
	for _, scenario := range []string{"drift", "busy", "after", "several", "advanced", "late", "unknown", "overflow"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := t.Context()
			var c Checkout
			var s Session
			var rules []PromptRule
			if scenario == "overflow" {
				var rule PromptRule
				c, rule, _ = deliveryFixture(t, dir(t))
				rules = []PromptRule{rule}
				var err error
				s, err = c.OpenCallback(ctx, event.Live("codex-cli"), "sender", true)
				must(t, err)
				for _, kind := range []string{"turn.started", "turn.completed"} {
					must(t, s.RecordCallback(ctx, Callback{Kind: kind, Turn: "a"}))
				}
			} else {
				c, s = handoffFixture(t, dir(t), "turn.completed")
			}
			h, err := c.SaveHandoff(ctx, s.ID(), 0, repair, true)
			must(t, err)
			extra := map[string]int{"several": 1, "overflow": 64}[scenario]
			for n := range extra {
				other, err := c.OpenCallback(ctx, event.Live("codex-cli"), "sender-"+strconv.Itoa(n), true)
				must(t, err)
				for _, kind := range []string{"turn.started", "turn.completed"} {
					must(t, other.RecordCallback(ctx, Callback{Kind: kind, Turn: "a"}))
				}
				_, err = c.SaveHandoff(ctx, other.ID(), 0, repair, true)
				must(t, err)
			}
			r, err := c.StartReceiver(ctx, "claude-code", "new")
			must(t, err)
			drift := func() { must(t, os.WriteFile(filepath.Join(c.root, "extra"), []byte("late"), 0600)) }
			p := Progress{Goal: repair.Goal, Focus: repair.Focus}
			switch scenario {
			case "unknown", "overflow":
				p = Progress{Goal: "test", Focus: "api"}
			case "drift":
				drift()
			case "advanced":
				_, err = c.SaveHandoff(ctx, s.ID(), 1, repair, true)
				must(t, err)
			case "late":
				must(t, r.session.RecordCallback(ctx, Callback{Turn: "early", Kind: "turn.started"}))
			case "busy":
				tx, err := c.registry.j.db.BeginTx(ctx, nil)
				must(t, err)
				defer tx.Rollback()
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 50*time.Millisecond)
				defer cancel()
			}
			text, d, err := r.First(ctx, "new", Intent{Resume: &p}, inline)
			if scenario == "late" || scenario == "busy" {
				if err == nil || text != "" {
					t.Fatal("late or blocking delivery")
				}
				return
			}
			must(t, err)
			if scenario == "unknown" || scenario == "overflow" {
				if text != "" || history(t, c, r.session).Attempt.Prompt.State != "empty" {
					t.Fatal("unrelated checkpoint produced a response")
				}
				var offers int
				must(t, c.registry.j.db.QueryRowContext(ctx, "SELECT count(*) FROM handoff_launches WHERE session=?", r.session.ID()).Scan(&offers))
				if offers != 0 {
					t.Fatal("unrelated checkpoint reserved an offer")
				}
				if scenario == "overflow" {
					r, err := c.StartReceiver(ctx, "claude-code", "matching")
					must(t, err)
					p := Progress{Goal: repair.Goal, Focus: repair.Focus}
					text, _, err := r.First(ctx, "new", Intent{Resume: &p, Rules: rules}, inline)
					must(t, err)
					var e envelope
					must(t, json.Unmarshal([]byte(text), &e))
					status := history(t, c, r.session).Attempt.Prompt
					if !strings.Contains(e.Notice, "Ask the operator to select a task") || e.Offer != nil || len(e.Advice) != 0 ||
						status.State != "choose" || len(status.Lessons) != 0 {
						t.Fatal("matching overflow did not withhold advice for operator choice")
					}
					must(t, c.registry.j.db.QueryRowContext(ctx, "SELECT count(*) FROM handoff_launches WHERE session=?", r.session.ID()).Scan(&offers))
					if offers != 0 {
						t.Fatal("matching overflow reserved an offer")
					}
				}
				return
			}
			if scenario == "after" {
				drift()
				text, err = d.Recheck(ctx, "new")
				must(t, err)
				if msg, err := d.Recheck(ctx, "new"); err != nil || msg != "" {
					t.Fatal("duplicate recovery", err)
				}
			}
			if strings.Contains(text, "reported_failures") || !strings.Contains(strings.ToLower(text), map[bool]string{true: "multiple", false: "recove"}[scenario == "several"]) {
				t.Fatal(text)
			}
			if _, err := c.DecideHandoff(ctx, Launch{h.Task, h.Generation, "claude-code"}, true); !errors.Is(err, ErrDenied) {
				t.Fatal("continued", err)
			}
		})
	}
}

func TestReceiverContention(t *testing.T) {
	location := dir(t)
	c, _ := handoffFixture(t, location, "turn.completed")
	other := registry(t, location)
	tx, err := other.j.db.BeginTx(t.Context(), nil)
	must(t, err)
	defer tx.Rollback()
	var prior int
	must(t, c.registry.j.db.QueryRow("PRAGMA busy_timeout").Scan(&prior))
	const budget = 100 * time.Millisecond
	started := time.Now()
	ctx, cancel := context.WithTimeout(t.Context(), budget)
	r, err := c.StartReceiver(ctx, "codex-cli", "contention")
	cancel()
	elapsed := time.Since(started)
	// Allow a small scheduling margin when running with the race detector.
	if err == nil || r != nil || elapsed > budget+25*time.Millisecond {
		t.Fatalf("busy registry did not fail closed within budget: %v, %v", elapsed, err)
	}
	t.Log("busy response", elapsed)
	var restored int
	must(t, c.registry.j.db.QueryRow("PRAGMA busy_timeout").Scan(&restored))
	if prior != restored {
		t.Fatal("changed busy policy")
	}

	released := make(chan error, 1)
	timer := time.AfterFunc(200*time.Millisecond, func() { released <- tx.Rollback() })
	defer timer.Stop()
	ctx, cancel = context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	_, err = c.StartReceiver(ctx, "codex-cli", "contention")
	must(t, <-released)
	must(t, err)

	t.Run("commit", func(t *testing.T) {
		src := event.Live("codex-cli")
		s, err := c.OpenCallback(t.Context(), src, "blocked-commit", true)
		must(t, err)
		dispatch := c.dispatchKey(src, "hook:blocked-commit")
		reader, err := other.j.db.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
		must(t, err)
		defer reader.Rollback()
		var n int
		must(t, reader.QueryRowContext(t.Context(), "SELECT count(*) FROM first_requests").Scan(&n))

		const budget = 500 * time.Millisecond
		started := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), budget)
		defer cancel()
		err = c.registry.update(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, "INSERT INTO first_requests(session,dispatch,state) VALUES(?,?,'pending')", s.ID(), dispatch); err != nil {
				return err
			}
			// Spend part of the deadline after writing, before COMMIT.
			time.Sleep(budget / 2)
			return nil
		})
		elapsed := time.Since(started)
		var busy *sqlite.Error
		if !errors.As(err, &busy) || busy.Code() != sqlite3.SQLITE_BUSY || elapsed < budget/2 || elapsed > budget+50*time.Millisecond {
			t.Fatalf("reader-blocked commit did not fail closed within budget: %v, %v", elapsed, err)
		}
		t.Log("reader-blocked commit response", elapsed)
		<-ctx.Done()
		must(t, reader.Rollback())
		must(t, c.registry.j.db.QueryRow("PRAGMA busy_timeout").Scan(&restored))
		if restored != prior {
			t.Fatal("changed busy policy after failed commit")
		}
		var reserved bool
		must(t, other.j.db.QueryRow("SELECT EXISTS(SELECT 1 FROM first_requests WHERE session=?)", s.ID()).Scan(&reserved))
		if reserved {
			t.Fatal("blocked commit left a reservation")
		}
	})
}

func TestReceiverLongNativeKey(t *testing.T) {
	ctx := t.Context()
	c, _ := handoffFixture(t, dir(t), "turn.completed")
	src := event.Live("claude-code")
	native := strings.Repeat("r", 256)
	r, err := c.StartReceiver(ctx, src.Client, native)
	must(t, err)
	if _, err := c.StartReceiver(ctx, src.Client, native); !errors.Is(err, ErrDenied) {
		t.Fatal("duplicate receiver", err)
	}
	got, err := c.OpenCallback(ctx, src, native, true)
	must(t, err)
	if got.ID() != r.session.ID() {
		t.Fatal("startup did not reuse the reserved receiver")
	}
	if _, err := c.OpenCallback(ctx, src, strings.Repeat("u", 256), true); !errors.Is(err, event.ErrInvalid) {
		t.Fatal("oversized new dispatch", err)
	}
	a := history(t, c, got).Attempt
	var attempts int
	must(t, c.registry.j.db.QueryRowContext(ctx, "SELECT count(*) FROM attempts").Scan(&attempts))
	if attempts != 2 || a.Parent != 0 || a.Disputed {
		t.Fatal("startup replay changed attempts or lineage", attempts, a)
	}
}

func TestEnvelopeBound(t *testing.T) {
	many := []Lesson{{ID: 1, Revision: 1, Advice: strings.Repeat("<", 460)}, {ID: 2, Revision: 2, Advice: "Keep the final newline."}}
	for _, limit := range []int{0, 64, 160, 420, 1499, 4096} {
		p := EnvelopePolicy{Limit: limit, Inline: true}
		text, _, sent := renderEnvelope(3, nil, false, many, p)
		if len(text) > min(1152, limit) || strings.Contains(text, "<") || len(sent) > 1 {
			t.Fatal("oversize envelope")
		}
		if limit >= 420 && (len(sent) != 1 || sent[0] != 2 || !strings.Contains(text, many[1].Advice)) {
			t.Fatal("lost complete advice")
		}
		text, _, sent = renderEnvelope(4, &Handoff{State: "recovery"}, false, many, p)
		if len(sent) > 0 || limit >= 420 && !strings.Contains(text, "Recovery required") {
			t.Fatal("lost recovery precedence")
		}
	}
	for _, warning := range []struct {
		state string
		heads *Handoff
		parts []string
	}{
		{"choose", nil, []string{"Multiple matches", "Operator chooses"}},
		{"recovery", &Handoff{State: "recovery", Progress: &repair}, []string{"Recovery required", "Do not retry"}},
	} {
		for _, limit := range []int{0, 64, 110} {
			p := EnvelopePolicy{Limit: limit, Inline: true}
			text, state, sent := renderEnvelope(math.MaxInt64, warning.heads, warning.state == "choose", many, p)
			if limit < 110 {
				if text != "" || len(sent) != 0 {
					t.Fatal("warning exceeded safe allowance", warning.state, limit)
				}
				continue
			}
			var e envelope
			must(t, json.Unmarshal([]byte(text), &e))
			if len(text) > limit || state != warning.state || e.Version != 1 ||
				e.Reference != strconv.FormatInt(math.MaxInt64, 36) || e.Offer != nil ||
				len(e.Advice) != 0 || len(sent) != 0 || !strings.Contains(e.Notice, "No action authorized") {
				t.Fatal("invalid compact warning", text)
			}
			for _, part := range warning.parts {
				if !strings.Contains(e.Notice, part) {
					t.Fatal("missing warning", part, e.Notice)
				}
			}
		}
	}
}

func TestPromptCurrentFiles(t *testing.T) {
	ctx := t.Context()
	c, rule, _ := deliveryFixture(t, dir(t))
	for _, file := range []string{rule.Condition.Path, rule.Condition.Prerequisite} {
		path := filepath.Join(c.root, file)
		original, err := os.ReadFile(path)
		must(t, err)
		deny := func(id string) {
			t.Helper()
			r, err := c.StartReceiver(ctx, "claude-code", file+id)
			must(t, err)
			text, _, err := r.First(ctx, "new", Intent{Rules: []PromptRule{rule}}, inline)
			if err == nil || text != "" {
				t.Fatal("published after drift", file, id)
			}
		}
		must(t, os.WriteFile(path, []byte("edit"), 0600))
		deny("unstaged")
		fixtureGit(t, c.root, "add", "--", file)
		must(t, os.WriteFile(path, original, 0600))
		deny("staged")
		fixtureGit(t, c.root, "add", "--", file)
		must(t, os.Link(path, path+".copy"))
		deny("link")
		must(t, os.Remove(path+".copy"))
	}
}
