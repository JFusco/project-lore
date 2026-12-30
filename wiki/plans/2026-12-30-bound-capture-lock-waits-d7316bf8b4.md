---
status: "implemented"
executed: true
evidence: ["internal/journal/deadline_test.go"]
source_tool: "codex"
source: "JFusco/project-lore#134"
topics: ["recovery"]
digest: "d7316bf8b4f96b6061976ffb423119f26c845a8c3a8a191ff42be9972ac758fa"
---

# Bound capture lock waits

Reproduce deadline misses while a writer holds startup or a reader blocks commit. Use the original elapsed deadline and leave time to clean up. Preserve recoverable waits, ordinary writer policy and atomic registry and recovery changes. Check cancellation and late lock release after reopening. Never replay a callback or an uncertain write.
