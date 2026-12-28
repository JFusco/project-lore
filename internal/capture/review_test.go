package capture

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/trace"
)

const fixtureRun = "00000000-0000-0000-0000-000000000001"

func write(t *testing.T, dir, name string, v any) {
	t.Helper()
	b, ok := v.([]byte)
	if !ok {
		var err error
		b, err = json.Marshal(v)
		must(t, err)
	}
	must(t, os.WriteFile(filepath.Join(dir, name), b, 0600))
}

func setup(t *testing.T, f *fixture) (string, *review) {
	t.Helper()
	dir := filepath.Join(private(t), fixtureRun)
	calls := filepath.Join(dir, "calls")
	must(t, os.MkdirAll(calls, 0700))
	run := reviewState{Version: 3, ID: fixtureRun, Project: f.root, Mode: "implementation", Status: "ready", Stage: "review"}
	write(t, dir, "state.json", run)
	root, err := os.OpenRoot(calls)
	must(t, err)
	t.Cleanup(func() { root.Close() })
	return dir, &review{checkout: f.c, calls: root, run: run, attempts: make(map[string]*call)}
}

func fakeCall(t *testing.T, dir, name, provider string, ref bool) (string, identity) {
	t.Helper()
	d := filepath.Join(dir, "calls", name)
	must(t, os.Mkdir(d, 0700))
	revision := 1
	id := identity{Run: fixtureRun, Stage: strings.Split(name, "-")[1], Target: "target", Revision: &revision}
	mode, instruction := "implementation", "Instruction."
	if id.Stage == "research" {
		mode, instruction = "plan", "Research dispatch. Examine excluded-research-suffix."
	}
	write(t, d, "agent.json", map[string]string{"provider": provider, "model": "gpt-6.2-sol"})
	body, err := json.Marshal(struct {
		identity
		Mode, Requirements, Source string
	}{id, mode, "selected text", "private-source"})
	must(t, err)
	wire := []byte(instruction + "\nPrivate packet.\nCURRENT HANDOFF\n" + string(body))
	kind := "inline"
	digest := fmt.Sprintf("%x", sha256.Sum256(wire))
	if ref {
		kind = "file-bundle"
		wire = []byte("Read private-path/evidence/index.json. Selected reference. Canonical prompt SHA-256: " + digest + ".\n")
	}
	write(t, d, "input-transport.json", transport{Kind: kind, Identity: id, Size: len(wire), Digest: digest})
	write(t, d, "stdin.txt", wire)
	write(t, d, "started.json", map[string]int{"pid": 1})
	return d, id
}

func reviewExchange(t *testing.T, row journal.History, lastEvent, status string, gaps int) journal.Exchange {
	t.Helper()
	if len(row.Attempt.Exchanges) != 1 || len(row.Entries) != 2 || row.Entries[1].Event.Kind != lastEvent {
		t.Fatal("expected one exchange and one outcome", lastEvent)
	}
	snapshot := trace.Build(row.Entries)
	if len(snapshot.Turns) != 1 || snapshot.Turns[0].Status != status || snapshot.Gaps != gaps {
		t.Fatalf("unexpected review trace: %+v", snapshot)
	}
	return row.Attempt.Exchanges[0]
}

