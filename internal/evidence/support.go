package evidence

// Support names independent tasks eligible for human review. It grants no
// permission to save or apply guidance.
type Support struct {
	Tasks    []int64 `json:"tasks"`
	Eligible bool    `json:"eligible"`
}

// Record represents a checked case in one rule. The task and transition
// keys are scoped aliases, never labels supplied by a model.
type Record struct {
	ID               int64
	Task, Transition string
	Outcome          Outcome
	Disputed         bool
}

// Contributors returns case aliases in receipt order. A dispute withdraws
// credit even when it arrives through a different copy of the transition.
func Contributors(records []Record, outcome Outcome) []int64 {
	blocked := make(map[string]bool)
	for _, r := range records {
		if r.Disputed {
			blocked[r.Transition] = true
		}
	}
	seen := make(map[string]bool)
	tasks := make(map[string]bool)
	ids := []int64{}
	for _, r := range records {
		if r.Outcome != outcome || r.Task == "" || r.Transition == "" || blocked[r.Transition] {
			continue
		}
		duplicate := seen[r.Transition] || tasks[r.Task]
		seen[r.Transition], tasks[r.Task] = true, true
		if !duplicate {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

func Eligible(support int) bool { return support >= 2 }
