---
status: "implemented"
executed: true
evidence: ["internal/health/monitor_test.go and internal/cli/health.go"]
source_tool: "codex"
source: "README.md"
topics: ["tooling-health"]
digest: "f65228da8fbeee3235049a827d037f58edf04f44500eec846fafc39082b60990"
---

# Tooling health

- Read official public status summaries for the coding services exposed by OpenAI and Anthropic. Read xAI incident categories separately. Never claim model-specific availability.
- Check immediately and at one-minute intervals when requested. Report a time for each source. Keep the last successful report in process memory only.
- Bound time and input size. Reject redirects. Do not access project state or send session data.
- Verify independent refresh, stale and missing sources, provider recovery, active incident handling and shared polling without contacting live providers in tests.
