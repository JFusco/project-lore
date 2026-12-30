# Claude Code and tool coverage

Use an approved disposable checkout and a synthetic Claude stream.
Choose `--client claude-code` on watch and session. [Sessions and Events](sessions.md)
combines authorized client histories within that checkout and revision.

Full-prefix replay preserves earlier loss receipts. Client-specific IDs
and parent-scoped tool aliases keep parallel and delegated calls separate.
A command, its process exit and the intended effect are distinct. Hook
notifications add context without inflating call totals.

Tool coverage counts only supported operations on complete evidence.
Pending, missing, unknown and unsupported all differ from zero.
An explicit denial may explain a generic error. A contrary success
remains disputed. No output grants permission to act or learn.

See [checkout access](lifecycle.md) and [recovery](recovery.md).

[Implementation record](../journal/2026-12-28-tool-coverage.md)

Transport qualification in `docs/transport.md` separates a prompt hook
from its first outgoing request. Correlate the tool call with its child RPC
and returned proof before claiming a pair. Installed CLI loopback results
leave Desktop and live exposure unknown. See the [experiment](../journal/2026-12-28-transport.md).

The [client diagnostic](../journal/2026-12-30-client-evidence.md) records
hook order and denial attempts. Verify the original input, precise outbound
context, tool execution and writer settlement independently. A caller-provided
turn identifier alone cannot establish a human start.

For [CLI capture](../journal/2026-12-30-cli-capture.md), compare startup,
submission, tool notifications and Stop with reopened journal positions.
Only a prompt may wait for a racing startup. No callback can substitute
for permission or authorize a repeated action.
