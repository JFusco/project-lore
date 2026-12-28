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
	transitions := make(map[string]bool)
	tasks := make(map[string]bool)
	ids := []int64{}
	taskOverlap, transitionOverlap := -1, -1
	for i, r := range records {
		if r.Outcome != outcome || r.Task == "" || r.Transition == "" || blocked[r.Transition] {
			continue
		}
		taskUsed, transitionUsed := tasks[r.Task], transitions[r.Transition]
		if taskUsed || transitionUsed {
			if len(ids) == 1 {
				// Two receipts that each share a different key with the
				// first contributor can form an independent pair.
				switch {
				case taskUsed && !transitionUsed && taskOverlap < 0:
					taskOverlap = i
				case transitionUsed && !taskUsed && transitionOverlap < 0:
					transitionOverlap = i
				}
			}
			continue
		}
		tasks[r.Task], transitions[r.Transition] = true, true
		ids = append(ids, r.ID)
	}
	if len(ids) == 1 && taskOverlap >= 0 && transitionOverlap >= 0 {
		first, second := min(taskOverlap, transitionOverlap), max(taskOverlap, transitionOverlap)
		return []int64{records[first].ID, records[second].ID}
	}
	return ids
}

func Eligible(support int) bool { return support >= 2 }
