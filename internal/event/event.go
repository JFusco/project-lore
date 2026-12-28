// Package event defines the only record shape accepted by the local journal.
package event

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const MaxBytes = 1024

var ErrInvalid = errors.New("invalid observation")

// Scope comes from the trusted caller. It cannot be overridden by a record.
type Scope struct {
	Project, Checkout, Session int64
	Client                     string
}

func (s Scope) Valid() bool {
	if s.Project <= 0 || s.Checkout <= 0 || s.Session <= 0 {
		return false
	}
	switch s.Client {
	case "fixture", "codex-cli", "codex-desktop", "claude-code":
		return true
	}
	return false
}

// Owner names the original turn, even if a result is observed on a later turn.
type Event struct {
	Version int64  `json:"v"`
	Seq     int64  `json:"seq"`
	Turn    int64  `json:"turn"`
	Kind    string `json:"kind"`
	Owner   int64  `json:"owner,omitempty"`
	Call    int64  `json:"call,omitempty"`
	WaitFor int64  `json:"wait_for,omitempty"`
	Op      string `json:"op,omitempty"`
	Agent   int64  `json:"agent,omitempty"`
	Target  int64  `json:"target,omitempty"`
	Result  string `json:"result,omitempty"`
	Exit    *int   `json:"exit,omitempty"`
}

//go:embed v1.schema.json
var contract []byte

var validator = sync.OnceValue(func() *jsonschema.Schema {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract))
	if err != nil {
		panic("invalid embedded schema")
	}
	c := jsonschema.NewCompiler()
	const url = "https://lore.invalid/observation/v1"
	if err = c.AddResource(url, doc); err != nil {
		panic("invalid schema resource")
	}
	s, err := c.Compile(url)
	if err != nil {
		panic("cannot compile observation contract")
	}
	return s
})

// Decode rejects duplicate keys before decoding into a struct. Validation
// diagnostics can contain raw values and must never escape this boundary.
func Decode(line []byte) (Event, error) {
	if len(line) > MaxBytes {
		return Event{}, ErrInvalid
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return Event{}, ErrInvalid
	}
	obj := make(map[string]any)
	for dec.More() {
		key, err := dec.Token()
		name, ok := key.(string)
		if err != nil || !ok {
			return Event{}, ErrInvalid
		}
		if _, present := obj[name]; present {
			return Event{}, ErrInvalid
		}
		v, err := dec.Token()
		if err != nil {
			return Event{}, ErrInvalid
		}
		switch v.(type) {
		case string, json.Number:
		default:
			return Event{}, ErrInvalid
		}
		obj[name] = v
	}
	if end, err := dec.Token(); err != nil || end != json.Delim('}') {
		return Event{}, ErrInvalid
	}
	if _, err := dec.Token(); err != io.EOF {
		return Event{}, ErrInvalid
	}
	var e Event
	// Reject overflows and exponents before schema number evaluation.
	if json.Unmarshal(line, &e) != nil || validator().Validate(obj) != nil {
		return Event{}, ErrInvalid
	}
	if e.Owner > e.Turn || (e.WaitFor != 0 && e.Call == e.WaitFor) {
		return Event{}, ErrInvalid
	}
	return e, nil
}

// Entry is a validated observation with the local receipt and dispute state.
type Entry struct {
	Event      Event `json:"event"`
	ReceivedMS int64 `json:"received_ms"`
	Conflicted bool  `json:"conflicted"`
}
