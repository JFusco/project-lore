---
topics: [tool-coverage]
plans: [2026-12-30-diagnose-first-request-evidence-across-clients-a4d82ec65a.md]
---
# Distinguish prompt evidence from a later answer

Issue 99 adds a shared
diagnostic in `scripts/transport/capabilities.cjs` for three clients.
A late label can produce the same answer as a prompt label. The
controls in `scripts/transport/desktop.test.cjs` keep both cases
unqualified and exercise tool denial, replay and delegation.
See [tool coverage](../topics/tool-coverage.md) for the evidence boundary.
