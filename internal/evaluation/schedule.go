package evaluation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
)

// Study identifies the independently retained candidate and protocol.
// Policy covers the task family, approved content, budget, held-out
// inventory, isolation controls and detector. All inputs are private.
type Study struct {
	Version   int         `json:"v"`
	Candidate string      `json:"candidate"`
	Policy    string      `json:"policy"`
	Lesson    int64       `json:"lesson"`
	Revision  int         `json:"lesson_version"`
	Receivers []Inventory `json:"receivers"`
}

type Inventory struct {
	Client   string   `json:"client"`
	Build    string   `json:"build"`
	Fixtures []string `json:"fixtures"`
}

type Slot struct {
	Client   string `json:"client"`
	Manifest string `json:"manifest"`
	Fixture  string `json:"fixture"`
	Ticket   string `json:"ticket"`
	Arm      string `json:"arm"`
}

type Schedule struct {
	Study Study  `json:"study"`
	Slots []Slot `json:"slots"`
}

// Store Pin independently before dispatch. It compares a schedule to that
// commitment. It does not authenticate who produced an assignment or score.
type Frozen struct {
	Version  int      `json:"v"`
	Pin      string   `json:"pin"`
	Schedule Schedule `json:"schedule"`
}

func decode(s string, dst []byte) bool {
	if len(s) != 2*len(dst) {
		return false
	}
	if _, err := hex.Decode(dst, []byte(s)); err != nil || hex.EncodeToString(dst) != s {
		return false
	}
	return slices.ContainsFunc(dst, func(b byte) bool { return b != 0 })
}

func digest(v any) [32]byte {
	// Only fixed structs of validated strings, integers and slices.
	raw, _ := json.Marshal(v)
	return sha256.Sum256(raw)
}

func (s Study) protocols() ([]Protocol, error) {
	if s.Version != 1 || s.Lesson > 1<<53-1 || len(s.Receivers) != 3 || !decode(s.Candidate, make([]byte, 20)) || !decode(s.Policy, make([]byte, 32)) {
		return nil, ErrProtocol
	}
	seen := map[string]bool{}
	var out []Protocol
	for _, r := range s.Receivers {
		if seen[r.Client] || !decode(r.Build, make([]byte, 32)) || len(r.Fixtures) != PairCount {
			return nil, ErrProtocol
		}
		seen[r.Client] = true
		p := Protocol{Client: r.Client, Version: s.Revision, Lesson: s.Lesson, Manifest: digest(struct {
			Study  Study
			Client string
		}{s, r.Client})}
		for i, f := range r.Fixtures {
			if !decode(f, p.Fixtures[i][:]) {
				return nil, ErrProtocol
			}
		}
		if !p.valid() {
			return nil, ErrProtocol
		}
		out = append(out, p)
	}
	return out, nil
}

func Freeze(s Study) (Frozen, error) {
	protocols, err := s.protocols()
	if err != nil {
		return Frozen{}, err
	}
	f := Frozen{Version: 1, Schedule: Schedule{Study: s}}
	for _, p := range protocols {
		pilot, err := Register(p)
		if err != nil {
			return Frozen{}, err
		}
		for _, a := range pilot.Schedule() {
			arm := "off"
			if a.On {
				arm = "on"
			}
			f.Schedule.Slots = append(f.Schedule.Slots, Slot{p.Client, hex.EncodeToString(p.Manifest[:]), hex.EncodeToString(a.Fixture[:]), hex.EncodeToString(a.Ticket[:]), arm})
		}
	}
	pin := digest(f.Schedule)
	f.Pin = hex.EncodeToString(pin[:])
	if _, _, err = f.restore(); err != nil {
		return Frozen{}, err
	}
	return f, nil
}

const slotsPerReceiver = 2 * PairCount

// Reload only the pinned assignment, validating every pair and the
// global ticket namespace. Never randomize again during comparison.
func (f Frozen) restore() ([]Pilot, map[string]int, error) {
	protocols, err := f.Schedule.Study.protocols()
	var pin [32]byte
	if err != nil || f.Version != 1 || len(f.Schedule.Slots) != len(protocols)*slotsPerReceiver || !decode(f.Pin, pin[:]) || digest(f.Schedule) != pin {
		return nil, nil, ErrProtocol
	}
	index := map[string]int{}
	runs := make([]Pilot, len(protocols))
	for i, p := range protocols {
		runs[i].protocol = p
		for j := range runs[i].schedule {
			slot := f.Schedule.Slots[i*slotsPerReceiver+j]
			a := Assignment{On: slot.Arm == "on", Fixture: p.Fixtures[j/2]}
			if _, seen := index[slot.Ticket]; seen || slot.Client != p.Client || slot.Manifest != hex.EncodeToString(p.Manifest[:]) ||
				slot.Fixture != hex.EncodeToString(a.Fixture[:]) || !decode(slot.Ticket, a.Ticket[:]) ||
				!a.On && slot.Arm != "off" || j%2 == 1 && a.On == runs[i].schedule[j-1].On {
				return nil, nil, ErrProtocol
			}
			runs[i].schedule[j] = a
			index[slot.Ticket] = i
		}
	}
	return runs, index, nil
}

// Tickets sorts the random identifiers independently of arm, pair or client.
func (f Frozen) Tickets() ([]string, error) {
	_, index, err := f.restore()
	if err != nil {
		return nil, err
	}
	tickets := make([]string, 0, len(index))
	for k := range index {
		tickets = append(tickets, k)
	}
	slices.Sort(tickets)
	return tickets, nil
}
