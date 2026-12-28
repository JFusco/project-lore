---
status: "partial"
executed: true
evidence: ["internal/evidence/support_test.go and internal/cli/check_demo_test.go"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["independent-checks"]
digest: "7a71e7dd4708a18ab3d535c08bfb1c1ef59ee5987e1d967e37c6051bb45ef36c"
---

# Independent checks and draft eligibility

- First, compare exact artifact bytes in a synthetic example. Hold project, checkout, client, target, expected value and prerequisites fixed. Bind each observation to the correct side of a confirmed change. Never consume the client's own verdict as a check.
- Demonstrate persistent failure, unchanged retries, wrong-target success, denied and interrupted actions, missing artifacts, a replay and two independent recoveries. Show draft eligibility while keeping approval separate.
- Next, bind a trusted artifact reader to authorized immutable revisions. Keep evidence, explicit corrections and decisions in the authorized lifecycle, including deletion. Reconcile late and contradictory evidence before creating a single reviewable draft. No automatic approval.
