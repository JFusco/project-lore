---
topics: [tool-coverage]
plans: [2026-12-28-first-request-transport-checks-692a7b33c4.md]
issue: 'https://github.com/jfusco/project-lore/issues/56'
issues: ['https://github.com/jfusco/project-lore/issues/56']
---

# Check context at the receiving request

The local experiment in `docs/transport.md` found that two CLI clients
could send prompt context before a delayed action. Returning the marker in
a tool result missed that first request. A rejected request could leave no
Stop callback. [Tool coverage](../topics/tool-coverage.md) keeps those
observations separate from proof of live delivery. Automatic routes remain off.
