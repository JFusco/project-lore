# Sessions and Events

Run `lore ui --demo` for synthetic examples. In an approved checkout,
`lore ui` shows recent [Codex CLI receipts](codex-cli.md) and [Claude Code activity](tool-coverage.md). Open the
printed private link on the same machine. Stop the process with Ctrl+C.

Start in Sessions to find unresolved work. Select a session to follow
receipt order. Tool calls groups receipts under each original call. Events
combines recent sessions with newest receipts first. The optional
display text described in `docs/observations.md` can show the
request, reply and tool values when supplied. Inspect each value in a
separate modal. Text never supplies independent verification.
Open an event to distinguish its observed turn from the original call,
inspect related observations and compare exit and effect. A late failure
can coexist with a passed effect check. See [recovery](recovery.md).

The browser rechecks [checkout access](lifecycle.md) on each refresh.
Live rows use local aliases. Synthetic project names and Desktop examples
appear only in the demo.

[Change record](../journal/2026-12-27-sessions.md) · [Overview](overview.md)
