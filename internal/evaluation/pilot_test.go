package evaluation

import (
	"slices"
	"testing"
)

func TestPilot(t *testing.T) {
	for _, c := range []string{"codex-cli", "claude-code", "codex-desktop"} {
		p := Protocol{Client: c, Lesson: 7, Version: 2, Manifest: [32]byte{1}}
		for i := range p.Fixtures {
			p.Fixtures[i][0] = byte(i + 1)
		}
		run, err := Register(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			wins, losses int
			want         string
		}{
			{0, 10, "tradeoff"}, {4, 0, "inconclusive"}, {5, 0, "criterion_met"}, {6, 1, "inconclusive"}, {7, 1, "criterion_met"}, {8, 2, "inconclusive"},
		} {
			var scores []BlindScore
			var audits []Audit
			for _, a := range run.Schedule() {
				n := int(a.Fixture[0])
				replay := !a.On && n <= tc.wins || a.On && n > tc.wins && n <= tc.wins+tc.losses
				seen := a.On && n == 1
				s := BlindScore{Ticket: a.Ticket, Trace: true, Checked: true, Complete: true, Changed: true, Recurrence: replay}
				proof := Audit{Ticket: a.Ticket, Isolated: true, Observed: true, Manifest: p.Manifest, Fixture: a.Fixture, Retrieved: seen, Delivered: seen}
				if seen {
					proof.Application = "matched"
				}
				if a.On {
					proof.Lesson = p.Lesson
					proof.Version = p.Version
				}
				scores = append(scores, s)
				audits = append(audits, proof)
			}
			compare := func(want string) Comparison {
				t.Helper()
				result, err := run.Compare(scores, audits)
				if err != nil || result.Assessment != want || result.Assigned != 10 {
					t.Fatal(err, result)
				}
				return result
			}
			got := compare(tc.want)
			if got.Wins != tc.wins || got.Losses != tc.losses || got.On.Completion.Tasks != 10 || got.Delivered.Total != 1 || got.Delivered.Tasks != 10 {
				t.Fatal("dropped retrieval misses")
			}
			on, off := 0, 1
			if !run.Schedule()[0].On {
				on, off = off, on
			}
			if tc.losses > tc.wins {
				continue
			}
			second := 2
			if !run.Schedule()[second].On {
				second++
			}
			before := audits[second]
			audits[second].Retrieved, audits[second].Delivered = true, true
			for _, unknown := range []string{"unknown", ""} {
				audits[second].Application = unknown
				r := compare("inconclusive")
				if r.Used != (Count{Tasks: 9, Total: 1}) || r.Exclusions["application_unknown"] != 1 ||
					r.Delivered != (Count{Tasks: 10, Total: 2}) || r.Retrieved != r.Delivered ||
					r.On != got.On || r.Off != got.Off || r.Wins != got.Wins || r.Losses != got.Losses {
					t.Fatal("miscounted unresolved application", r)
				}
			}
			audits[second].Application = "different"
			if r := compare(tc.want); r.Used != (Count{Tasks: 10, Total: 1}) {
				t.Fatal("excluded known non-use", r)
			}
			audits[second] = before
			scores[on].Complete = false
			compare("regression")
			scores[on].Complete = true
			scores[on].Repeated = 1
			compare("tradeoff")
			scores[on].Repeated = 0
			checkExcludedControl := func(reason string) {
				t.Helper()
				r := compare("inconclusive")
				if r.Exclusions[reason] != 1 || len(r.Exclusions) != 1 ||
					r.Retrieved != (Count{Tasks: 10, Total: 1}) || r.Delivered != r.Retrieved || r.Used != r.Delivered ||
					r.On.Completion.Tasks != 9 || r.Off.Completion.Tasks != 9 {
					t.Fatal("excluded control changed treatment receipts or paired coverage", r)
				}
			}
			fullAudits := audits
			audits = slices.Delete(slices.Clone(fullAudits), off, off+1)
			checkExcludedControl("scope_or_isolation_unknown")
			audits = fullAudits
			audits[off].Isolated = false
			checkExcludedControl("scope_or_isolation_unknown")
			audits[off].Isolated = true
			audits[off].Retrieved = true
			checkExcludedControl("control_contamination")
			audits[off].Retrieved = false
			audits[on].Version++
			if r := compare("inconclusive"); r.Exclusions["scope_or_isolation_unknown"] != 1 ||
				r.Retrieved != (Count{Tasks: 9}) || r.Delivered != r.Retrieved || r.Used != r.Delivered {
				t.Fatal("counted treatment with an incompatible version", r)
			}
			audits[on].Version--
			audits[off].Observed = false
			if r := compare("inconclusive"); r.Exclusions["exposure_unknown"] != 1 || r.Delivered.Tasks != 10 || r.Delivered.Total != 1 || r.Retrieved.Total != 1 {
				t.Fatal("lost witnessed treatment", r)
			}
			audits[off].Observed = true
			audits[on].Observed = false
			if r := compare("inconclusive"); r.Delivered.Tasks != 9 || r.Retrieved.Tasks != 9 {
				t.Fatal("counted unknown exposure", r)
			}
			audits[on].Observed = true
			scores[on].Changed = false
			if _, err := run.Compare(scores, audits); err != ErrProtocol {
				t.Fatal("unchanged completion accepted", err)
			}
			scores[on].Complete = false
			if r := compare("regression"); r.Used != (Count{Tasks: 9}) ||
				r.On.Completion != (Count{Tasks: 10, Total: 9}) || r.Off.Completion != (Count{Tasks: 10, Total: 10}) {
				t.Fatal("unchanged treatment scored incorrectly", r)
			}
			scores[on].Changed = true
			scores[on].Complete = true
			audits[on].Application = "different"
			if r := compare("inconclusive"); r.Used.Tasks != 10 || r.Used.Total != 0 {
				t.Fatal("different edit omitted", r)
			}
			audits[on].Application = "matched"
			fullScores := scores
			scores = scores[:19]
			scores[on].Repeated = 1
			if r := compare("inconclusive"); r.On.Retries != (Count{Tasks: 9, Total: 1}) || r.Off.Retries != (Count{Tasks: 9}) ||
				r.On.Completion != (Count{Tasks: 9, Total: 9}) || r.Off.Completion != r.On.Completion ||
				r.Exclusions["incomplete_trace"] != 1 || r.Exclusions["unverified_outcome"] != 1 || len(r.Exclusions) != 2 {
				t.Fatal("incomplete retry comparison", r)
			}
			scores[on].Complete = false
			compare("regression")
			scores[on].Complete = true
			scores = fullScores
			compare("tradeoff")
			scores = scores[:19]
			scores = append(scores, scores[0])
			if _, err := run.Compare(scores, audits); err == nil {
				t.Fatal("duplicate ticket")
			}
		}
	}
}
