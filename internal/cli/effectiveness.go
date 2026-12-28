package cli

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/evaluation"
)

type comparisonReport struct {
	Version int                 `json:"version"`
	Mode    string              `json:"mode"`
	Mistake string              `json:"mistake"`
	Results []evaluation.Report `json:"results"`
}

func rate(c evaluation.Count) string {
	if c.Tasks == 0 {
		return "unknown"
	}
	return fmt.Sprintf("%d/%d", c.Total, c.Tasks)
}

var errComparison = errors.New("Invalid synthetic comparison. Supply one v1 batch with matched tasks.")

func displayComparison(in io.Reader, out io.Writer, machine, stdin bool) error {
	batches := evaluation.Examples()
	if stdin {
		if in == nil {
			return errComparison
		}
		const maxBytes = 16 << 10
		raw, err := io.ReadAll(io.LimitReader(in, maxBytes+1))
		if err != nil {
			return errFixtureRead
		}
		var request struct {
			Version int              `json:"v"`
			Batch   evaluation.Batch `json:"batch"`
		}
		if len(raw) > maxBytes || jsonv2.Unmarshal(raw, &request, jsonv2.RejectUnknownMembers(true)) != nil || request.Version != 1 {
			return errComparison
		}
		batches = []evaluation.Batch{request.Batch}
	}
	report := comparisonReport{Version: 1, Mode: "synthetic_pairs", Mistake: "missing leading zero in cents"}
	for _, batch := range batches {
		comparison, err := batch.Compare()
		if err != nil {
			return errComparison
		}
		report.Results = append(report.Results, comparison)
	}
	if machine {
		return json.NewEncoder(out).Encode(report)
	}
	var buf bytes.Buffer
	fmt.Fprintln(&buf, "Held-out simulation · "+report.Mistake)
	fmt.Fprintln(&buf, "Counts per measurable task. No live clients or saved changes.")
	for _, r := range report.Results {
		fmt.Fprintf(&buf, "\n%s · lesson v%d · %d assigned pairs · %s\n", r.Client, r.Version, r.Assigned, r.Assessment)
		fmt.Fprintln(&buf, "Memory    Recurrence   Extra calls   Verified completion")
		row := func(name string, m evaluation.Metrics) {
			fmt.Fprintf(&buf, "%-10s%-13s%-14s%s\n", name, rate(m.Recurrence), rate(m.Retries), rate(m.Completion))
		}
		row("Off", r.Off)
		row("On", r.On)
		fmt.Fprintf(&buf, "Retrieved %s · Delivered %s · Observed use %s\n", rate(r.Retrieved), rate(r.Delivered), rate(r.Used))
		if len(r.Exclusions) > 0 {
			fmt.Fprintf(&buf, "Excluded pairs · incomplete trace %d · unverified outcome %d\n", r.Exclusions["incomplete_trace"], r.Exclusions["unverified_outcome"])
		}
	}
	_, err := buf.WriteTo(out)
	return err
}
