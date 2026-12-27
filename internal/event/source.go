package event

// Source describes a versioned producer. No live adapter is enabled yet.
type Source struct {
	Client    string
	Transport string
	Version   int
}

func Fixture() Source { return Source{Client: "fixture", Transport: "replay", Version: 1} }

func (s Source) CanRecord() bool { return s == Fixture() }
