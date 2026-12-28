---
topics: [tool-coverage, sessions]
plans: [2026-12-28-claude-code-and-tool-coverage-1294d1c7c0.md]
issue: 'https://github.com/jfusco/project-lore/issues/16'
issues: ['https://github.com/jfusco/project-lore/issues/16']
---

# Distinguish client receipts and missing evidence

[Tool coverage](../topics/tool-coverage.md) gives [Sessions and Events](../topics/sessions.md)
a second explicit stdin source and per-session evidence states. A synthetic
six-call stream exercises out-of-order returns, a nested read, hook activity,
an MCP response and a denied write. Interrupting the input inside a result
and replaying the prefix preserves the disconnect without duplicating calls.
Wrong targets and conflicting evidence remain visible. No live client or
hook was enabled.
