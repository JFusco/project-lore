package evidence

import (
	"bytes"
	"encoding/json"
	"unicode/utf8"
)

const layoutLimit = 64 << 10

// Layout checks a JSON data file without executing project code or trusting
// reported test totals. Only whitespace may change. Freeze the same token
// sequence for the complete trial, including number spellings and key order.
type Layout struct {
	compact, indented []byte
}

func compact(raw []byte) []byte {
	if len(raw) > layoutLimit || !utf8.Valid(raw) {
		return nil
	}
	var buf bytes.Buffer
	if json.Compact(&buf, raw) != nil {
		return nil
	}
	// Bound expansion before indenting a deeply nested document.
	d := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	d.UseNumber()
	depth := 0
	for d.InputOffset() < int64(buf.Len()) {
		tok, err := d.Token()
		if err != nil {
			return nil
		}
		if b, ok := tok.(json.Delim); ok {
			if b == '{' || b == '[' {
				depth++
			} else {
				depth--
			}
			if depth > 32 {
				return nil
			}
		}
	}
	return buf.Bytes()
}

func FailedLayout(raw []byte) (Layout, bool) {
	tokens := compact(raw)
	if tokens == nil {
		return Layout{}, false
	}
	var buf bytes.Buffer
	// The only passing representation must fit, including its final LF.
	if json.Indent(&buf, tokens, "", "  ") != nil || buf.Len()+1 > layoutLimit {
		return Layout{}, false
	}
	l := Layout{tokens, buf.Bytes()}
	return l, l.compare(raw) == Persisted
}

func (l Layout) compare(raw []byte) Outcome {
	if l.compact == nil || !bytes.Equal(compact(raw), l.compact) {
		return Inconclusive
	}
	body, lf := bytes.CutSuffix(raw, []byte("\n"))
	if !lf || !bytes.Equal(body, l.indented) {
		return Persisted
	}
	return Recovered
}

func (l Layout) Compare(before, after []byte) Outcome {
	if l.compare(before) != Persisted {
		return Inconclusive
	}
	if bytes.Equal(before, after) {
		return Unchanged
	}
	return l.compare(after)
}
