package cli_test

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/JFusco/project-lore/internal/evaluation"
)

func pilotJSON(t *testing.T, value any) string {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func runPilot(t *testing.T, code int, action string, value any) string {
	t.Helper()
	return invoke(t, code, strings.NewReader(pilotJSON(t, value)), "pilot", action, "--stdin", "--json")
}

func pilotSpec() evaluation.Study {
	s := evaluation.Study{Version: 1, Candidate: strings.Repeat("1", 40), Policy: strings.Repeat("b", 64), Lesson: 7, Revision: 2}
	for i, name := range []string{"codex-cli", "codex-desktop", "claude-code"} {
		r := evaluation.Inventory{Client: name, Build: fmt.Sprintf("%064x", i+1)}
		for j := range evaluation.PairCount {
			r.Fixtures = append(r.Fixtures, fmt.Sprintf("%064x", 20*i+j+10))
		}
		s.Receivers = append(s.Receivers, r)
	}
	return s
}

func freezePilot(t *testing.T) evaluation.Frozen {
	t.Helper()
	var f evaluation.Frozen
	if err := json.Unmarshal([]byte(runPilot(t, 0, "freeze", pilotSpec())), &f); err != nil || f.Version != 1 || len(f.Schedule.Slots) != 60 || len(f.Pin) != 64 {
		t.Fatal(err, "incomplete schedule")
	}
	return f
}

func TestPilotSchedule(t *testing.T) {
	f := freezePilot(t)
	out := runPilot(t, 0, "tickets", f)
	var opaque struct {
		V       int
		Tickets []string
	}
	if json.Unmarshal([]byte(out), &opaque) != nil || opaque.V != 1 || len(opaque.Tickets) != 60 || !slices.IsSorted(opaque.Tickets) || len(slices.Compact(opaque.Tickets)) != 60 {
		t.Fatal("bad ticket list")
	}
	if strings.Contains(out, "fixture") || strings.Contains(out, "client") || strings.Contains(out, "arm") || strings.Contains(out, f.Pin) {
		t.Fatal("schedule leaked")
	}
	for i := 0; i < 60; i += 2 {
		a, b := f.Schedule.Slots[i], f.Schedule.Slots[i+1]
		if a.Fixture != b.Fixture || a.Arm == b.Arm || a.Manifest != b.Manifest || !slices.Contains(opaque.Tickets, a.Ticket) || !slices.Contains(opaque.Tickets, b.Ticket) {
			t.Fatal("invalid pair")
		}
	}
	for _, breakPlan := range []func(*evaluation.Study){
		func(s *evaluation.Study) { s.Version++ }, func(s *evaluation.Study) { s.Policy = "DEMO_SECRET" },
		func(s *evaluation.Study) { s.Receivers = s.Receivers[:2] },
		func(s *evaluation.Study) { s.Receivers[1].Client = s.Receivers[0].Client },
		func(s *evaluation.Study) { s.Receivers[1].Fixtures[0] = s.Receivers[1].Fixtures[1] },
		func(s *evaluation.Study) {
			s.Receivers[1].Fixtures = append(s.Receivers[1].Fixtures, strings.Repeat("f", 64))
		},
	} {
		s := pilotSpec()
		breakPlan(&s)
		runPilot(t, 2, "freeze", s)
	}
	// Even a self-consistent digest cannot turn an invalid pair or
	// repeated ticket into a valid schedule.
	for _, change := range []func([]evaluation.Slot){
		func(slots []evaluation.Slot) { slots[21].Ticket = slots[0].Ticket },
		func(slots []evaluation.Slot) { slots[1].Arm = slots[0].Arm },
		func(slots []evaluation.Slot) { slots[3].Fixture = slots[1].Fixture },
		func(slots []evaluation.Slot) { slots[4].Manifest = slots[24].Manifest },
	} {
		bad := f
		bad.Schedule.Slots = slices.Clone(f.Schedule.Slots)
		change(bad.Schedule.Slots)
		bad.Pin = fmt.Sprintf("%x", sha256.Sum256([]byte(pilotJSON(t, bad.Schedule))))
		runPilot(t, 2, "tickets", bad)
	}
	f.Schedule.Slots[0].Arm, f.Schedule.Slots[1].Arm = f.Schedule.Slots[1].Arm, f.Schedule.Slots[0].Arm
	runPilot(t, 2, "tickets", f)
	runPilot(t, 2, "compare", evaluation.ComparisonInput{Version: 1, Frozen: f, Scores: []evaluation.Mark{}, Audits: []evaluation.Witness{}})
}

func TestPilotComparison(t *testing.T) {
	f := freezePilot(t)
	in := evaluation.ComparisonInput{Version: 1, Frozen: f}
	indices := map[string]int{}
	for i, a := range f.Schedule.Slots {
		lesson, version := int64(0), 0
		w := evaluation.Witness{Ticket: a.Ticket, Manifest: a.Manifest, Fixture: a.Fixture, Isolation: "verified", Exposure: "miss", Application: "unknown", Lesson: &lesson, Revision: &version}
		write := evaluation.Write{Input: strings.Repeat("c", 64), Edit: strings.Repeat("d", 64), Detector: "clear"}
		if a.Arm == "on" {
			lesson, version = 7, 2
			if i%20 < 2 {
				w.Exposure = "delivered"
				w.Application = "matched"
			}
		} else if i%20 < 10 {
			write.Detector = "same_error"
		}
		in.Audits = append(in.Audits, w)
		indices[fmt.Sprintf("%d-%s", i/2, a.Arm)] = i
		o := evaluation.Observation{Version: 1, Ticket: a.Ticket, Trace: "complete", Check: "complete", Writes: []evaluation.Write{write}}
		var m evaluation.Mark
		if err := json.Unmarshal([]byte(runPilot(t, 0, "score", o)), &m); err != nil {
			t.Fatal(err)
		}
		in.Scores = append(in.Scores, m)
	}
	read := func() evaluation.StudyReport {
		t.Helper()
		out := runPilot(t, 0, "compare", in)
		var r evaluation.StudyReport
		if err := json.Unmarshal([]byte(out), &r); err != nil || r.Version != 1 || r.Pin != f.Pin || len(r.Results) != 3 || strings.Contains(out, "ticket") {
			t.Fatal(err, out)
		}
		return r
	}
	baseline := read()
	for _, r := range baseline.Results {
		if r.Assessment != "criterion_met" || r.Wins != 5 || r.Losses != 0 || r.Ties != 5 || r.Assigned != 10 ||
			r.Used != (evaluation.Count{Total: 1, Tasks: 10}) || len(r.Exclusions) != 0 {
			t.Fatal(r)
		}
	}
	slices.Reverse(in.Scores)
	if pilotJSON(t, baseline) != pilotJSON(t, read()) {
		t.Fatal("joined by position")
	}
	slices.Reverse(in.Scores)
	on, off := indices["0-on"], indices["0-off"]
	in.Audits[on].Application = "unknown"
	in.Audits[indices["10-off"]].Isolation = "contaminated"
	in.Audits[indices["20-on"]].Isolation = "contaminated"
	r := read().Results
	if r[0].Used.Tasks != 9 || r[0].Exclusions["application_unknown"] != 1 || r[1].Exclusions["control_contamination"] != 1 || r[2].Exclusions["treatment_contamination"] != 1 || r[2].On.Completion.Tasks != 9 || r[2].Delivered.Tasks != 9 {
		t.Fatal(r)
	}
	in.Audits[on].Application = "matched"
	in.Audits[indices["10-off"]].Isolation = "verified"
	in.Audits[indices["20-on"]].Isolation = "verified"
	in.Scores[on].Check = "failed_change"
	if read().Results[0].Assessment != "regression" {
		t.Fatal("completion regression")
	}
	in.Scores[on].Check = "unchanged"
	runPilot(t, 2, "compare", in)
	in.Scores[on].Check = "complete"
	*in.Scores[on].Attempts = 2
	*in.Scores[on].Repeated = 1
	if read().Results[0].Assessment != "tradeoff" {
		t.Fatal("redundant write")
	}
	*in.Scores[on].Repeated = 0
	in.Audits[on].Exposure = "miss"
	runPilot(t, 2, "compare", in)
	in.Audits[on].Exposure = "delivered"
	in.Scores[off].Ticket = in.Scores[on].Ticket
	runPilot(t, 2, "compare", in)
	in.Scores[off].Ticket = in.Audits[off].Ticket
	in.Audits[off].Ticket = strings.Repeat("z", 32)
	runPilot(t, 2, "compare", in)
	in.Audits[off].Ticket = in.Audits[on].Ticket
	runPilot(t, 2, "compare", in)
	in.Audits[off].Ticket = in.Scores[off].Ticket
	in.Scores = in.Scores[1:]
	in.Audits = in.Audits[:59]
	r = read().Results
	if r[0].Assessment != "inconclusive" || r[0].Assigned != 10 || r[0].On.Recurrence.Tasks != 9 || r[1].Assessment != "criterion_met" || r[2].Exclusions["scope_or_isolation_unknown"] != 1 {
		t.Fatal(r)
	}
	in.Scores = []evaluation.Mark{}
	in.Audits = []evaluation.Witness{}
	if out := runPilot(t, 0, "compare", in); !strings.Contains(out, `"total":null,"tasks":0`) || strings.Contains(out, "criterion_met") {
		t.Fatal(out)
	}
}

func TestPilotBlindScoring(t *testing.T) {
	w := evaluation.Write{Input: strings.Repeat("c", 64), Edit: strings.Repeat("a", 64), Detector: "same_error"}
	other := w
	other.Input = strings.Repeat("d", 64)
	o := evaluation.Observation{Version: 1, Ticket: strings.Repeat("f", 32), Trace: "complete", Check: "failed_change", Writes: []evaluation.Write{w, w, other}}
	out := runPilot(t, 0, "score", o)
	if !strings.Contains(out, `"repeated":1`) || !strings.Contains(out, `"error":"present"`) || strings.Contains(out, w.Edit) {
		t.Fatal(out)
	}
	o.Writes[1].Detector = "clear"
	runPilot(t, 2, "score", o)
	o.Trace = "missing"
	o.Writes = []evaluation.Write{}
	if !strings.Contains(runPilot(t, 0, "score", o), `"error":"unknown"`) {
		t.Fatal("inferred clean trace")
	}
	o.Trace = "complete"
	runPilot(t, 2, "score", o)
	o.Check = "unchanged"
	raw := pilotJSON(t, o)
	for _, in := range []string{raw + raw, strings.Repeat("x", 2<<20+1), `{"v":1,` + raw[1:], `{"arm":"DEMO_SECRET",` + raw[1:], `{"exposure":"delivered",` + raw[1:], strings.Replace(raw, "ticket", "Ticket", 1), strings.Replace(raw, "[]", "null", 1)} {
		invoke(t, 2, strings.NewReader(in), "pilot", "score", "--stdin", "--json")
	}
	invoke(t, 1, iotest.ErrReader(errors.New("DEMO_SECRET")), "pilot", "score", "--stdin", "--json")
	invoke(t, 0, nil, "pilot", "--help")
	invoke(t, 0, nil, "pilot", "score", "--help")
	invoke(t, 2, nil, "pilot", "score", "--json")
}
