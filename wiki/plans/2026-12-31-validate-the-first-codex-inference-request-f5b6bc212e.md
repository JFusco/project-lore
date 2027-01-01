---
status: "implemented"
executed: true
evidence: ["Issue #158, request checks in internal/connection/codex_request.go and Codex CLI process controls in internal/cli/testdata/codex-learning.cjs"]
source_tool: "codex"
source: "codex-request.md"
topics: ["independent-checks"]
digest: "f5b6bc212ef2d0b6377747c19058939dce0602b3afb1730cc6c6d8d9caed369f"
---

# Validate the first Codex inference request

Trace how an isolated Codex task separates injected context, the user request and a later tool result. Reproduce false credit for a non-generating request and for mismatched turn metadata. Validate the request before confirmation and bind the tool return to the same native identity. Exercise both success and refusal in the simulated client. Preserve human approval, one verification on a witnessed direct child and the two independent sources. Keep operator evidence and account access outside repository workflows.
