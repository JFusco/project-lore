package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/codex"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/trace"
)

type sessionOutput struct {
	Version  int             `json:"version"`
	Client   string          `json:"client"`
	Session  int64           `json:"session"`
	Entry    *event.Entry    `json:"entry,omitempty"`
	Snapshot *trace.Snapshot `json:"snapshot,omitempty"`
	Entries  []event.Entry   `json:"entries,omitempty"`
}

func sessionCommand(ctx context.Context, id int64, in io.Reader, out io.Writer, machine, details bool) (err error) {
	r, root, err := openRegistry(ctx, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	checkout, err := r.Resolve(ctx, root)
	if err != nil {
		return err
	}
	src := event.CodexCLI()
	watch := id == 0
	if watch {
		id, err = codex.Watch(ctx, checkout, in, details, func(session int64, row *event.Entry) error {
			if machine {
				return json.NewEncoder(out).Encode(sessionOutput{Version: 1, Client: src.Client, Session: session, Entry: row})
			}
			if row == nil {
				_, err := fmt.Fprintf(out, "Codex CLI · session %d\n", session)
				return err
			}
			return printReceipt(out, *row)
		})
		if err != nil {
			return err
		}
	}
	s, err := checkout.Resume(ctx, src, id)
	if err != nil {
		return err
	}
	rows, err := s.Read(ctx)
	if err != nil {
		return err
	}
	snapshot := trace.Build(rows)
	if machine {
		result := sessionOutput{Version: 1, Client: src.Client, Session: id, Snapshot: &snapshot}
		if !watch {
			result.Entries = rows
		}
		return json.NewEncoder(out).Encode(result)
	}
	var buf bytes.Buffer
	if !watch {
		for _, row := range rows {
			if err := printReceipt(&buf, row); err != nil {
				return err
			}
		}
	}
	printTrace(&buf, fmt.Sprintf("Codex CLI · session %d", id), &snapshot)
	_, err = io.Copy(out, &buf)
	return err
}

func printReceipt(out io.Writer, row event.Entry) error {
	e := row.Event
	detail := ""
	if e.Call != 0 {
		detail = fmt.Sprintf(" C%d", e.Call)
	}
	if e.Op != "" {
		detail += " " + e.Op
	}
	if e.Result != "" {
		detail += " " + e.Result
	}
	if e.Exit != nil {
		detail += fmt.Sprintf(" exit=%d", *e.Exit)
	}
	if row.Conflicted {
		detail += " DISPUTED"
	}
	_, err := fmt.Fprintf(out, "%d  #%d  T%d  %s%s\n", row.ReceivedMS, e.Seq, e.Turn, e.Kind, detail)
	return err
}