func TestReviewStateReadRecovery(t *testing.T) {
	for _, scenario := range []struct {
		name, status string
		persistent   bool
	}{
		{"truncated state recovers", "truncated", false},
		{"truncated state stays invalid", "truncated", true},
		{"missing status recovers", "", false},
		{"null status recovers", "null", false},
		{"empty status stays invalid", `""`, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := enrolled(t, true)
				dir, r := setup(t, f)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				ready := make(chan struct{})
				done := make(chan error, 1)
				go func() {
					done <- Review(ctx, f.c, f.root, dir, func() error {
						close(ready)
						return nil
					})
				}()
				select {
				case <-ready:
				case err := <-done:
					t.Fatal("observer failed before ready", err)
				}
				tick := func() {
					time.Sleep(time.Second)
					synctest.Wait()
				}
				state := r.run
				state.Status = "running"
				write(t, dir, "state.json", state)
				d, id := fakeCall(t, dir, "001-review", "codex", false)
				write(t, d, "process.json", map[string]int{"exit_code": 0})
				tick()
				original := f.recent(t, 1)[0]
				if scenario.status == "truncated" {
					write(t, dir, "state.json", []byte(`{"status":`))
				} else {
					write(t, dir, "state.json", struct {
						reviewState
						Status json.RawMessage `json:"Status,omitempty"`
					}{state, json.RawMessage(scenario.status)})
				}
				for range 2 {
					tick()
					select {
					case err := <-done:
						t.Fatal("observer stopped during a transient read failure", err)
					default:
					}
					row := f.recent(t, 1)[0]
					if row.ID != original.ID || len(row.Entries) != 1 || row.Entries[0].Event.Kind != "turn.started" ||
						len(row.Attempt.Exchanges) != 1 || row.Attempt.Exchanges[0].Reply.State != "missing" {
						t.Fatal("invalid state settled the pending call")
					}
				}
				if scenario.persistent {
					tick()
					select {
					case err := <-done:
						if err == nil || (scenario.status == "truncated" && !jsonSyntaxError(err)) {
							t.Fatal("expected persistent state error", err)
						}
					default:
						t.Fatal("observer kept polling invalid state")
					}
					return
				}
				write(t, dir, "state.json", state)
				write(t, d, "last-message.json", result{identity: id, Summary: "later reply"})
				tick()
				row := f.recent(t, 1)[0]
				x := reviewExchange(t, row, "turn.completed", "completed", 0)
				if row.ID != original.ID || x.Request.Value == nil || x.Request.Value.Text != "Instruction.\n\nselected text" ||
					x.Reply.Value == nil || x.Reply.Value.Text != "later reply" {
					t.Fatal("lost original exchange after state recovered")
				}
				write(t, dir, "state.json", []byte{})
				tick()
				select {
				case err := <-done:
					t.Fatal("valid state did not reset the failure count", err)
				default:
				}
				state.Status = "completed"
				write(t, dir, "state.json", state)
				tick()
				select {
				case err := <-done:
					must(t, err)
				default:
					t.Fatal("observer did not exit at terminal status")
				}
				reviewExchange(t, f.recent(t, 1)[0], "turn.completed", "completed", 0)
			})
		})
	}
}

func TestReviewPlanResearch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := enrolled(t, true)
		dir, r := setup(t, f)
		state := r.run
		state.Mode, state.Stage = "plan", "research"
		write(t, dir, "state.json", state)
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		must(t, Review(ctx, f.c, f.root, dir, func() error {
			d, id := fakeCall(t, dir, "001-research", "codex", false)
			write(t, d, "last-message.json", result{identity: id, Summary: "Research reply."})
			write(t, d, "process.json", map[string]int{"exit_code": 0})
			state.Status = "completed"
			write(t, dir, "state.json", state)
			return nil
		}))
		row := f.recent(t, 1)[0]
		x := reviewExchange(t, row, "turn.completed", "completed", 0)
		if x.Workflow != "review-plan" || x.Role != "researcher" || x.Stage != "research" || x.Origin != "delegated" {
			t.Fatal("incorrect plan research attribution")
		}
		if x.Request.Kind != "dispatch" || x.Request.Value == nil || x.Request.Value.Text != "Research dispatch.\n\nselected text" ||
			x.Reply.Kind != "structured" || x.Reply.Value == nil || x.Reply.Value.Text != "Research reply." {
			t.Fatal("lost paired research dispatch or reply")
		}
		raw, err := json.Marshal(row)
		must(t, err)
		for _, marker := range []string{"excluded-research-suffix", "Private packet.", "private-source"} {
			if bytes.Contains(raw, []byte(marker)) {
				t.Fatal("retained excluded research text")
			}
		}
	})
}

