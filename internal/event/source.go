package event

// Source describes a versioned producer.
type Source struct {
	Client    string
	Transport string
	Version   int
}

func Fixture() Source { return Source{Client: "fixture", Transport: "replay", Version: 1} }

func CodexCLI() Source { return Source{Client: "codex-cli", Transport: "exec-json", Version: 1} }

func (s Source) CanRecord() bool { return s == Fixture() || s == CodexCLI() }
