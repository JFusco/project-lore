---
status: "partial"
executed: true
evidence: ["internal/cli/handoff_test.go and internal/journal/handoff_test.go"]
source_tool: "codex"
source: "Milestones 19 and 20"
topics: ["handoff"]
digest: "dd2170805f97f69a617574a108e65c338483c9061d3dd66ac4c36ec729fb4626"
---

# Continue a selected task across clients

Store a short structured checkpoint and advance the current generation
in the existing transaction. Exercise concurrent writers, crash recovery,
revocation, expiry and deletion. Compare CLI and read-only stdio previews.

Offer the selected checkpoint to one controlled root on the opposite
CLI. Test open turns, failures, untrusted input, unrelated work and
late changes before accepting a decision. Recheck the local checkout
and require explicit Continue. Keep automatic general use and Desktop
disabled while root identity remains unproven.