func TestReviewPairing(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	ctx := t.Context()
	a, id := fakeCall(t, dir, "001-review", "claude", false)
	b, _ := fakeCall(t, dir, "002-review", "codex", false)
	c, ref := fakeCall(t, dir, "003-recheck", "codex", true)
	must(t, r.scan(ctx))
	for _, s := range f.recent(t, 3) {
		if len(s.Attempt.Exchanges) != 1 || s.Attempt.Exchanges[0].Reply.State != "missing" {
			t.Fatal("inferred reply")
		}
	}
	write(t, b, "last-message.json", result{identity: id, Summary: "second"})
	exit := map[string]int{"exit_code": 0}
	write(t, b, "process.json", exit)
	write(t, c, "last-message.json", result{identity: ref, Summary: "third"})
	write(t, c, "process.json", exit)
	must(t, r.scan(ctx))
	write(t, a, "stdout.log", map[string]any{
		"subtype": "success", "modelUsage": map[string]int{"claude-opus-5-6": 1},
		"structured_output": result{identity: id, Summary: "first", Findings: []finding{{Evidence: "public evidence", Rationale: "secret private-data"}}},
		"result":            "private-envelope",
	})
	write(t, a, "process.json", exit)
	must(t, r.scan(ctx))
	must(t, r.scan(ctx))
	rows := f.recent(t, 3)
	seen := map[string]string{}
	for _, s := range rows {
		if s.Attempt.Task != rows[0].Attempt.Task || len(s.Entries) != 2 || len(s.Attempt.Exchanges) != 1 {
			t.Fatal("incorrect shared task")
		}
		x := s.Attempt.Exchanges[0]
		if x.Origin != "delegated" || x.Workflow != "review-implementation" || x.Reply.Kind != "structured" || x.Request.Model != "gpt-6.2-sol" {
			t.Fatal("missing attribution")
		}
		seen[x.Client+x.Stage] = x.Reply.Value.Text
		if x.Stage == "recheck" {
			if x.Request.Kind != "reference" || x.Request.Value.Text != "Selected reference." {
				t.Fatal("reconstructed dispatch")
			}
		} else if x.Request.Value.Text != "Instruction.\n\nselected text" {
			t.Fatal("wrong wire request")
		}
		if x.Client == "claude-code" && x.Reply.Model != "claude-opus-5-6" || x.Client == "codex-cli" && x.Reply.Model != "" {
			t.Fatal("guessed model")
		}
	}
	if seen["claude-codereview"] != "first\n\npublic evidence\n\n(Redacted field)" || seen["codex-clireview"] != "second" || seen["codex-clirecheck"] != "third" {
		t.Fatal("crossed dispatches or lost safe evidence")
	}
	raw, err := json.Marshal(rows)
	must(t, err)
	for _, marker := range []string{"private-", fixtureRun, "Private packet"} {
		if bytes.Contains(raw, []byte(marker)) {
			t.Fatal("leaked excluded data")
		}
	}
}

func TestReviewInterruptedAndUnavailable(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	ctx := t.Context()
	a, _ := fakeCall(t, dir, "001-review", "claude", false)
	b, _ := fakeCall(t, dir, "002-review", "claude", false)
	c, id := fakeCall(t, dir, "003-review", "codex", false)
	write(t, a, "process.json", map[string]string{"interruption": "stopped"})
	write(t, b, "process.json", map[string]int{"exit_code": 1})
	id.Target = "other"
	write(t, c, "last-message.json", result{identity: id, Summary: "wrong reply"})
	write(t, c, "process.json", map[string]int{"exit_code": 0})
	must(t, r.scan(ctx))
	states := map[string]int{}
	for _, s := range f.recent(t, 3) {
		x := s.Attempt.Exchanges[0]
		states[s.Entries[1].Event.Kind+"/"+x.Reply.State]++
	}
	if states["gap/unsupported"] != 1 || states["turn.failed/missing"] != 1 || states["turn.interrupted/missing"] != 1 {
		t.Fatal(states)
	}
}

