---
status: "implemented"
executed: true
evidence: ["AGENTS.md, internal/repocheck/architecture_test.go and scripts/verify"]
source_tool: "codex"
source: "standards.md"
topics: ["coding-standards"]
digest: "f5e98cf6bc0e8f4005d7be3205a0b2712573dcba4f17d2960b07dda4a05cc31c"
---

# Keep coding rules with their owners

Maintain one root package table and one shared set of coding rules. Keep the Claude import and link the lifecycle page to the authoritative table. Verify that package rows track Go packages, transports stay out of SQL and trace derivation stays independent. Include new web test files in routine verification. Use disposable source changes to check refusal cases.
