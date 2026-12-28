package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/evidence"
)

type checkExample struct {
	Name    string           `json:"case"`
	Outcome evidence.Outcome `json:"outcome"`
	Support int              `json:"independent_cases"`
}

type checkReport struct {
	Version int              `json:"version"`
	Mode    string           `json:"mode"`
	Cases   []checkExample   `json:"cases"`
	Review  evidence.Support `json:"draft_support"`
}

// Synthetic artifact aliases 1 and 2 represent the intended file and a
// similarly named fixture. Neither the journal nor a client supplies a verdict.
func checkExamples() checkReport {
	const target = 1
	rule := evidence.Rule{Project: 1, Checkout: 1, Client: 1, Target: target, Prerequisite: 1, Expected: sha256.Sum256([]byte("ready"))}
	trial := func(task, from, to, actual int64, effect evidence.Effect, after []byte) evidence.Trial {
		return evidence.Trial{
			Before: rule.Inspect(from, target, []byte("pending")),
			Change: evidence.Change{Rule: rule, Task: task, From: from, To: to, Effect: effect},
			After:  rule.Inspect(to, actual, after),
		}
	}
	ready := []byte("ready")
	first := trial(7, 13, 14, target, evidence.Confirmed, ready)
	examples := []struct {
		name  string
		trial evidence.Trial
	}{
		{"Still failing after edit", trial(1, 1, 2, target, evidence.Confirmed, []byte("waiting"))},
		{"Unchanged retry", trial(2, 3, 3, target, evidence.Confirmed, []byte("pending"))},
		{"Wrong file passed", trial(3, 5, 6, 2, evidence.Confirmed, ready)},
		{"Interrupted write", trial(4, 7, 8, target, evidence.Interrupted, ready)},
		{"Denied write", trial(5, 9, 10, target, evidence.Denied, ready)},
		{"Missing artifact", trial(6, 11, 12, target, evidence.Confirmed, nil)},
		{"First recovery", first},
		{"Replay of first recovery", first},
		{"Independent recovery", trial(8, 15, 16, target, evidence.Confirmed, ready)},
	}
	report := checkReport{Version: 1, Mode: "synthetic_checks"}
	var trials []evidence.Trial
	for _, example := range examples {
		trials = append(trials, example.trial)
		report.Review = evidence.Assess(rule, trials)
		report.Cases = append(report.Cases, checkExample{example.name, example.trial.Outcome(), len(report.Review.Tasks)})
	}
	return report
}

func displayChecks(out io.Writer, machine bool) error {
	report := checkExamples()
	if machine {
		return json.NewEncoder(out).Encode(report)
	}
	var buf bytes.Buffer
	fmt.Fprintln(&buf, "Synthetic evidence · expected target content is “ready”")
	fmt.Fprintf(&buf, "%-28s  %-20s  %s\n", "Case", "Check outcome", "Independent cases")
	for _, c := range report.Cases {
		fmt.Fprintf(&buf, "%-28s  %-20s  %d\n", c.Name, c.Outcome, c.Support)
	}
	if report.Review.Eligible {
		fmt.Fprintln(&buf, "Eligible for one draft. Human review required. Nothing saved.")
	}
	_, err := buf.WriteTo(out)
	return err
}
