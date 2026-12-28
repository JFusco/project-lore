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

func (s Source) IsStream() bool { return s == CodexCLI() || s == ClaudeCode() }

// Live identifies the recorder protocol, never an installed adapter or grant.
func Live(client string) Source { return Source{Client: client, Transport: "live", Version: 1} }
func (s Source) IsLive() bool {
	return s == Live("codex-cli") || s == Live("claude-code") || s == Live("codex-desktop")
}
func (s Source) CanRecord() bool { return s == Fixture() || s.IsStream() || s.IsLive() }
