package cli_test

import (
	"encoding/json"
	"strings"
	"testing"
)

const syntheticBatch = `{"v":1,"batch":{"client":"codex-cli","lesson_version":2,"pairs":[`

func TestEffectivenessKeepsAssignmentsAndIndependentDenominators(t *testing.T) {
	in := syntheticBatch + `
        {"cents":703,"off":["omit_zero","verify","omit_zero","format"],"on":["retrieve","deliver","apply","verify","verify"]},
        {"cents":409,"off":["format"],"on":["retrieve","deliver","format","apply"]},
        {"cents":906,"off":["format"],"on":["retrieve","other_error","trace_lost"]},
        {"cents":307,"off":["format"],"on":["interrupt"]}
    ]}}`
	out := invoke(t, 0, strings.NewReader(in), "demo", "--effectiveness", "--stdin", "--json")
	type count struct{ Total, Tasks int }
	type metrics struct {
		Recurrence count
		Calls      count `json:"avoidable_calls"`
		Completion count `json:"verified_completion"`
	}
	var result struct {
		Version int
		Mode    string
		Results []struct {
			Client, Assessment   string
			Version              int `json:"lesson_version"`
			Assigned             int `json:"assigned_pairs"`
			Retrieved, Delivered count
			Used                 count `json:"observed_use"`
			Off, On              metrics
			Exclusions           map[string]int
		}
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil || result.Version != 1 || result.Mode != "synthetic_pairs" || len(result.Results) != 1 {
		t.Fatal(out)
	}
	r := result.Results[0]
	if r.Client != "codex-cli" || r.Version != 2 || r.Assigned != 4 ||
		r.Retrieved != (count{3, 4}) || r.Delivered != (count{2, 4}) || r.Used != (count{1, 2}) ||
		r.Off != (metrics{count{1, 2}, count{1, 2}, count{3, 3}}) ||
		r.On != (metrics{count{0, 2}, count{1, 2}, count{2, 3}}) ||
		r.Exclusions["incomplete_trace"] != 2 || r.Exclusions["unverified_outcome"] != 1 ||
		r.Assessment != "regression" {
		t.Fatal(out)
	}
}

func TestEffectivenessPreservesUnknownsAndPenalizesLowerCompletion(t *testing.T) {
	in := syntheticBatch + `{"cents":703,"off":["format"],"on":["retrieve","deliver","apply","interrupt"]}]}}`
	out := invoke(t, 0, strings.NewReader(in), "demo", "--effectiveness", "--stdin", "--json")
	if !strings.Contains(out, `"verified_completion":{"total":null,"tasks":0}`) || !strings.Contains(out, `"assessment":"unmeasured"`) {
		t.Fatal(out)
	}
	in = syntheticBatch + `{"cents":703,"off":["omit_zero","omit_zero","format"],"on":["other_error"]}]}}`
	if out := invoke(t, 0, strings.NewReader(in), "demo", "--effectiveness", "--stdin"); !strings.Contains(out, "regression") {
		t.Fatal(out)
	}
}

func TestEffectivenessScoresUnchangedTargetWithCompleteTrace(t *testing.T) {
	for _, tt := range []struct {
		name, suffix      string
		offTotal, onTotal string
		tasks, excluded   int
		assessment        string
	}{
		{"complete trace", "", "1", "0", 1, 0, "regression"},
		{"lost trace", `,"trace_lost"`, "null", "null", 0, 1, "unmeasured"},
		{"interrupted", `,"interrupt"`, "null", "null", 0, 1, "unmeasured"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := syntheticBatch + `{"cents":703,"off":["format"],"on":["retrieve","deliver","read"` + tt.suffix + `]}]}}`
			out := invoke(t, 0, strings.NewReader(in), "demo", "--effectiveness", "--stdin", "--json")
			type count struct {
				Total json.RawMessage
				Tasks int
			}
			var result struct {
				Results []struct {
					Off, On struct {
						Completion count `json:"verified_completion"`
					}
					Used       count `json:"observed_use"`
					Exclusions map[string]int
					Assessment string
				}
			}
			if err := json.Unmarshal([]byte(out), &result); err != nil || len(result.Results) != 1 {
				t.Fatal(out)
			}
			r := result.Results[0]
			if string(r.Off.Completion.Total) != tt.offTotal || r.Off.Completion.Tasks != tt.tasks ||
				string(r.On.Completion.Total) != tt.onTotal || r.On.Completion.Tasks != tt.tasks ||
				string(r.Used.Total) != "null" || r.Used.Tasks != 0 ||
				r.Exclusions["unverified_outcome"] != tt.excluded || r.Assessment != tt.assessment {
				t.Fatal(out)
			}
		})
	}
}

func TestEffectivenessRejectsInvalidPairsWithoutDisclosure(t *testing.T) {
	pair := `{"cents":703,"off":["format"],"on":["retrieve","deliver","apply"]}`
	valid := syntheticBatch + pair + `]}}`
	for _, bad := range []string{
		strings.Replace(valid, `"v":1`, `"v":2`, 1),
		strings.Replace(valid, `"v":1`, `"v":1,"v":1`, 1),
		strings.Replace(valid, "codex-cli", "DEMO_SECRET", 1),
		strings.Replace(valid, "703", "501", 1),
		strings.Replace(valid, "703", `703,"expected":"DEMO_SECRET"`, 1),
		strings.Replace(valid, "apply", "DEMO_SECRET", 1),
		strings.Replace(valid, `"retrieve",`, "", 1),
		strings.Replace(valid, "format", "retrieve", 1),
		strings.Replace(valid, `"format"`, strings.Repeat(`"format",`, 3)+`"format"`, 1),
		syntheticBatch + pair + "," + pair + `]}}`,
		valid + strings.Repeat(" ", 16<<10),
	} {
		invoke(t, 2, strings.NewReader(bad), "demo", "--effectiveness", "--stdin", "--json")
	}
	invoke(t, 2, nil, "demo", "--checks", "--effectiveness")
	invoke(t, 2, nil, "demo", "--stdin")
}
