---
status: "implemented"
executed: true
evidence: ["commit 6faab30"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["lifecycle"]
digest: "ccb5d36443da25bc31e4d3b3b4efd1b208fc4744bff96b5cc62802c3a84d3bc4"
---

# Project identity and lifecycle

1. Separate the executable, CLI, identity inspection and journal operations.
2. Approve only an exact Git checkout and revision. Deny copied worktrees,
   stale handles and unrecognized sources.
3. Retain whole sessions under the age and size limits. Remove dependent
   data when forgetting and reject deleted sessions from old recovery files.
4. Verify observable results with disposable checkouts and databases. Exercise
   Ctrl+C while the input writer stays open and check cleanup.
5. Keep capture and external integrations disabled. Document the local
   delivery rules and boundaries for later contributors.

[Lifecycle](../topics/lifecycle.md) · [Journal](../journal/2026-12-27.md) · [Index](../INDEX.md)
