package webui

import "github.com/JFusco/project-lore/internal/journal"

// These examples never acquire an approval token or open a registry.
func demoDrafts() []journal.ReviewDetail {
	return []journal.ReviewDetail{
		layoutExample(true), layoutExample(false),
		{Draft: journal.Draft{
			ID: 21, Client: "claude-code", Kind: "recovery", State: "pending",
			Summary: "Keep prices in cents until display",
			Reason:  "Rounding during conversion changed the total. Two independent changes restored the expected amount.",
			Support: []int64{41, 42}, Cases: []journal.Case{
				{ID: 41, Session: 103, Call: 3, Outcome: "verified_recovery"},
				{ID: 42, Session: 109, Call: 2, Outcome: "verified_recovery"},
			},
		}},
		{Draft: journal.Draft{
			ID: 22, Client: "codex-cli", Kind: "decision", State: "pending",
			Summary: "Validate the catalog schema before publishing",
			Reason:  "The catalog and storefront share generated types. Check both before publishing a schema change.",
			Cases:   []journal.Case{{ID: 43, Session: 117, Outcome: "submitted"}},
		}},
		{Draft: journal.Draft{
			ID: 23, Client: "claude-code", Kind: "recovery", State: "collecting",
			Summary: "Preserve empty search filters",
			Reason:  "Compare the saved search with the expected fields after a change.",
			Support: []int64{45}, Failures: []int64{44}, Cases: []journal.Case{
				{ID: 44, Session: 101, Call: 2, Outcome: "failure_persisted"},
				{ID: 45, Session: 108, Call: 1, Outcome: "verified_recovery"},
			},
		}},
		{Draft: journal.Draft{
			ID: 24, Client: "codex-cli", Kind: "correction", State: "blocked",
			Summary:   "Regenerate every package export",
			Reason:    "The previous release was missing an entry point.",
			Objection: "Generated exports would overwrite the hand-maintained Node entry.",
			Cases:     []journal.Case{{ID: 46, Session: 113, Outcome: "submitted"}},
		}},
	}
}

// These are different groups. The incomplete example cannot change the
// evidence behind the reviewed lesson. Neither repair summary claims a call.
func layoutExample(complete bool) journal.ReviewDetail {
	d := journal.ReviewDetail{Draft: journal.Draft{
		ID: 26, Client: "supervised", Kind: "recovery", State: "collecting",
		Producers: []string{"codex-cli", "claude-code"},
		Summary:   "JSON layout · Missing result",
		Reason:    "Only the first repair has a completed verification.",
		Cases: []journal.Case{
			{ID: 49, Session: 124, Client: "codex-cli", Check: journal.JSONLayout, Origin: "independent", Outcome: "verified_recovery"},
			{ID: 50, Session: 125, Client: "claude-code", Check: journal.JSONLayout, Origin: "independent", Outcome: "baseline_failed"},
		},
		Support: []int64{49},
	}, Reviewed: []int64{}}
	if complete {
		d.ID, d.State = 25, "approved"
		d.Summary = "JSON layout · Verified repairs"
		d.Reason = "Independent checks confirmed the layout changed and the JSON data stayed intact."
		d.Cases[0].ID, d.Cases[0].Session = 47, 122
		d.Cases[1].ID, d.Cases[1].Session, d.Cases[1].Outcome = 48, 123, "verified_recovery"
		d.Support, d.Reviewed = []int64{47, 48}, []int64{47, 48}
		d.Latest = &journal.Lesson{ID: 51, Revision: 1, State: "approved", Topic: "JSON layout",
			Advice: "Keep values and key order intact. Indent with two spaces, end with one newline and recheck the file."}
	}
	return d
}
