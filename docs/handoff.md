# Continue a selected task

Use only in an explicitly approved disposable CLI exercise with synthetic
inputs. The operator owns the checkout, settings, journal and decisions.
Run clients without tools or access to that authority. Keep ordinary,
delegated, automated, review and Desktop launches off. Hook fields alone
cannot identify human intent. A launcher that cannot isolate one fresh
root must omit these settings and use manual preview.

## Supervise one automatic checkpoint

In a trusted isolated CLI controller, bind the original enrolled callback
with [Session.StartHandoff](../internal/journal/sender.go) before work.
Supply a fixed goal, focus and existing failure count. For one planned
write, preselect an existing regular file, its original bytes and the
expected replacement. Lore predicts the complete workspace fingerprint
without editing the file. The plan stays in memory.

Record the ordered tool callbacks and pass the terminal callback once to
Sender.Finish. Capture commits first. A checkpoint failure never calls for
repeating work. Independently count the original observations, establish
that all writers have settled and sample the workspace. When an edit is
planned, identify the actual write item independently. Only one root write
and its matching successful response qualify. An interrupted turn first
produces recovery. After its late result, Sender.Reconcile can advance that
unused, unexpired checkpoint once with the independent evidence. A missing
result, wrong target, extra change or unknown writer leaves recovery in
place. The trace preserves the original interruption and the callback's
limits. Further transfers through that interrupted history remain blocked.

Use the [first prompt](first-prompt.md) to discover one eligible task.
Hold tools through independent first-request confirmation **and** the
operator decision. Automatic Continue now requires an exact confirmed
offer. The operator can decline an unconfirmed offer. A reference, hook
reply, prompt containing “Continue” or an answer cannot authorize work.
Use a fresh read to inspect the next step after explicit Continue.
These in-process controls do not enable ordinary hosts. No schema change
is required. Retire pending offers before rollback because earlier
binaries do not enforce the extra confirmation.

## Prepare a checkpoint

1. In the exact clean fixture root enable capture and handoff together
   with `lore enrollment enable --capture --handoff --confirm`. Use the
   [disposable capture profile](enrollment.md#disposable-cli-pilot) for
   the sender. Do not retain conversation text for this exercise.
2. Run `lore handoff list --json`. Each source gives a local task, session,
   client, generation and reconciliation flag. Stop requests reconciliation
   automatically. The operator selects a meaningful task. Ignore questions,
   unrelated work and any source without trusted ownership. Never pick
   the latest by default.
3. Check the work and any outstanding processes independently. For example,
   after confirming the sender has stopped and two validation checks failed,
   run the following with the actual displayed session and generation.

```sh
lore handoff save --session 123 --expected 0 --goal repair --focus validation --failures 2 --reconciled --confirm
lore handoff preview --task 456 --json
```

Confirmation approves the goal, area and optional failure count for that
task. The journal builds progress from recorded observations. Use
`lore handoff --help` for the fixed vocabulary. Omit `--reconciled` if a
writer may remain. Open or disputed work, interruptions, gaps, unsupported
inputs and missing tool outcomes require recovery. Stop and zero failures
cannot verify success. Read the same preview with the [stdio tool](mcp.md).
A stale writer must inspect the current generation before deciding again.

## Offer once

Use the selected task and generation, and the opposite client. For example,
after a Codex CLI turn, have the trusted operator capture the output of
`lore handoff prepare --client claude-code --task 456 --generation 1 --confirm`
directly into private, temporary hook settings for a fresh Claude Code root.
Use `codex-cli` for the reverse direction. Keep the binding out of prompts,
logs, project files and global settings. Preparation reserves an attempt
even if startup never arrives. Do not attach ordinary capture settings to
this recipient before consent. A trusted bridge must route each callback to
the operator, outside model control.

SessionStart can offer one short data summary without waiting for MCP.
Repeat starts, resume, compaction and UserPromptSubmit check the binding
and generation. On observed drift the bridge suppresses old progress and
can emit a recovery notice once. A changed generation requires a fresh
selection. An accepted receiver can still get one stale warning after its
original checkpoint expires if a newer authorized checkpoint is current.
That warning carries no checkpoint progress, and expiry ends the ability
to read or continue the original offer. If startup is missed, inspect the
CLI or MCP preview. Hook output alone cannot prove the client saw it.
Discard stale context and start fresh if the client cannot clear it.

After reviewing the offer in the receiver, explicitly choose
`lore handoff continue --client claude-code --task 456 --generation 1 --confirm`
or use `decline` with the same arguments. Only Continue can bind that
receiver's subsequent capture callbacks to the reserved attempt. The command
rechecks the checkpoint and records a decision. It executes no work.
Review actual state before any next action. Never repeat an uncertain write.
An unrelated task needs a separate launch without this binding.

## Bounds and rollback

A checkpoint expires after one hour or loses access earlier with its grant
or source. A local scan covers HEAD, branch or detached state, staged entries,
tracked deletions, working bytes, modes and nonignored untracked bytes.
Only digests survive. Limits are 1,024 entries, 16 MiB of contents, 1 MiB
per Git inventory and three seconds per double scan. The root hook's
two-second deadline also covers these checks. Each sample verifies
the physical checkout and revision first. It reads the branch, index,
staged changes, untracked files and ignored paths concurrently, then
checks the file contents. The second sample starts after the first ends.
A warning, overflow or output pipe that stays open past the cleanup
allowance invalidates the inventory. Ignored inputs, links, submodules,
conflicts or uncertain coverage prevent an offer. Two matching
samples cannot exclude a future write or a change reversed between scans.
Observed drift stays invalid until fresh reconciliation.

Remove private settings and stop the disposable clients. Pause or remove
the enrollment. Use `lore project forget --confirm` to erase the exercise
before reverting. Version 3 adds tables and invalidation triggers in the
main registry. Previous version 3 clients ignore the new commands and
continue to trigger invalidation. Use the current binary for expiry and
cleanup. No checkpoint enters the attached recovery ledger. Invalidations
never restore an older generation. Already delivered text cannot be recalled.
