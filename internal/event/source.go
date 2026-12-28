package event

// Source describes a versioned producer.
type Source struct {
	Client    string
	Transport string
	Version   int
}

func Fixture() Source { return Source{Client: "fixture", Transport: "replay", Version: 1} }

func CodexCLI() Source { return Source{Client: "codex-cli", Transport: "exec-json", Version: 1} }

func ClaudeCode() Source { return Source{Client: "claude-code", Transport: "stream-json", Version: 1} }

func (s Source) IsStream() bool  { return s == CodexCLI() || s == ClaudeCode() }
func (s Source) CanRecord() bool { return s == Fixture() || s.IsStream() }
