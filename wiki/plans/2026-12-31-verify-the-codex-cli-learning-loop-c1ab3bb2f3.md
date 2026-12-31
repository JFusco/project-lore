---
status: "implemented"
executed: true
evidence: ["internal/connection/codex_patch.go", "internal/cli/learn_test.go"]
source_tool: "codex"
source: "JFusco/project-lore#154"
topics: ["independent-checks"]
digest: "c1ab3bb2f3dfe8be9b603c31f2f617ecfb566bc02c49696a107a81fcbc272fa1"
---

# Verify the Codex CLI learning loop

Extend the explicit local exercise to Codex CLI while retaining the existing Claude Code checks. Bind a single native file update to its provider request, permission and completed turn. Require two independent recoveries, human review of that exact version and one later task with one matching copy before the edit. Preserve the one-time direct-child check and verify support on a fresh base. Exercise refusals, wrong or repeated evidence and cleanup with disposable process tests.