func TestReviewScope(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := Review(ctx, f.c, f.root, dir, func() error { cancel(); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	reject := func(project string) {
		t.Helper()
		if Review(t.Context(), f.c, project, dir, func() error { t.Fatal("unexpected reader"); return nil }) == nil {
			t.Fatal("accepted unreadable scope")
		}
	}
	reject(f.store)
	other := r.run
	other.Project = f.store
	write(t, dir, "state.json", other)
	reject(f.root)
	write(t, dir, "state.json", r.run)
	d, _ := fakeCall(t, dir, "001-review", "claude", false)
	reject(f.root)
	dest := filepath.Join(d, "stdin.txt")
	must(t, os.Rename(dest, dest+".copy"))
	must(t, os.Symlink("stdin.txt.copy", dest))
	if r.scan(t.Context()) == nil {
		t.Fatal("followed link")
	}
	must(t, os.Remove(dest))
	must(t, os.Link(dest+".copy", dest))
	if r.scan(t.Context()) == nil {
		t.Fatal("followed hardlink")
	}
	must(t, os.Remove(dest+".copy"))
	must(t, os.Chmod(dest, 0644))
	if r.scan(t.Context()) == nil {
		t.Fatal("read public file")
	}
	must(t, os.Chmod(dest, 0600))
	must(t, f.r.Disable(t.Context(), f.root, true))
	if r.scan(t.Context()) == nil {
		t.Fatal("observed revoked run")
	}
}

func TestReviewLateAndMissing(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	ctx := t.Context()
	a, id := fakeCall(t, dir, "001-review", "codex", false)
	b, _ := fakeCall(t, dir, "002-review", "claude", false)
	c, _ := fakeCall(t, dir, "003-review", "codex", false)
	d, _ := fakeCall(t, dir, "004-review", "claude", false)
	must(t, os.Remove(filepath.Join(a, "stdin.txt")))
	write(t, c, "process.json", map[string]any{"exit_code": nil, "interruption": nil})
	for _, path := range []string{a, b, d} {
		write(t, path, "process.json", map[string]int{"exit_code": 0})
	}
	wrong := id
	wrong.Target = "other"
	write(t, b, "stdout.log", map[string]any{"subtype": "success", "modelUsage": map[string]int{"claude-opus-5-6": 1}, "structured_output": result{identity: wrong, Summary: "wrong reply"}})
	must(t, r.scan(ctx))
	first := r.attempts["001-review"].session.ID()
	for _, row := range f.recent(t, 4) {
		if row.ID == first && (len(row.Entries) != 1 || row.Attempt.Exchanges[0].Request.State != "missing" || row.Attempt.Exchanges[0].Reply.State != "missing") {
			t.Fatal("inferred missing exchange")
		}
	}
	write(t, a, "last-message.json", result{identity: id, Summary: "delayed reply"})
	must(t, r.scan(ctx))
	r.final = true
	must(t, r.scan(ctx))
	must(t, r.scan(ctx))
	gaps := 0
	for _, row := range f.recent(t, 4) {
		if len(row.Entries) != 2 || len(row.Attempt.Exchanges) != 1 {
			t.Fatal("crossed or duplicated receipt")
		}
		x := row.Attempt.Exchanges[0]
		if row.ID == first {
			if x.Request.State != "missing" || x.Reply.Value.Text != "delayed reply" || row.Entries[1].Event.Kind != "turn.completed" {
				t.Fatal("lost delayed result")
			}
			continue
		}
		snapshot := trace.Build(row.Entries)
		if x.Reply.Value != nil || x.Reply.Model != "" || snapshot.Turns[0].Status != "open" || snapshot.Gaps != 1 {
			t.Fatal("inferred verdict or model")
		}
		if x.Reply.State == "missing" {
			gaps++
		}
	}
	if gaps != 2 {
		t.Fatal("missing and unsupported sides conflated")
	}
}

func TestReviewIdentityOnlyReply(t *testing.T) {
	for _, scenario := range []string{"late content", "missing at closure"} {
		t.Run(scenario, func(t *testing.T) {
			f := enrolled(t, true)
			dir, r := setup(t, f)
			ctx := t.Context()
			d, id := fakeCall(t, dir, "001-review", "codex", false)
			write(t, d, "process.json", map[string]int{"exit_code": 0})
			write(t, d, "last-message.json", id)
			must(t, r.scan(ctx))
			original := f.recent(t, 1)[0]
			if len(original.Entries) != 1 || original.Entries[0].Event.Kind != "turn.started" || len(original.Attempt.Exchanges) != 1 ||
				original.Attempt.Exchanges[0].Reply.State != "missing" || original.Attempt.Exchanges[0].Reply.Value != nil {
				t.Fatal("identity-only reply settled the active call")
			}
			if scenario == "late content" {
				write(t, d, "last-message.json", result{identity: id, Findings: []finding{{Evidence: "Late finding."}}})
				must(t, r.scan(ctx))
				row := f.recent(t, 1)[0]
				x := reviewExchange(t, row, "turn.completed", "completed", 0)
				if row.ID != original.ID || x.Reply.Value == nil || x.Reply.Value.Text != "Late finding." {
					t.Fatal("late content did not complete the original call")
				}
				must(t, r.scan(ctx))
				reviewExchange(t, f.recent(t, 1)[0], "turn.completed", "completed", 0)
				return
			}
			r.final = true
			for range 2 {
				must(t, r.scan(ctx))
			}
			row := f.recent(t, 1)[0]
			x := reviewExchange(t, row, "gap", "open", 1)
			if row.ID != original.ID || x.Reply.State != "missing" || x.Reply.Value != nil {
				t.Fatal("identity-only result supplied reply content at closure")
			}
		})
	}
}

func TestReviewLateAndMissingPartialReply(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			f := enrolled(t, true)
			dir, r := setup(t, f)
			a, id := fakeCall(t, dir, "001-review", provider, false)
			b, _ := fakeCall(t, dir, "002-review", provider, false)
			file := "last-message.json"
			var reply any = result{identity: id, Summary: "delayed reply"}
			if provider == "claude" {
				file = "stdout.log"
				reply = map[string]any{"subtype": "success", "structured_output": reply}
			}
			for _, d := range []string{a, b} {
				write(t, d, "process.json", map[string]int{"exit_code": 0})
			}
			write(t, a, file, []byte{})
			write(t, b, file, []byte(`{"summary":`))
			must(t, r.scan(t.Context()))
			original := r.attempts["001-review"].session
			for _, row := range f.recent(t, 2) {
				if len(row.Entries) != 1 || len(row.Attempt.Exchanges) != 1 || row.Attempt.Exchanges[0].Reply.State != "missing" {
					t.Fatal("incomplete reply settled an active call")
				}
			}
			write(t, a, file, reply)
			must(t, r.scan(t.Context()))
			entries, err := original.Read(t.Context())
			must(t, err)
			if len(entries) != 2 || entries[1].Event.Kind != "turn.completed" {
				t.Fatal("late reply did not complete while active")
			}
			r.final = true
			for range 2 {
				must(t, r.scan(t.Context()))
			}
			for _, row := range f.recent(t, 2) {
				if row.ID == original.ID() {
					x := reviewExchange(t, row, "turn.completed", "completed", 0)
					if x.Reply.Value == nil || x.Reply.Value.Text != "delayed reply" {
						t.Fatal("lost late reply")
					}
				} else {
					x := reviewExchange(t, row, "gap", "open", 1)
					if x.Reply.State != "unsupported" || x.Reply.Value != nil || x.Reply.Model != "" {
						t.Fatal("incomplete final reply was treated as usable")
					}
				}
			}
		})
	}
}

