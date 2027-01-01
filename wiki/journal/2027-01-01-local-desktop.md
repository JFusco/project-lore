---
topics: [independent-checks]
plans: [2027-01-01-local-desktop-exercise-a13edf707d.md]
issue: 'https://github.com/jfusco/project-lore/issues/166'
issues: ['https://github.com/jfusco/project-lore/issues/166']
---

# Keep the local Desktop exercise account-free

The Desktop exercise in `docs/first-prompt.md`
uses a distinct project display name. The local endpoints reject decorated
requests, including credentials added after an edit. The provider recognizes
Desktop lookup declarations but issues only the fixed patch. Its separate
[edit check](../topics/independent-checks.md) still requires the same
thread, turn, call, path and committed bytes. The repository ships no
launcher or permission to inspect other sessions.
