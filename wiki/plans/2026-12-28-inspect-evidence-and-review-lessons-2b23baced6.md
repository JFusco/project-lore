---
status: "implemented"
executed: true
evidence: ["internal/cli/ui_review_test.go and web/src/review/ReviewPage.tsx"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["independent-checks"]
digest: "2b23baced6b642e64bf8fc0287cbe3ad4a5d48c331897f84d3c6d65e225d2088"
---

# Inspect evidence and review lessons

1. Let an operator inspect tool responses, process exits and checked effects from their original call. Keep missing outcomes and interruptions visible.
2. Bind a file check to the precise session and write. Follow the check into a separate review queue with its supporting cases, overlapping evidence, objections and latest version.
3. Submit a human decision through the journal only after confirmation. Protect the launch grant, reject stale evidence and leave demo mode read-only.
4. Exercise the compiled app in disposable checkouts. Compare reads and decisions with the CLI. Test keyboard use, compact layouts, unavailable evidence, competing decisions and revocation.
