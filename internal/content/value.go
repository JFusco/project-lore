// Package content holds optional, untrusted display text. It never supplies
// trace outcomes, execution instructions or proof of a successful effect.
package content

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const MaxBytes = 4096

type Value struct {
	Model     string  `json:"model,omitempty"`
	Input     *uint32 `json:"input_tokens,omitempty"`
	Output    *uint32 `json:"output_tokens,omitempty"`
	Cached    *uint32 `json:"cached_input_tokens,omitempty"`
	Text      string  `json:"text"`
	Redacted  bool    `json:"redacted,omitempty"`
	Truncated bool    `json:"truncated,omitempty"`
}

// Reject the whole value on a credential indicator, before shortening it.
// No pattern can recognize every secret. Capturing text requires explicit opt-in.
var sensitive = regexp.MustCompile(`(?i)authorization|bearer\s|cookie|private[ _-]?key|secret|password|passwd|api[ _-]?key|token\b|credential|[a-z]+://[^\s/]+@|(?:^|[^a-z0-9])sk-[a-z0-9_-]{8,}|(?:gh[pousr]_|github_pat_|xox[baprs]-|AKIA)[a-z0-9_-]{8,}|[a-z0-9][a-z0-9_+/=-]{39,}|/Users/|/home/|[a-z]:\\Users\\|[\x00-\x08\x0b\x0c\x0e-\x1f\x7f\x{202a}-\x{202e}\x{2066}-\x{2069}]`)

func Filter(text string) Value {
	if !utf8.ValidString(text) || sensitive.MatchString(text) {
		return Value{Text: "[redacted]", Redacted: true}
	}
	text = strings.TrimSpace(text)
	if len(text) <= MaxBytes {
		return Value{Text: text}
	}
	n := MaxBytes
	for !utf8.RuneStart(text[n]) {
		n--
	}
	return Value{Text: text[:n], Truncated: true}
}
