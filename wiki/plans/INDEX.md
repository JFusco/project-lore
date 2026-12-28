# Plan ledger

Executed-plan bodies are archived beside this file. Every historical candidate remains represented here after audit, including candidates that were not implemented or were outside this repository.

| Date | Plan | Status | Evidence | Topics |
| --- | --- | --- | --- | --- |
| 2026-12-27 | [Foundation scope](./2026-12-27-foundation-scope-f86f0fc110.md) | implemented | commit 9487737 | recovery <!-- plan:f86f0fc1101de6bb197976114ddd25576af6cae769de947aed628c4ad1e59d44 --> |
| 2026-12-27 | [Project identity and lifecycle](./2026-12-27-project-identity-and-lifecycle-ccb5d36443.md) | implemented | commit 6faab30 | lifecycle <!-- plan:ccb5d36443da25bc31e4d3b3b4efd1b208fc4744bff96b5cc62802c3a84d3bc4 --> |
| 2026-12-27 | [03 Codex CLI capture](./2026-12-27-03-codex-cli-capture-7c0a00de52.md) | implemented | cmd/lore/watch_test.go and internal/cli/session_test.go | codex-cli <!-- plan:7c0a00de52d740474e335b1e956c1e9081745b309bf488d8019549e778012398 --> |
| 2026-12-27 | [04 Desktop Stop and recovery](./2026-12-27-04-desktop-stop-and-recovery-257db686a8.md) | partial | internal/cli/replay_test.go, internal/trace/trace.go and the disposable waiter interruption exercise | recovery <!-- plan:257db686a849c3c495d1785dbeb7a7ef93d1c47130cd53a9ee60f7841e61c0c8 --> |
| 2026-12-28 | [Tooling health](./2026-12-28-tooling-health-f65228da8f.md) | implemented | internal/health/monitor_test.go and internal/cli/health.go | tooling-health <!-- plan:f65228da8fbeee3235049a827d037f58edf04f44500eec846fafc39082b60990 --> |
| 2026-12-27 | [Sessions and Events](./2026-12-27-sessions-and-events-3bf2c22269.md) | implemented | internal/webui and internal/cli/ui_test.go | sessions <!-- plan:3bf2c222698509b32bf1e20a40d466a686b2c08d3d859ca29194f038a8f4f146 --> |
| 2026-12-28 | [Claude Code and tool coverage](./2026-12-28-claude-code-and-tool-coverage-1294d1c7c0.md) | implemented | internal/cli/claude_test.go, internal/cli/testdata/claude.events and web/src/session/ToolCoverage.tsx | tool-coverage <!-- plan:1294d1c7c071ef16d58643a6d3f19b4d95b4c00e70c71bfc2249e6276527b68c --> |
| 2026-12-28 | [Independent checks and draft eligibility](./2026-12-28-independent-checks-and-draft-eligibility-7a71e7dd47.md) | partial | internal/evidence/support_test.go and internal/cli/check_demo_test.go | independent-checks <!-- plan:7a71e7dd4708a18ab3d535c08bfb1c1ef59ee5987e1d967e37c6051bb45ef36c --> |
| 2026-12-28 | [Committed checks and local drafts](./2026-12-28-committed-checks-and-local-drafts-f78fe84911.md) | implemented | internal/cli/check_test.go, internal/cli/draft_test.go and internal/journal/proposal_test.go | independent-checks <!-- plan:f78fe84911889550a400fe384cb7c363b61e32565a7c64430d7bf7728eed989f --> |
| 2026-12-28 | [Resolve ambiguous evidence before review](./2026-12-28-resolve-ambiguous-evidence-before-review-0e9ec6e324.md) | implemented | internal/evidence/support_test.go and internal/cli/check_test.go | independent-checks <!-- plan:0e9ec6e324d360820b29455b0c0227dc5dbbf65855f512737b4815b001e77da6 --> |
| 2026-12-28 | [Review and recall local lesson versions](./2026-12-28-review-and-recall-local-lesson-versions-31a261d1d3.md) | implemented | internal/cli/review_test.go and internal/cli/lesson_receipts_test.go | independent-checks <!-- plan:31a261d1d343aebddf155dea6006dc6cbdc5cb1ded4c55238735cbbe3594e838 --> |
| 2026-12-28 | [Read eligible lessons through a local MCP process](./2026-12-28-read-eligible-lessons-through-a-local-mcp-process-e6e33cb880.md) | implemented | internal/cli/mcp_test.go and internal/mcp/server_test.go | independent-checks <!-- plan:e6e33cb880bf3c203be42b2e401e96ebc05d1597084fa8a86d9d5bc31596e279 --> |
| 2026-12-28 | [Inspect evidence and review lessons](./2026-12-28-inspect-evidence-and-review-lessons-2b23baced6.md) | implemented | internal/cli/ui_review_test.go and web/src/review/ReviewPage.tsx | independent-checks <!-- plan:2b23baced6b642e64bf8fc0287cbe3ad4a5d48c331897f84d3c6d65e225d2088 --> |
<!-- wiki-plan-rows -->