func TestReviewPartialProcess(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	ctx := t.Context()
	a, id := fakeCall(t, dir, "001-review", "codex", false)
	b, _ := fakeCall(t, dir, "002-review", "codex", false)
	c, _ := fakeCall(t, dir, "003-review", "codex", false)
	for _, d := range []string{a, b, c} {
		write(t, d, "last-message.json", result{identity: id, Summary: "reply"})
	}
	write(t, a, "process.json", []byte(`{"exit_code":`))
	write(t, b, "process.json", []byte(`{"exit_code":0,`))
	write(t, c, "process.json", []byte(`{"exit_code":0,"interruption":false}`))
	must(t, r.scan(ctx))
	original := r.attempts["001-review"].session
	for _, row := range f.recent(t, 3) {
		if len(row.Entries) != 1 || len(row.Attempt.Exchanges) != 1 || row.Attempt.Exchanges[0].Reply.State != "missing" {
			t.Fatal("used incomplete process data")
		}
	}
	process := filepath.Join(b, "process.json")
	must(t, os.Chmod(process, 0644))
	if err := r.scan(ctx); !errors.Is(err, errReceipt) {
		t.Fatal("accepted public process receipt", err)
	}
	must(t, os.Chmod(process, 0600))
	write(t, a, "process.json", map[string]int{"exit_code": 0})
	must(t, r.scan(ctx))
	entries, err := original.Read(ctx)
	must(t, err)
	if len(entries) != 2 || entries[1].Event.Kind != "turn.completed" {
		t.Fatal("recovered process did not complete while active")
	}
	d, _ := fakeCall(t, dir, "004-review", "codex", false)
	write(t, d, "process.json", map[string]int{"exit_code": 0})
	write(t, d, "last-message.json", result{identity: id, Summary: "sibling reply"})
	r.final = true
	for range 2 {
		must(t, r.scan(ctx))
	}
	sibling := r.attempts["004-review"].session.ID()
	for _, row := range f.recent(t, 4) {
		switch row.ID {
		case original.ID(), sibling:
			x := reviewExchange(t, row, "turn.completed", "completed", 0)
			if x.Reply.Value == nil || x.Reply.Value.Text == "" {
				t.Fatal("lost completed process reply")
			}
		default:
			x := reviewExchange(t, row, "gap", "open", 1)
			if x.Request.Value == nil || x.Request.Value.Text != "Instruction.\n\nselected text" || x.Reply.State != "missing" || x.Reply.Value != nil {
				t.Fatal("lost request or invented outcome for malformed process receipt")
			}
		}
	}
}

