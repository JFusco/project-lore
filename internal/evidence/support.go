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
	// Build a bipartite matching between tasks and revision pairs. A task
	// with two eligible changes can give up a shared pair so another task
	// can contribute. The queue bounds each graph to 256 receipts.
	var tasks []string
	choices := make(map[string][]int)
	for i, r := range records {
		if r.Outcome != outcome || r.Task == "" || r.Transition == "" || blocked[r.Transition] {
			continue
		}
		if len(choices[r.Task]) == 0 {
			tasks = append(tasks, r.Task)
		}
		choices[r.Task] = append(choices[r.Task], i)
	}
	assigned := make(map[string]int)
	var place func(string, map[string]bool) bool
	place = func(task string, seen map[string]bool) bool {
		if seen[task] {
			return false
		}
		seen[task] = true
		// Prefer an unused change before displacing an earlier receipt.
		for _, i := range choices[task] {
			key := records[i].Transition
			if _, used := assigned[key]; !used {
				assigned[key] = i
				return true
			}
		}
		for _, i := range choices[task] {
			key := records[i].Transition
			if place(records[assigned[key]].Task, seen) {
				assigned[key] = i
				return true
			}
		}
		return false
	}
	for _, task := range tasks {
		place(task, make(map[string]bool))
	}
	ids := make([]int64, 0, len(assigned))
	for i, r := range records {
		if j, ok := assigned[r.Transition]; ok && j == i {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

func Eligible(support int) bool { return support >= 2 }
