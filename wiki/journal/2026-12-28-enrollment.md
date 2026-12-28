---
topics: [lifecycle]
plans: [2026-12-28-checkout-enrollment-and-a-cross-client-rehearsal-f86dfd6817.md]
issue: 'https://github.com/jfusco/project-lore/issues/58'
issues: ['https://github.com/jfusco/project-lore/issues/58']
---

# Keep the worker outside the approval channel

A same-user shell could approve a fixture decision. The disposable sandbox
denied the same request while permitting a workspace write. The
[lifecycle](../topics/lifecycle.md) now binds permissions to a checkout and
generation. A separate transaction spends one verification before reading
the target. Interruption after that point leaves an inconclusive result.

The [rehearsal plan](../plans/2026-12-28-checkout-enrollment-and-a-cross-client-rehearsal-f86dfd6817.md)
used two synthetic Claude Code imports on distinct failing commits. Each
repair verified against `7.03`. After a human approved version 1 for this
fixture, the installed Codex CLI sent that version to a loopback provider
in the first request, before the first action.

| Fixture prompt | Retrieved | First request | Independent file check |
|---|---|---|---|
| Matching | Yes | Confirmed | Matched `9.05` |
| Advice withheld | No | Absent | Matched `9.05` |
| Unrelated | No | Absent | Unchanged |
| Acknowledgment dropped | Yes | Unknown | Matched `9.05` |

The scripted formatter succeeded even with advice withheld. This demonstrates
delivery only. The fixture contributes no live support or effectiveness
counts. See `docs/enrollment.md` for the disposable procedure.
