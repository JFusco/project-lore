# Codex CLI receipts

Use the observation contract in `docs/observations.md` to interpret a
session. A command start can be visible long before a terminal event. A
wrapper return does not settle a command. A command response does not supply
an exit code. An exit does not verify the intended effect.

Use one fresh thread and one turn per input. Lore identifies redelivery by
the approved checkout, revision, source, thread and ordered projection.
Replay from the header after interruption. Preserve disconnect receipts
while matching the original command alias. Never re-run a command to fill
a gap. See [recovery](recovery.md) and [checkout scope](lifecycle.md).

The watch command reads only explicit standard input. It never launches
a client, tails a transcript or subscribes to another session. Qualification
uses synthetic input in `internal/cli/testdata/codex.events`.
See the [delivery journal](../journal/2026-12-27-codex-cli.md).
