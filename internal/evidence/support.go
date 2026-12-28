package evidence

// Support names independent tasks eligible for human review. It grants no
// permission to save or apply guidance.
type Support struct {
	Tasks    []int64 `json:"tasks"`
	Eligible bool    `json:"eligible"`
}

type transition struct{ from, to int64 }

func (c Change) revisions() transition { return transition{c.From, c.To} }

// Assess compares a single rule in receipt order. A subsequent dispute
// withdraws credit even when it arrives through a copy of the transition.
func Assess(rule Rule, trials []Trial) Support {
	disputed := make(map[transition]bool)
	for _, t := range trials {
		if c := t.Change; c.Rule == rule && c.Effect == Disputed {
			disputed[c.revisions()] = true
		}
	}
	seen := make(map[transition]bool)
	tasks := make(map[int64]bool)
	result := Support{Tasks: []int64{}}
	for _, t := range trials {
		c := t.Change
		if c.Rule != rule || t.Outcome() != Recovered || disputed[c.revisions()] {
			continue
		}
		key := c.revisions()
		duplicate := seen[key] || tasks[c.Task]
		seen[key], tasks[c.Task] = true, true
		if !duplicate {
			result.Tasks = append(result.Tasks, c.Task)
		}
	}
	result.Eligible = len(result.Tasks) >= 2
	return result
}
