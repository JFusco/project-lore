# Recovery without repeating work

A user can interrupt a wait and still leave its process alive. Keep these questions separate.

1. Did a turn end, or did the observer lose contact?
2. Did the original tool return or just yield?
3. Is there an exit for the original process?
4. Was the intended effect verified against the right target?

A disconnect counts as a gap even if the turn start is missing. A check of a different target leaves the intended effect unverified.

A disputed `turn.started` cannot establish a turn. Unless an undisputed start exists, the trace omits that turn and counts otherwise undisputed records observed on it or results owned by it as gaps. Calls remain visible with unknown outcomes.

A disputed turn ending leaves the turn in conflict. A disputed call start blocks outcome attribution. A disputed response, process observation or check marks its call unresolved and supplies no outcome.

The next turn should inspect the existing effect before any retry decision. The recorder is passive. Hold uncertain evidence out of future recommendations.

If a wait identifies an original command but process samples are missing,
keep the exit unknown until it is observed directly. A later effect check
can pass while that command is still unresolved. See the
[Desktop recovery exercise](../journal/2026-12-27-desktop-recovery.md).

[Checkout lifecycle](lifecycle.md) · [Foundation journal](../journal/2026-12-27.md) · [Index](../INDEX.md)

## Multiple turns and model replies

The [task journal](../journal/2026-12-28-task-journal.md) keeps the original
failure across attempts. Read the contiguous history before deciding what
remains uncertain. An ended turn can leave an unresolved child, and a
review response cannot settle the underlying action.

[Scoped CLI exchanges](../journal/2026-12-28-cli-capture.md) preserve the
original turn when a tool responds late. A review attempt can inform human
inspection without counting as another repair.

[Manual Desktop checks](../journal/2026-12-28-desktop-qualification.md)
preserve one local task and one observed change across restarts. The
operator can report pressing Stop. Neither this report nor a directory
appearing proves native turn identity, authorship or process exit.

For a change of CLI, follow the [selected handoff](./handoff.md) rules before continuing.

[Imported history](seeding.md) can provide examples for inspection. It cannot settle a missing receipt or an uncertain effect.

## Supervised repair checks

The [repair controller](../journal/2026-12-29-supervised-repairs.md) requires an approved failing base, a native target match and the trusted writer's own commit. Spend the direct child check once. Keep persistent failures separate from recoveries. A fresh grant can show case summaries without reopening a previous session.

For the JSON layout rule, preserve all data tokens and the same prerequisite while allowing different targets across tasks. Assign repeated changes to their first occurrence before matching tasks to failing bases. Handed-off or advice-exposed attempts cannot supply independent support. Only a reviewed version can be recalled.

The [single-chat exercise](../journal/2026-12-30-desktop-callbacks.md)
can associate a callback with a local task without a pasted chat ID.
Keep a reported Stop, an interruption callback, a resume notification
and an observed directory separate. Even a matching late return cannot
settle the original writer. Never repeat the action to fill a gap.

[Tool receipt order](../journal/2026-12-30-tool-capture.md) can reveal
a missing start even when the counts agree. A delayed start can resolve
that gap only on the same owner and call. Receipt order alone cannot tell
when the process began.

[Capture lock waits](../journal/2026-12-30-capture-deadlines.md) share
the callback deadline. Short writes wait for readers before mutation.
After a lost response, check the stored observation before drawing any
conclusion about the write.
