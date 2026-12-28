package cli_test

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestSyntheticCheckReport(t *testing.T) {
	var result struct {
		Mode  string `json:"mode"`
		Cases []struct {
			Outcome string `json:"outcome"`
			Support int    `json:"independent_cases"`
		} `json:"cases"`
		Review struct {
			Tasks    []int `json:"tasks"`
			Eligible bool  `json:"eligible"`
		} `json:"draft_support"`
	}
	out := invoke(t, 0, nil, "demo", "--checks", "--json")
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatal(err)
	}
	if result.Mode != "synthetic_checks" || !result.Review.Eligible || !slices.Equal(result.Review.Tasks, []int{7, 8}) {
		t.Fatal(out)
	}
	var counts []int
	for _, c := range result.Cases {
		counts = append(counts, c.Support)
	}
	if !slices.Equal(counts, []int{0, 0, 0, 0, 0, 0, 1, 1, 2}) || result.Cases[0].Outcome != "failure_persisted" || result.Cases[1].Outcome != "unchanged" {
		t.Fatal(out)
	}
	invoke(t, 2, nil, "replay", "--checks")
}
