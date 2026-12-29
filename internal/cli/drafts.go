package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/JFusco/project-lore/internal/journal"
)

func printCheck(w io.Writer, receipt journal.Receipt, machine bool) error {
	if machine {
		return json.NewEncoder(w).Encode(struct {
			Version int `json:"version"`
			journal.Receipt
		}{1, receipt})
	}
	_, err := fmt.Fprintf(w, "Case %d · %s\nGroup %d · %s · independent cases %d\n", receipt.Case, receipt.Outcome, receipt.Group, receipt.State, receipt.Independent)
	return err
}

func printDrafts(w io.Writer, drafts []journal.Draft, machine bool) error {
	if machine {
		return json.NewEncoder(w).Encode(struct {
			Version int             `json:"version"`
			Drafts  []journal.Draft `json:"drafts"`
		}{1, drafts})
	}
	var buf bytes.Buffer
	if len(drafts) == 0 {
		fmt.Fprintln(&buf, "No drafts to display.")
	}
	for _, d := range drafts {
		fmt.Fprintf(&buf, "Group %d · %s · %s · %s\n  %s\n", d.ID, d.Client, d.Kind, d.State, d.Summary)
		if d.Objection != "" {
			fmt.Fprintf(&buf, "  Disputed · %s\n", d.Objection)
		}
		if d.Cases == nil {
			continue
		}
		fmt.Fprintf(&buf, "  %s\n", d.Reason)
		if d.Suggestion != "" {
			fmt.Fprintf(&buf, "  Suggested advice · %s\n", d.Suggestion)
		}
		if d.Latest != nil {
			fmt.Fprintf(&buf, "  Latest · lesson %d · revision %d · %s\n", d.Latest.ID, d.Latest.Revision, d.Latest.State)
			if d.Latest.Advice != "" {
				fmt.Fprintf(&buf, "  %s\n", d.Latest.Advice)
			}
			if d.Latest.Reason != "" {
				fmt.Fprintf(&buf, "  Reason · %s\n", d.Latest.Reason)
			}
		}
		if d.Review != "" {
			fmt.Fprintf(&buf, "  Review · %s\n", d.Review)
		}
		if d.Kind == "recovery" {
			fmt.Fprintf(&buf, "  Independent cases %d\n", len(d.Support))
			if len(d.Failures) > 0 {
				fmt.Fprintf(&buf, "  Persistent failures on %d independent tasks\n", len(d.Failures))
			}
		}
		for _, item := range d.Cases {
			fmt.Fprintf(&buf, "  Case %d · session %d", item.ID, item.Session)
			if item.Check != "" {
				fmt.Fprintf(&buf, " · %s · %s · %s", item.Client, item.Check, item.Origin)
			}
			if item.Call > 0 {
				fmt.Fprintf(&buf, " · call %d", item.Call)
			}
			fmt.Fprintf(&buf, " · %s", item.Outcome)
			if slices.Contains(d.Failures, item.ID) {
				fmt.Fprint(&buf, " · independent failure")
			} else if slices.Contains(d.Support, item.ID) {
				fmt.Fprint(&buf, " · counted")
			} else if item.Outcome == "verified_recovery" {
				fmt.Fprint(&buf, " · no extra credit")
			}
			fmt.Fprintln(&buf)
		}
	}
	_, err := buf.WriteTo(w)
	return err
}
