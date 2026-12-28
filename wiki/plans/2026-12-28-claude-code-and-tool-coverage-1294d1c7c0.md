---
status: "implemented"
executed: true
evidence: ["internal/cli/claude_test.go, internal/cli/testdata/claude.events and web/src/session/ToolCoverage.tsx"]
source_tool: "codex"
source: "README.md"
topics: ["tool-coverage"]
digest: "1294d1c7c071ef16d58643a6d3f19b4d95b4c00e70c71bfc2249e6276527b68c"
---

# Claude Code and tool coverage

- Use an explicit Claude Code stdin source with the same checkout, revision, session, retention and deletion boundaries as Codex. Record bounded complete stream messages. Never install hooks or start a client.
- Pair parallel tool uses, including Read, by native ID through local aliases. Attribute nested activity separately, identify MCP and separate hook evidence without counting another call. Keep refusal, tool failure, transport failure and uncertain completion distinct.
- Expose the correct client and tool in session details, including partial evidence. Treat missing or unsupported observations differently from observed zero. Keep the optional display channel separate from outcomes.
- Use synthetic commands, deliberate out-of-order pairs, explicit denials, interrupted and replayed prefixes. Exercise the wrong-file, expected search miss and comparison controls. An observed tool result never proves that an independent check passed.

## Compatibility and boundaries

- Keep existing commands, the default producer and its stream fingerprints stable. Select the new producer explicitly. Match only the supported source version for each client when reading the combined local history.
- Keep the normalized record closed. Scope extensions to this producer and document their wire semantics. Reuse session keys and the existing deletion path. No backfill or table migration. Earlier builds cannot open this source. Forget a test checkout to remove both producers and their derived records.
- Cover the documented message shapes in the Claude Code programmatic interface <https://code.claude.com/docs/en/headless>, SDK message reference <https://platform.claude.com/docs/en/agent-sdk/typescript> and tool result contract <https://platform.claude.com/docs/en/agents-and-tools/tool-use/handle-tool-calls>. No inference of denial or transport failure from human-readable strings.
