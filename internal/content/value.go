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
var sensitive = regexp.MustCompile(`(?i)authorization|bearer\s|cookie|private[ _-]?key|secret|password|passwd|api[ _-]?key|token\b|credential|[a-z]+://[^\s/]+@|(?:^|[^a-z0-9])sk-[a-z0-9_-]{8,}|(?:gh[pousr]_|github_pat_|xox[baprs]-|AKIA)[a-z0-9_-]{8,}|/Users/|/home/|[a-z]:\\Users\\|[\x00-\x08\x0b\x0c\x0e-\x1f\x7f\x{202a}-\x{202e}\x{2066}-\x{2069}]`)

// Count leading symbols too. Only uniform dash and equals separators are
// exempt, and a separator must never hide a later match in the same value.
var longRun = regexp.MustCompile(`[a-zA-Z0-9_+/=-]{40,}`)

func hasLongValue(text string) bool {
	for _, run := range longRun.FindAllString(text, -1) {
		if strings.Trim(run, "-") != "" && strings.Trim(run, "=") != "" {
			return true
		}
	}
	return false
}

func Filter(text string) Value {
	if !utf8.ValidString(text) || sensitive.MatchString(text) || hasLongValue(text) {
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

var nonDisplay = regexp.MustCompile("(?im)\x60\x60\x60|~~~|[{}]|</?(thinking|reasoning|analysis|think)\\b|^diff --git ")

// Conversation is a second line of defense for a selected display field.
// The caller must exclude code, packets, provider data and reasoning first.
func Conversation(text string) Value {
	if nonDisplay.MatchString(text) || strings.HasPrefix(strings.TrimSpace(text), "[") {
		return Value{Redacted: true}
	}
	return Filter(text)
}
