---
status: "implemented"
executed: true
evidence: ["internal/cli/mcp_test.go and internal/mcp/server_test.go"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["independent-checks"]
digest: "e6e33cb880bf3c203be42b2e401e96ebc05d1597084fa8a86d9d5bc31596e279"
---

# Read eligible lessons through a local MCP process

1. Bind a stdio connection to the approved launching checkout.
2. Serve search, direct lookup and bounded task context through the
   existing journal reads. Keep the protocol separate from authorization.
3. Compare replies with the CLI in disposable checkouts. Exercise stale
   grants, sibling IDs, invalid messages, cancellation and closed pipes.
4. Document the negotiated version, privacy limits and shutdown behavior.
   Leave client registration, external delivery and mutation disabled.
