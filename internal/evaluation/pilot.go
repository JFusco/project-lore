package evaluation

import (
	"crypto/rand"
	"errors"
	"slices"
)

const PairCount = 10

var ErrProtocol = errors.New("incomplete or incompatible pilot registration")

// The operator freezes a digest over the candidate, build, policy, inventory,
// budget and lesson content. Each distinct fixture digest covers the failing
// base, task, prerequisites and answer key. No real project grant is copied.
type Protocol struct {
	Client   string
	Lesson   int64
	Version  int
	Manifest [32]byte
	Fixtures [PairCount][32]byte
}

// A private assignment is never sent to the scorer. The fresh worker only
// gets the assigned task. Controls must have no recall, MCP, earlier chat,
// memory, review import, checkpoint or shared profile.
type Assignment struct {
	Ticket  [16]byte
	Fixture [32]byte
	On      bool
}

type Pilot struct {
	protocol Protocol
	schedule [2 * PairCount]Assignment
}

func (p Protocol) valid() bool {
	if (p.Client != "codex-cli" && p.Client != "codex-desktop" && p.Client != "claude-code") || p.Lesson <= 0 || p.Version < 1 || p.Version > 64 || p.Manifest == ([32]byte{}) {
		return false
	}
	for i, f := range p.Fixtures {
		if f == ([32]byte{}) || slices.Contains(p.Fixtures[:i], f) {
			return false
		}
	}
	return true
}

func Register(p Protocol) (Pilot, error) {
	if !p.valid() {
		return Pilot{}, ErrProtocol
	}
	run := Pilot{protocol: p}
	for i, f := range p.Fixtures {
		var coin [1]byte
		rand.Read(coin[:])
		for j := range 2 {
			slot := &run.schedule[2*i+j]
			rand.Read(slot.Ticket[:])
			slot.Fixture = f
			slot.On = int(coin[0]&1) == j
		}
	}
	return run, nil
}

func (p Pilot) Schedule() [2 * PairCount]Assignment { return p.schedule }

// BlindScore is computed without the schedule, receiving only a ticket,
// the predeclared detector, normalized writes and independent check result.
// A repeated identical write with unchanged inputs is one avoidable call.
type BlindScore struct {
	Ticket            [16]byte
	Trace, Recurrence bool
	Repeated          int
	Checked, Complete bool
	Changed           bool // An independent check established a changed artifact.
}

// Audit comes separately from the trusted launcher. Absence of an
// independent witness is unknown, even for an apparent retrieval miss.
type Audit struct {
	Ticket               [16]byte
	Fixture, Manifest    [32]byte
	Isolated, Observed   bool
	Contaminated         bool
	Retrieved, Delivered bool
	Application          string // "matched" or "different" when independently established, otherwise "unknown" or empty.
	Lesson               int64
	Version              int
}

type Comparison struct {
	Report
	Lesson int64 `json:"lesson"`
	Wins   int   `json:"wins"`
	Losses int   `json:"losses"`
	Ties   int   `json:"ties"`
}

// Compare consumes the whole fixed roster, including missing scores.
// This tests the decision rule only. The operator separately validates
// origin, isolation and a single candidate across all three reports.
func (p Pilot) Compare(scores []BlindScore, audits []Audit) (Comparison, error) {
	proto := p.protocol
	if proto.Lesson == 0 || len(scores) > len(p.schedule) || len(audits) > len(p.schedule) {
		return Comparison{}, ErrProtocol
	}
	index := map[[16]byte]int{}
	for i, a := range p.schedule {
		index[a.Ticket] = i
	}
	marks := map[int]BlindScore{}
	for _, s := range scores {
		i, ok := index[s.Ticket]
		if _, seen := marks[i]; !ok || seen || s.Repeated < 0 || s.Repeated > 10000 ||
			!s.Trace && (s.Recurrence || s.Repeated != 0) || s.Changed && !s.Checked || s.Complete && !s.Changed {
			return Comparison{}, ErrProtocol
		}
		marks[i] = s
	}
	logs := map[int]Audit{}
	for _, a := range audits {
		i, ok := index[a.Ticket]
		known := a.Application == "matched" || a.Application == "different"
		if _, seen := logs[i]; !ok || seen || known && !a.Delivered || a.Delivered && !a.Retrieved ||
			!known && a.Application != "" && a.Application != "unknown" {
			return Comparison{}, ErrProtocol
		}
		logs[i] = a
	}
	r := Comparison{Lesson: proto.Lesson, Report: Report{Assigned: PairCount, Client: proto.Client, Version: proto.Version, Assessment: "inconclusive", Exclusions: map[string]int{}}}
	for i := 0; i < len(p.schedule); i += 2 {
		on, off := i, i+1
		if !p.schedule[on].On {
			on, off = off, on
		}
		a, b := logs[off], logs[on]
		x, y := marks[off], marks[on]
		treatmentInScope := b.Isolated && !b.Contaminated && b.Manifest == proto.Manifest && b.Fixture == p.schedule[on].Fixture &&
			b.Lesson == proto.Lesson && b.Version == proto.Version
		if treatmentInScope && b.Observed {
			r.Retrieved.add(flag(b.Retrieved))
			r.Delivered.add(flag(b.Delivered))
			// A witnessed miss is a zero. A delivery alone says nothing
			// about which action the receiver took.
			if b.Delivered && (b.Application == "" || b.Application == "unknown") {
				r.Exclusions["application_unknown"]++
			} else if y.Trace && y.Changed {
				r.Used.add(flag(b.Application == "matched"))
			}
		}
		if b.Contaminated {
			r.Exclusions["treatment_contamination"]++
		}
		if a.Contaminated || a.Retrieved || a.Delivered || a.Lesson != 0 || a.Version != 0 {
			r.Exclusions["control_contamination"]++
			continue
		}
		if b.Contaminated {
			continue
		}
		if !a.Isolated || a.Manifest != proto.Manifest || a.Fixture != p.schedule[off].Fixture || !treatmentInScope {
			r.Exclusions["scope_or_isolation_unknown"]++
			continue
		}
		if !a.Observed || !b.Observed {
			r.Exclusions["exposure_unknown"]++
		}
		if x.Trace && y.Trace {
			r.Off.Recurrence.add(flag(x.Recurrence))
			r.On.Recurrence.add(flag(y.Recurrence))
			r.Off.Retries.add(x.Repeated)
			r.On.Retries.add(y.Repeated)
			switch {
			case x.Recurrence && !y.Recurrence:
				r.Wins++
			case !x.Recurrence && y.Recurrence:
				r.Losses++
			default:
				r.Ties++
			}
		} else {
			r.Exclusions["incomplete_trace"]++
		}
		if x.Checked && y.Checked {
			r.Off.Completion.add(flag(x.Complete))
			r.On.Completion.add(flag(y.Complete))
		} else {
			r.Exclusions["unverified_outcome"]++
		}
	}
	differences := r.Wins + r.Losses
	// Exact one-sided sign test at 5% for this fixed ten-pair design.
	significant := differences >= 5 && r.Losses == 0 || differences >= 8 && r.Losses == 1
	switch {
	case r.On.Completion.Total < r.Off.Completion.Total:
		r.Assessment = "regression"
	case len(r.Exclusions) == 0 && (r.On.Retries.Total > r.Off.Retries.Total || r.Losses > r.Wins):
		r.Assessment = "tradeoff"
	case len(r.Exclusions) == 0 && significant && r.Used.Total > 0:
		r.Assessment = "criterion_met"
	}
	return r, nil
}
