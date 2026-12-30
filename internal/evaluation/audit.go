package evaluation

// The independent observer records the actual scope. An incompatible
// manifest, fixture or lesson is an exclusion, never a reason to reassign.
type Witness struct {
	Ticket      string `json:"ticket"`
	Manifest    string `json:"manifest"`
	Fixture     string `json:"fixture"`
	Isolation   string `json:"isolation"`
	Exposure    string `json:"exposure"`
	Application string `json:"application"`
	Lesson      *int64 `json:"lesson"`
	Revision    *int   `json:"lesson_version"`
}

func (w Witness) audit() (Audit, error) {
	var a Audit
	if !decode(w.Ticket, a.Ticket[:]) || !decode(w.Manifest, a.Manifest[:]) || !decode(w.Fixture, a.Fixture[:]) || w.Lesson == nil || w.Revision == nil {
		return a, ErrProtocol
	}
	a.Lesson, a.Version = *w.Lesson, *w.Revision
	if a.Lesson < 0 || a.Lesson > 1<<53-1 || a.Version < 0 || a.Version > 64 || (a.Lesson == 0) != (a.Version == 0) {
		return a, ErrProtocol
	}
	a.Contaminated = w.Isolation == "contaminated"
	a.Isolated = w.Isolation == "verified"
	if !a.Isolated && w.Isolation != "unknown" && w.Isolation != "contaminated" {
		return a, ErrProtocol
	}
	switch w.Exposure {
	case "unknown":
	case "miss":
		a.Observed = true
	case "retrieved", "delivered":
		a.Observed = true
		a.Retrieved = true
		a.Delivered = w.Exposure == "delivered"
	default:
		return a, ErrProtocol
	}
	a.Application = w.Application
	if a.Application != "unknown" && (!a.Delivered || (a.Application != "matched" && a.Application != "different")) {
		return a, ErrProtocol
	}
	return a, nil
}

type ComparisonInput struct {
	Version int       `json:"v"`
	Frozen  Frozen    `json:"frozen"`
	Scores  []Mark    `json:"scores"`
	Audits  []Witness `json:"audits"`
}

type StudyReport struct {
	Version int          `json:"v"`
	Pin     string       `json:"pin"`
	Results []Comparison `json:"results"`
}

// Compare joins by ticket, never input order. Leave absent observations
// assigned. The existing evaluator owns the per-receiver decision rule.
func (in ComparisonInput) Compare() (StudyReport, error) {
	runs, index, err := in.Frozen.restore()
	if err != nil || in.Version != 1 || in.Scores == nil || in.Audits == nil || len(in.Scores) > len(index) || len(in.Audits) > len(index) {
		return StudyReport{}, ErrProtocol
	}
	scores := make([][]BlindScore, len(runs))
	audits := make([][]Audit, len(runs))
	marks := map[string]Mark{}
	for _, m := range in.Scores {
		i, ok := index[m.Ticket]
		s, err := m.blind()
		if !ok || err != nil {
			return StudyReport{}, ErrProtocol
		}
		marks[m.Ticket] = m
		scores[i] = append(scores[i], s)
	}
	for _, w := range in.Audits {
		i, ok := index[w.Ticket]
		a, err := w.audit()
		if !ok || err != nil {
			return StudyReport{}, ErrProtocol
		}
		if m, present := marks[w.Ticket]; present && a.Application != "unknown" &&
			(m.Check == "unchanged" || m.Trace == "complete" && *m.Attempts == 0) {
			return StudyReport{}, ErrProtocol
		}
		audits[i] = append(audits[i], a)
	}
	result := StudyReport{Version: 1, Pin: in.Frozen.Pin}
	for i, run := range runs {
		comparison, err := run.Compare(scores[i], audits[i])
		if err != nil {
			return StudyReport{}, err
		}
		result.Results = append(result.Results, comparison)
	}
	return result, nil
}
