package evidence

// Repair observations arrive in durable receipt order. Empty task keys
// identify ineligible work, such as an advice-exposed receiver.
type Repair struct {
	ID                 int64
	Task, Base, Change string
	Outcome            Outcome
}

// Independent fixes each successful change to its first occurrence before
// matching task and base. Otherwise a revert can relabel an earlier repair
// as another task, freeing the original task to contribute twice.
func Independent(all []Repair, want Outcome) []int64 {
	seen := map[string]bool{"": true}
	var records []Record
	for _, r := range all {
		if r.Outcome != want || seen[r.Change] {
			continue
		}
		seen[r.Change] = true
		records = append(records, Record{ID: r.ID, Task: r.Task, Transition: r.Base, Outcome: want})
	}
	return Contributors(records, want)
}
