package webui

import "github.com/JFusco/project-lore/internal/journal"

// These examples never acquire an approval token or open a registry.
func demoDrafts() []journal.ReviewDetail {
	return []journal.ReviewDetail{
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
