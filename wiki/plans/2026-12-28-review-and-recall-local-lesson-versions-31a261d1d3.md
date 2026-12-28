---
status: "implemented"
executed: true
evidence: ["internal/cli/review_test.go and internal/cli/lesson_receipts_test.go"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["independent-checks"]
digest: "31a261d1d343aebddf155dea6006dc6cbdc5cb1ded4c55238735cbbe3594e838"
---

# Review and recall local lesson versions

1. Inspect complete, scoped evidence and bind each explicit approval,
   rejection or replacement to that inspection.
2. Return up to three eligible results from an in-memory FTS5 index.
   Check direct IDs against the same grant and eligibility.
3. Keep retrieval, exposure, later action and independent verification
   distinct. Withdraw advice on contradiction or loss of support.
4. Exercise stale and competing reviews, replay, expiration, deletion
   and isolation using temporary Git checkouts and local SQLite stores.
