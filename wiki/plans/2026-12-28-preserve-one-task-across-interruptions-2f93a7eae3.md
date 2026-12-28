---
status: "implemented"
executed: true
evidence: ["internal/journal/task_test.go and internal/journal/exchange_test.go"]
source_tool: "codex"
source: "Milestone 15"
topics: ["recovery"]
digest: "2f93a7eae37a43d1a40a74adb4be1d849c48b7ede3fe8ab08f0e47732305df12"
---

# Preserve one task across interruptions

Extend the managed journal with versioned sources, durable attempts and
a contiguous receipt cursor. Reserve the receiver before its first event
and keep failure lineage across declines, retries and reversions. Isolate
filtered model exchanges under separate permission and show them locally
in Sessions. Exercise rollback, concurrent collectors, gaps, late exits,
retention and deletion in disposable projects. Keep all clients disconnected.
