package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/JFusco/project-lore/internal/trace"
)

type report struct {
	Version       int             `json:"version"`
	Mode          string          `json:"mode"`
	Go            string          `json:"go"`
	FTS5          bool            `json:"fts5"`
	Client        string          `json:"client,omitempty"`
	Source        string          `json:"source,omitempty"`
	Checkpoint    *trace.Snapshot `json:"before_restart,omitempty"`
	AfterContinue *trace.Snapshot `json:"after_continue,omitempty"`
	Snapshot      *trace.Snapshot `json:"snapshot,omitempty"`
}

func display(out io.Writer, r report, machine bool) error {
	if machine {
		return json.NewEncoder(out).Encode(r)
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "Lore  %s  ·  SQLite FTS5 ready  ·  live capture off\n", r.Go)
	if r.Checkpoint != nil {
		fmt.Fprintln(&b, "Codex Desktop · synthetic session")
		printTrace(&b, "Stop · before restart", r.Checkpoint)
	}
	if r.AfterContinue != nil {
		printTrace(&b, "Continue · before exit", r.AfterContinue)
	}
	if r.Snapshot != nil {
		label := "Synthetic replay"
		if r.Mode == "demo" {
			label = "Late exit"
		}
		printTrace(&b, label, r.Snapshot)
	}
	_, err := io.Copy(out, &b)
	return err
}

func printTrace(w io.Writer, label string, s *trace.Snapshot) {
	fmt.Fprintf(w, "\n%s  ·  %d events  ·  %d gaps (%d disconnects)  ·  %d conflicts  ·  unresolved calls %d\n", label, s.Cursor, s.Gaps, s.Disconnects, s.Conflicts, s.UnresolvedCalls)
	for _, t := range s.Turns {
		fmt.Fprintf(w, "T%d %s\n", t.ID, t.Status)
	}
	for _, c := range s.Coverage {
		if c.Calls == nil {
			fmt.Fprintf(w, "  %s coverage=%s\n", c.Operation, c.State)
		} else {
			fmt.Fprintf(w, "  %s calls=%d\n", c.Operation, *c.Calls)
		}
	}
	printReturnIssues(w, s)
	for _, c := range s.Calls {
		fmt.Fprintf(w, "  T%d/C%d  %s", c.Turn, c.ID, c.Operation)
		if c.Agent != 0 {
			fmt.Fprintf(w, "  subagent=%d", c.Agent)
		}
		if c.Target != 0 {
			fmt.Fprintf(w, "  target=%d", c.Target)
		}
		fmt.Fprintf(w, "  response=%s", c.Response)
		if c.WaitFor != 0 {
			fmt.Fprintf(w, "  waiting_for=C%d", c.WaitFor)
		}
		if c.Process != "unknown" || c.Operation == "write" || c.HasWait {
			fmt.Fprintf(w, "  process=%s", c.Process)
		}
		if c.Exit != nil {
			fmt.Fprintf(w, "  exit=%d", *c.Exit)
			if c.ExitedOn > c.Turn {
				fmt.Fprintf(w, " on T%d", c.ExitedOn)
			}
		} else if c.HasWait && c.Response != "denied" {
			fmt.Fprint(w, "  exit=unknown")
		}
		if c.CheckedOn != 0 {
			fmt.Fprintf(w, "  effect=%s on T%d", c.Check, c.CheckedOn)
		}
		if c.Check == "unknown" && c.Operation == "write" {
			fmt.Fprint(w, "  effect=unknown")
		}
		if c.Disputed {
			fmt.Fprint(w, "  DISPUTED")
		}
		fmt.Fprintln(w)
	}
}

func printReturnIssues(w io.Writer, s *trace.Snapshot) {
	for _, issue := range s.ReturnIssues {
		fmt.Fprintf(w, "  T%d/C%d  return #%d on T%d · %s\n",
			issue.Owner, issue.Call, issue.Seq, issue.Turn, strings.ReplaceAll(issue.Reason, "_", " "))
	}
}
