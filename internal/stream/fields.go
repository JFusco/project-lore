package stream

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/content"
)

type Fields map[string]json.RawMessage

// Exact keys only. Reject duplicate fields before selecting values. Raw
// commands, messages and nested payloads never enter the observation type.
func Object(line []byte) Fields {
	if !utf8.Valid(line) || !json.Valid(line) {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(line))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	f := Fields{}
	for d.More() {
		k, err := d.Token()
		key, ok := k.(string)
		if err != nil || !ok || f[key] != nil || len(f) >= 64 {
			return nil
		}
		var v json.RawMessage
		if d.Decode(&v) != nil {
			return nil
		}
		f[key] = v
	}
	return f
}

func (f Fields) Text(key string) string { return f.Bounded(key, 128) }
func (f Fields) Bounded(key string, limit int) string {
	var s string
	if len(f[key]) > 8*limit || json.Unmarshal(f[key], &s) != nil || len(s) > limit || strings.ContainsRune(s, utf8.RuneError) {
		return ""
	}
	return s
}

// Display accepts one scalar string. Never format an arbitrary JSON object.
func (f Fields) Display(key string) content.Value {
	var s string
	if json.Unmarshal(f[key], &s) != nil {
		return content.Value{}
	}
	return content.Filter(s)
}

func (f Fields) Count(key string) *uint32 {
	var n *uint32
	if json.Unmarshal(f[key], &n) != nil {
		return nil
	}
	return n
}