func TestReviewPartialLaunch(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	ctx := t.Context()
	a, id := fakeCall(t, dir, "001-review", "codex", false)
	b, _ := fakeCall(t, dir, "002-review", "codex", false)
	for _, d := range []string{a, b} {
		write(t, d, "process.json", map[string]int{"exit_code": 0})
		write(t, d, "last-message.json", result{identity: id, Summary: "reply"})
	}
	write(t, a, "started.json", []byte(`{"pid":`))
	must(t, r.scan(ctx))
	reviewExchange(t, f.recent(t, 1)[0], "turn.completed", "completed", 0)
	write(t, a, "started.json", map[string]int{"pid": 0})
	if err := r.scan(ctx); !errors.Is(err, errReceipt) {
		t.Fatal("accepted invalid PID", err)
	}
	launch := filepath.Join(a, "started.json")
	write(t, a, "started.json", map[string]int{"pid": 1})
	must(t, os.Chmod(launch, 0644))
	if err := r.scan(ctx); !errors.Is(err, errReceipt) {
		t.Fatal("accepted public launch receipt", err)
	}
	f.recent(t, 1)
	must(t, os.Chmod(launch, 0600))
	for range 2 {
		must(t, r.scan(ctx))
	}
	for _, row := range f.recent(t, 2) {
		x := reviewExchange(t, row, "turn.completed", "completed", 0)
		if x.Reply.Value == nil || x.Reply.Value.Text != "reply" {
			t.Fatal("lost reply after valid launch")
		}
	}
}

func TestReviewOversizedReply(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	d, id := fakeCall(t, dir, "001-review", "claude", false)
	// Pad a matching reply with JSON whitespace to isolate the file size limit.
	raw, err := json.Marshal(map[string]any{
		"subtype": "success", "modelUsage": map[string]int{"claude-opus-5-6": 1},
		"structured_output": result{identity: id, Summary: "reply"},
	})
	must(t, err)
	write(t, d, "stdout.log", append(raw, bytes.Repeat([]byte{' '}, 4<<20)...))
	write(t, d, "process.json", map[string]int{"exit_code": 0})
	for range 2 {
		must(t, r.scan(t.Context()))
	}
	x := reviewExchange(t, f.recent(t, 1)[0], "gap", "open", 1)
	if x.Reply.State != "unsupported" || x.Reply.Value != nil || x.Reply.Model != "" {
		t.Fatal("oversized reply supplied text or model evidence")
	}
}

func TestReviewPrivateRequirements(t *testing.T) {
	f := enrolled(t, true)
	dir, r := setup(t, f)
	d, id := fakeCall(t, dir, "001-review", "codex", false)
	raw, err := os.ReadFile(filepath.Join(d, "stdin.txt"))
	must(t, err)
	raw = bytes.Replace(raw, []byte("selected text"), []byte("secret hidden-marker"), 1)
	write(t, d, "stdin.txt", raw)
	write(t, d, "input-transport.json", transport{Kind: "inline", Identity: id, Size: len(raw), Digest: fmt.Sprintf("%x", sha256.Sum256(raw))})
	must(t, r.scan(t.Context()))
	row := f.recent(t, 1)[0]
	x := row.Attempt.Exchanges[0]
	saved, err := json.Marshal(row)
	must(t, err)
	if x.Request.Value == nil || x.Request.Value.Text != "Instruction.\n\n(Redacted field)" || bytes.Contains(saved, []byte("hidden-marker")) {
		t.Fatal("lost instruction or exposed private requirements")
	}
}

func TestReviewFinalLaunch(t *testing.T) {
	for _, cut := range []string{"001-review", "002-review"} {
		t.Run(cut, func(t *testing.T) {
			f := enrolled(t, true)
			dir, r := setup(t, f)
			ctx := t.Context()
			for _, name := range []string{"001-review", "002-review"} {
				d, _ := fakeCall(t, dir, name, "codex", false)
				if name == cut {
					write(t, d, "started.json", []byte(`{"pid":`))
				}
			}
			must(t, r.scan(ctx))
			original := f.recent(t, 1)[0]
			r.final = true
			for range 2 {
				must(t, r.scan(ctx))
			}
			row := f.recent(t, 1)[0]
			x := reviewExchange(t, row, "gap", "open", 1)
			if row.ID != original.ID || x.Request.Value == nil || x.Reply.State != "missing" {
				t.Fatal("truncated launch interfered with sibling")
			}
		})
	}
}

func TestReceiptReplacement(t *testing.T) {
	if !incompleteReceipt(errReceiptChanged) || incompleteReceipt(errReceipt) || incompleteReceipt(os.ErrPermission) || incompleteReceipt(nil) {
		t.Fatal("confused a file replacement with a completed or unsafe receipt")
	}
}
