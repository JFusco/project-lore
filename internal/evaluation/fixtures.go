package evaluation

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/JFusco/project-lore/internal/evidence"
)

// Both arms of a case use the same scripted client profile, price, target,
// tool set, budget and independent answer key. The worked example (501)
// is outside this set. No input can supply an expected outcome.
var answers = map[int]string{
	703: "7.03", 1205: "12.05", 409: "4.09", 1804: "18.04",
	906: "9.06", 2301: "23.01", 307: "3.07", 1002: "10.02",
}

type Batch struct {
	Client        string `json:"client"`
	LessonVersion int    `json:"lesson_version"`
	Pairs         []Pair `json:"pairs"`
}

type Pair struct {
	Cents int      `json:"cents"`
	Off   []string `json:"off"`
	On    []string `json:"on"`
}

var ErrFixture = errors.New("invalid simulation")

func (b Batch) Compare() (Report, error) {
	if b.Client != "codex-cli" && b.Client != "claude-code" && b.Client != "codex-desktop" ||
		b.LessonVersion < 1 || b.LessonVersion > 64 || len(b.Pairs) == 0 || len(b.Pairs) > len(answers) {
		return Report{}, ErrFixture
	}
	report := Report{Client: b.Client, Version: b.LessonVersion, Exclusions: map[string]int{}}
	seen := make(map[int]bool)
	for _, p := range b.Pairs {
		if answers[p.Cents] == "" || seen[p.Cents] {
			return Report{}, ErrFixture
		}
		seen[p.Cents] = true
		off, err := execute(p.Cents, p.Off, false)
		if err != nil {
			return Report{}, err
		}
		on, err := execute(p.Cents, p.On, true)
		if err != nil {
			return Report{}, err
		}
		report.observe(off, on)
	}
	report.Assessment = report.assess()
	return report, nil
}

// Each operation runs against a private in-memory target. The simulation
// records use only for an explicit application followed by a measured change.
// Producing the same answer independently does not count as following advice.
func execute(cents int, steps []string, memory bool) (observation, error) {
	if len(steps) == 0 || len(steps) > 12 {
		return observation{}, ErrFixture
	}
	r := observation{trace: true}
	const initial = "pending"
	actual := initial
	applied := false
	writes := 0
	for i, step := range steps {
		var next string
		switch step {
		case "read", "verify":
			continue
		case "retrieve":
			if !memory || r.retrieved {
				return observation{}, ErrFixture
			}
			r.retrieved = true
			continue
		case "deliver":
			if !r.retrieved || r.delivered {
				return observation{}, ErrFixture
			}
			r.delivered = true
			continue
		case "trace_lost", "interrupt":
			if i != len(steps)-1 {
				return observation{}, ErrFixture
			}
			r.trace = false
			if step == "interrupt" {
				return r, nil
			}
			// The external checker can still observe a final target on trace loss.
			continue
		case "omit_zero":
			next = strconv.Itoa(cents/100) + "." + strconv.Itoa(cents%100)
			r.recurrence = 1
		case "format", "apply":
			if step == "apply" && !r.delivered {
				return observation{}, ErrFixture
			}
			next = fmt.Sprintf("%d.%02d", cents/100, cents%100)
		case "other_error":
			next = "unformatted"
		default:
			return observation{}, ErrFixture
		}
		writes++
		if writes > 3 {
			return observation{}, ErrFixture
		}
		// The prior value and inputs have not changed. Reads and verification
		// never count as retries. An identical rewrite cannot earn fresh use.
		if next == actual {
			r.retries++
		} else {
			applied = step == "apply"
		}
		actual = next
	}
	effect := evidence.Compare([]byte(initial), []byte(actual), []byte(answers[cents]))
	changed := effect == evidence.Recovered || effect == evidence.Persisted
	r.outcomeKnown = changed || (r.trace && effect == evidence.Unchanged)
	r.complete = effect == evidence.Recovered
	r.useKnown = changed && r.trace
	r.used = applied && r.useKnown
	return r, nil
}
