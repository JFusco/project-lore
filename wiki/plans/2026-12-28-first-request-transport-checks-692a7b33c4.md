---
status: "implemented"
executed: true
evidence: ["scripts/transport/evidence.test.cjs and docs/transport.md"]
source_tool: "codex"
source: "Milestone 11"
topics: ["tool-coverage"]
digest: "692a7b33c4bc9ac49ce781fbb28a851763211e13193e8ff83b4d4f4e5bf99913"
---

# First-request transport checks

Use independent disposable profiles for a local receiver and two synthetic
delayed tool calls. Compare hook, request and child evidence. Test a late
marker, timeout, provider failure, resume, compaction and unavailable MCP.
Record capability limits per client and keep unqualified routes disabled.
Check the evidence classifier with offline regressions. No runtime integration.
