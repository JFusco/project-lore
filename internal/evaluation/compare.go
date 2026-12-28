// Package evaluation compares paired, held-out simulations. It never updates
// the lesson journal or interprets a model's claim as a verified effect.
package evaluation

import "encoding/json"

// Count always carries its own denominator. For retries the numerator is a
// number of calls, which can be larger than the number of comparable tasks.
type Count struct {
	Total int `json:"total"`
	Tasks int `json:"tasks"`
}

func (c *Count) add(n int) { c.Total += n; c.Tasks++ }

// An unavailable numerator must not look like a measured zero.
func (c Count) MarshalJSON() ([]byte, error) {
	if c.Tasks == 0 {
		return []byte(`{"total":null,"tasks":0}`), nil
	}
	type measured Count
	return json.Marshal(measured(c))
}

type Metrics struct {
	Recurrence Count `json:"recurrence"`
	Retries    Count `json:"avoidable_calls"`
	Completion Count `json:"verified_completion"`
}

type Report struct {
	Client     string         `json:"client"`
	Version    int            `json:"lesson_version"`
	Assigned   int            `json:"assigned_pairs"`
	Exclusions map[string]int `json:"exclusions"`
	Retrieved  Count          `json:"retrieved"`
	Delivered  Count          `json:"delivered"`
	Used       Count          `json:"observed_use"`
	Off        Metrics        `json:"off"`
	On         Metrics        `json:"on"`
	Assessment string         `json:"assessment"`
}

type observation struct {
	retrieved, delivered, used bool
	trace                      bool
	useKnown                   bool
	recurrence, retries        int
	outcomeKnown, complete     bool
}

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Exclude both halves of a pair from an affected metric. Never select
// the treatment group by whether retrieval or application succeeded.
func (r *Report) observe(off, on observation) {
	r.Assigned++
	r.Retrieved.add(flag(on.retrieved))
	r.Delivered.add(flag(on.delivered))
	if on.useKnown {
		r.Used.add(flag(on.used))
	}
	if off.trace && on.trace {
		r.Off.Recurrence.add(off.recurrence)
		r.On.Recurrence.add(on.recurrence)
		r.Off.Retries.add(off.retries)
		r.On.Retries.add(on.retries)
	} else {
		r.Exclusions["incomplete_trace"]++
	}
	if off.outcomeKnown && on.outcomeKnown {
		r.Off.Completion.add(flag(off.complete))
		r.On.Completion.add(flag(on.complete))
	} else {
		r.Exclusions["unverified_outcome"]++
	}
}

func (r Report) assess() string {
	a, b := r.Off, r.On
	if b.Completion.Tasks == 0 {
		return "unmeasured"
	}
	if b.Completion.Total < a.Completion.Total {
		return "regression"
	}
	// Incomplete pairs cannot support a positive recommendation.
	if b.Completion.Tasks != r.Assigned || b.Recurrence.Tasks != r.Assigned {
		return "inconclusive"
	}
	if b.Recurrence.Total > a.Recurrence.Total || b.Retries.Total > a.Retries.Total {
		return "tradeoff"
	}
	if b.Completion.Total > a.Completion.Total || b.Recurrence.Total < a.Recurrence.Total || b.Retries.Total < a.Retries.Total {
		return "improved"
	}
	return "no_gain"
}
