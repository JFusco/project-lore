---
topics: [handoff]
plans: [2026-12-29-deliver-approved-context-before-the-first-action-f93ed11ad7.md]
issue: 'https://github.com/jfusco/project-lore/issues/91'
issues: ['https://github.com/jfusco/project-lore/issues/91']
---

# Check the first request before counting exposure

A hook can finish even when a client has already begun work. Reserve one
receiver at startup, check its original intent at submit and expire the
window at the first action. Preserve warnings and require a separate
operator decision for a [handoff](../topics/handoff.md).

The launcher and journal tests exercise origin, duplicate attempts,
revocation and retention. Both disposable CLI transports carried synthetic
context before a local tool call. An independent request observer can
confirm a receipt. A signed-in answer alone leaves exposure unknown.
Ordinary delivery and Desktop remain disabled.
