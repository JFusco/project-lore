---
topics: [independent-checks, code-map]
plans: [2027-01-01-verify-a-supervised-desktop-learning-cycle-2b6db2b295.md]
issue: 'https://github.com/jfusco/project-lore/issues/162'
issues: ['https://github.com/jfusco/project-lore/issues/162']
---

# Distinguish Desktop repairs from CLI requests

A request naming Desktop passed the CLI exercise with matching IDs.
The [independent checks](../topics/independent-checks.md) now distinguish
clients and require a separate edit observation for each Desktop repair.
The offline exercise tests approval, refusal, replay and missing evidence.
A live Desktop run still requires an isolated launcher and an independent
observation of every action.

The [code map](../topics/code-map.md) missed both Desktop repair
reservations. It now includes the learning operator's calls to the
journal, with an independent comparison against the committed source.
