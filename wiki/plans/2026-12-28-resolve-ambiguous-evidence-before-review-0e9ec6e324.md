---
status: "implemented"
executed: true
evidence: ["internal/evidence/support_test.go and internal/cli/check_test.go"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["independent-checks"]
digest: "0e9ec6e324d360820b29455b0c0227dc5dbbf65855f512737b4815b001e77da6"
---

# Resolve ambiguous evidence before review

1. Reproduce the overlapping tasks that can hide larger sets of independent cases. Count a maximum set of distinct tasks and transitions in receipt order.
2. Recognize equivalent file names at import without changing the original observation or saving a raw path. Refuse ambiguous writes while retaining support for writes to separate files.
3. Check the upgrade from the prior binary with an isolated registry. Keep single-write support, withhold ambiguous legacy support, verify fresh evidence and forget the checkout.
4. Keep human decisions and recall for the next portion of 07. Approval stays disabled during these checks.
