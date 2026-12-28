---
topics: [independent-checks]
plans: [2026-12-28-read-eligible-lessons-through-a-local-mcp-process-e6e33cb880.md]
issue: 'https://github.com/jfusco/project-lore/issues/40'
issues: ['https://github.com/jfusco/project-lore/issues/40']
---

# Share eligible advice through stdio

A local client can ask Lore for reviewed lessons without taking ownership
of storage or review. The process keeps its original checkout grant and
uses the same search and direct read operations as the CLI. See
[Independent checks](../topics/independent-checks.md) for eligibility.

A synthetic two-client comparison returned identical ordered versions.
Pending decisions stayed hidden. A linked checkout could not use the
original version ID. After removal and fresh approval, both old connections
remained denied. No read issued a receipt.

The CLI regression in `internal/cli/mcp_test.go` keeps a connection
open across those transitions. Tests in `internal/mcp/server_test.go`
cover malformed messages, cancellation and backpressure. The guide
in `docs/mcp.md` describes the supported subset.
