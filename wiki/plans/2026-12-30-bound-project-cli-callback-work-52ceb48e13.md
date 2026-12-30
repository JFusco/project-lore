---
status: "implemented"
executed: true
evidence: ["internal/journal/callback_ingress_test.go, internal/capture/hook_test.go"]
source_tool: "codex"
source: "JFusco/project-lore#102"
topics: ["tool-coverage"]
digest: "52ceb48e130458064fc3102cc16f1e04851f1076c200b9b7d34c8ba8342d32fa"
---

# Bound project CLI callback work

1. Measure startup, submission, tool start, tool return and Stop separately on disposable projects. Compare successful callback exits with reopened records.
2. Keep a two-second ceiling. Validate the current project before consuming input and again with each write. Combine session lookup and update. Allow a bounded wait for a racing startup without allocating from a later event or rerunning work.
3. Check separate clients, stale settings, interruption, late returns, redelivery, overlap and deletion. Compare fresh review workflow calls separately from client messages. Keep callers of unknown origin ineligible for unattended use.
