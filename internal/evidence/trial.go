package evidence

import "strconv"

func Assess(rule Rule, trials []Trial) Support {
	var records []Record
	for _, t := range trials {
		c := t.Change
		if c.Rule == rule {
			records = append(records, Record{
				ID: c.Task, Task: strconv.FormatInt(c.Task, 10),
				Transition: strconv.FormatInt(c.From, 10) + "/" + strconv.FormatInt(c.To, 10),
				Outcome:    t.Outcome(), Disputed: c.Effect == Disputed,
			})
		}
	}
	tasks := Contributors(records, Recovered)
	return Support{Tasks: tasks, Eligible: Eligible(len(tasks))}
}
