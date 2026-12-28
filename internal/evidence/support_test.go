package evidence_test

import (
	"crypto/sha256"
	"slices"
	"testing"

	"github.com/JFusco/project-lore/internal/evidence"
)

func TestIndependentSupport(t *testing.T) {
	rule := evidence.Rule{Project: 1, Checkout: 1, Client: 1, Target: 1, Prerequisite: 1, Expected: sha256.Sum256([]byte("ready"))}
	fix := func(r evidence.Rule, task, from int64) evidence.Trial {
		return evidence.Trial{
			Before: r.Inspect(from, 1, []byte("pending")),
			After:  r.Inspect(from+1, 1, []byte("ready")),
			Change: evidence.Change{Rule: r, Task: task, From: from, To: from + 1, Effect: evidence.Confirmed},
		}
	}
	first := fix(rule, 1, 1)
	second := fix(rule, 2, 3)
	other := rule
	other.Project++
	changed := rule
	changed.Prerequisite++
	retry := fix(rule, 1, 5)
	copyOfFirst := fix(rule, 3, 1)
	wrongRevision := second
	wrongRevision.Change.To++
	wrongCondition := second
	condition := rule
	condition.Expected = sha256.Sum256([]byte("different"))
	wrongCondition.After = condition.Inspect(4, 1, []byte("different"))
	for name, candidate := range map[string]evidence.Trial{
		"same task": retry, "copied transition": copyOfFirst,
		"different project": fix(other, 2, 3), "different prerequisites": fix(changed, 2, 3),
		"unrelated revision": wrongRevision, "different condition": wrongCondition,
	} {
		t.Run(name, func(t *testing.T) {
			s := evidence.Assess(rule, []evidence.Trial{first, candidate})
			if s.Eligible || !slices.Equal(s.Tasks, []int64{1}) {
				t.Fatal(s)
			}
		})
	}
	t.Run("overlapping recoveries", func(t *testing.T) {
		overlap := fix(rule, 1, 3)
		for _, test := range []struct {
			trials []evidence.Trial
			tasks  []int64
		}{
			{[]evidence.Trial{first, overlap, second}, []int64{1, 2}},
			{[]evidence.Trial{overlap, first, second}, []int64{1, 2}},
			{[]evidence.Trial{overlap, second, first}, []int64{2, 1}},
			{[]evidence.Trial{second, overlap, first}, []int64{2, 1}},
		} {
			s := evidence.Assess(rule, test.trials)
			if !s.Eligible || !slices.Equal(s.Tasks, test.tasks) {
				t.Fatalf("support %v, want %v", s, test.tasks)
			}
		}
	})
	t.Run("reassign overlaps to recover all independent cases", func(t *testing.T) {
		// Task 1 can support either of two transitions. Task 2 can only
		// support the first. Task 3 has its own independent change.
		flexible := fix(rule, 1, 3)
		constrained := fix(rule, 2, 1)
		third := fix(rule, 3, 5)
		for _, trials := range [][]evidence.Trial{{first, flexible, constrained, third}, {third, first, constrained, flexible}, {flexible, first, third, constrained}} {
			s := evidence.Assess(rule, trials)
			slices.Sort(s.Tasks)
			if !slices.Equal(s.Tasks, []int64{1, 2, 3}) {
				t.Fatal(s)
			}
		}
	})
	dispute := copyOfFirst
	dispute.Change.Effect = evidence.Disputed
	for _, inputs := range [][]evidence.Trial{{first, second, dispute}, {dispute, first, second}} {
		s := evidence.Assess(rule, inputs)
		if s.Eligible || !slices.Equal(s.Tasks, []int64{2}) {
			t.Fatal(s)
		}
	}
}
