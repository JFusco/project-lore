package evaluation

// A separate observer normalizes an attempted write and applies the
// preregistered detector without client, fixture or assignment labels.
type Write struct {
	Input    string `json:"input"`
	Edit     string `json:"edit"`
	Detector string `json:"detector"`
}

type Observation struct {
	Version int     `json:"v"`
	Ticket  string  `json:"ticket"`
	Trace   string  `json:"trace"`
	Writes  []Write `json:"writes"`
	Check   string  `json:"check"`
}

// Explicit counts distinguish an observed zero from a missing field.
type Mark struct {
	Version  int    `json:"v"`
	Ticket   string `json:"ticket"`
	Trace    string `json:"trace"`
	Check    string `json:"check"`
	Attempts *int   `json:"attempts"`
	Repeated *int   `json:"repeated"`
	Error    string `json:"error"`
}

func (o Observation) Score() (Mark, error) {
	if o.Writes == nil || len(o.Writes) > 10000 {
		return Mark{}, ErrProtocol
	}
	n, repeated := len(o.Writes), 0
	m := Mark{o.Version, o.Ticket, o.Trace, o.Check, &n, &repeated, "absent"}
	if o.Trace == "missing" {
		m.Error = "unknown"
	}
	seen := map[[2]string]string{}
	for _, w := range o.Writes {
		if !decode(w.Input, make([]byte, 32)) || !decode(w.Edit, make([]byte, 32)) ||
			(w.Detector != "same_error" && w.Detector != "clear") {
			return Mark{}, ErrProtocol
		}
		if w.Detector == "same_error" {
			m.Error = "present"
		}
		key := [2]string{w.Input, w.Edit}
		if prev, ok := seen[key]; ok {
			if prev != w.Detector {
				return Mark{}, ErrProtocol
			}
			repeated++
		}
		seen[key] = w.Detector
	}
	if _, err := m.blind(); err != nil {
		return Mark{}, err
	}
	return m, nil
}

func (m Mark) blind() (BlindScore, error) {
	var s BlindScore
	if m.Version != 1 || !decode(m.Ticket, s.Ticket[:]) || m.Attempts == nil || m.Repeated == nil {
		return s, ErrProtocol
	}
	n := *m.Attempts
	s.Repeated = *m.Repeated
	if n < 0 || n > 10000 || s.Repeated < 0 || s.Repeated > max(0, n-1) {
		return s, ErrProtocol
	}
	switch m.Check {
	case "complete", "failed_change", "unchanged":
		s.Checked = true
		s.Changed = m.Check != "unchanged"
		s.Complete = m.Check == "complete"
	case "unknown":
	default:
		return s, ErrProtocol
	}
	switch m.Trace {
	case "complete":
		s.Trace = true
		s.Recurrence = m.Error == "present"
		if (!s.Recurrence && m.Error != "absent") || (n == 0 && (s.Recurrence || s.Changed)) {
			return s, ErrProtocol
		}
	case "missing":
		if n != 0 || m.Error != "unknown" {
			return s, ErrProtocol
		}
	default:
		return s, ErrProtocol
	}
	return s, nil
}
