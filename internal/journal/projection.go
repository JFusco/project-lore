package journal

import (
	"bytes"
	"context"
	"database/sql"
	"strconv"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/stream"
)

// Reference exists only while writing. Agent is the parent tool-use ID.
// Its local alias identifies a separate namespace, never an inferred call.
type Reference = stream.Reference

type streamKeys struct {
	call, agent, target, wait []byte
	writeTarget, foldedWrite  []byte
	writeHardlinked           bool
}

func (s Session) resolveKeys(ctx context.Context, tx *sql.Tx, e *event.Event, keys streamKeys, readOnly bool) error {
	for _, field := range []struct {
		key  []byte
		dest *int64
	}{
		{keys.call, &e.Call}, {keys.agent, &e.Agent}, {keys.target, &e.Target}, {keys.wait, &e.WaitFor},
	} {
		if field.key == nil {
			continue
		}
		id, err := s.streamAlias(ctx, tx, field.key, readOnly)
		if err != nil {
			return err
		}
		*field.dest = id
	}
	// Distinct unseen keys share the next alias in read-only lookups.
	// Only the call and its wait target must compare distinct in the schema.
	if readOnly && e.Call == e.WaitFor && keys.call != nil && keys.wait != nil && !bytes.Equal(keys.call, keys.wait) {
		e.WaitFor++
	}
	return nil
}

// RecordStream admits only observations the bound producer can report.
// A tool result can never supply a verified check or an independent exit.
func (s Session) RecordStream(ctx context.Context, e event.Event, ref Reference, cursor int64, value content.Value) (event.Entry, bool, error) {
	if s.parent.generation != 0 && (!s.parent.options.Capture || (!s.parent.options.Text && value != (content.Value{}))) {
		return event.Entry{}, false, ErrDenied
	}
	if !s.source.IsStream() || cursor < 0 || e.Turn != 1 || e.Call != 0 || e.Target != 0 || e.Agent != 0 {
		return event.Entry{}, false, ErrDenied
	}
	if !permitted(s.source, e, ref) {
		return event.Entry{}, false, event.ErrInvalid
	}
	var keys streamKeys
	if ref.Item != "" {
		name := ref.Item
		role := "command"
		if ref.Agent != "" {
			role = "child"
			name = strconv.Itoa(len(ref.Agent)) + ":" + ref.Agent + name
			if e.Kind == "call.started" {
				keys.agent = fingerprint(s.source, s.id, nil, "agent", ref.Agent)
			}
		}
		keys.call = fingerprint(s.source, s.id, nil, role, name)
	}
	if ref.Target != "" {
		role := "target"
		if e.Op == "write" {
			keys.writeTarget, keys.foldedWrite, keys.writeHardlinked = s.writeTarget(ref.Target)
		}
		if e.Op == "mcp" {
			role = "mcp"
		}
		keys.target = fingerprint(s.source, s.id, nil, role, ref.Target)
	}
	return s.record(ctx, e, keys, cursor, value)
}

func permitted(src event.Source, e event.Event, r Reference) bool {
	if len(r.Item) > 128 || len(r.Agent) > 128 || len(r.Target) > 4096 {
		return false
	}
	claude := src == event.ClaudeCode()
	if !claude && (r.Agent != "" || r.Target != "") {
		return false
	}
	switch e.Kind {
	case "turn.started", "turn.completed", "turn.failed", "gap", "stream.lost":
		return r == (Reference{})
	case "stream.error":
		return claude && r == (Reference{})
	case "wrapper.started", "wrapper.returned":
		return !claude && r == (Reference{})
	case "hook.started", "hook.returned":
		return claude && r == (Reference{})
	case "call.started":
		if r.Item == "" {
			return false
		}
		switch e.Op {
		case "shell":
			return r.Target == ""
		case "agent", "unsupported":
			return claude && r.Target == ""
		case "search", "read", "write", "mcp":
			return claude && r.Target != ""
		}
	case "call.returned":
		return r.Item != "" && r.Target == ""
	case "permission.denied":
		return claude && r.Item != "" && r.Target == ""
	case "process.exited":
		return !claude && r.Item != ""
	}
	return false
}
