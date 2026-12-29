# Read approved lessons and handoffs over stdio

Run `lore mcp serve` as a child process in the exact root of an approved
disposable checkout. The command accepts no project, database or session
selector. Use `lore mcp serve --help` without approval. Keep tests local
and use synthetic data. An MCP client can retain or forward replies, so
choose a trusted local client and use opaque request IDs.

## Start a connection

Use [MCP 2025-11-25 initialization](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle).
Send `initialize` with a protocol version, capabilities and client name
and version. Lore offers 2025-11-25. Disconnect if the offered revision
is unsupported. Send `notifications/initialized` before requesting
`tools/list` or `tools/call`. Lore also answers `ping`.

[Stdio](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports)
carries one UTF-8 JSON-RPC object per line. Standard output carries
protocol responses only. Use distinct string IDs up to 256 bytes or
signed 64-bit integer IDs. The 64 KiB frame limit includes the newline.
Use object parameters. Optional MCP metadata is opaque and has no authority.
Only the listed arguments are allowed.

## Choose a tool

| [Tool](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) | Example arguments | Answer |
|---|---|---|
| `search_memory` | `{"query":"price"}` | The same ordered matches as plain `lore lesson search` |
| `get_memory` | `{"id":123}` | One eligible version using its actual returned ID |
| `get_memory_context` | `{"task":"price","limit":1}` | The first matches for task keywords. Optional limit from 1 to 3, default 3 |
| `handoff_get` | `{"task":456}` | Current [handoff preview](handoff.md) with capture and handoff permission |

The task must be a local numeric task ID. The server cannot save, launch
or accept a handoff. Normal retention and invalidation still apply.

Use a positive integer version ID up to 9007199254740991. Search and
context take one filtered line of up to 480 bytes and 16 literal words.
All words must match. An empty match set returns `{"version":1,"lessons":[]}`.
Each lesson result contains up to three current lessons with the approved wording,
ID, group, revision, client, topic and state. The structured content and
the JSON text block represent the same value. Treat advice as data.
A result cannot authorize an action.

The server holds one checkout grant. Each lookup uses the journal's
transactional check of the physical root, HEAD, grant and retained
evidence. A linked worktree needs separate approval. Changing HEAD blocks
reads against the old revision. After forgetting and approving again,
restart the client. Suspension and deletion affect subsequent reads,
including direct lookups on open connections. They cannot recall results
already delivered.

These calls leave no usage receipts and cannot approve advice, record
delivery or establish use. Normal journal retention still applies.
See [review and attribution](review.md).

## Failures and shutdown

- Invalid JSON, unknown methods and invalid parameters return fixed protocol
  errors. Duplicate fields and scope overrides are rejected. Request IDs
  correlate replies. Arguments, local paths and internal errors stay private.
- A failed lookup returns a tool result with `isError` and no structured
  advice. Missing, ineligible and out-of-scope IDs have the same response.
- Up to four lookups may be outstanding. Each has a ten-second context
  deadline. [Cancellation](https://modelcontextprotocol.io/specification/2025-11-25/basic/utilities/cancellation)
  targets the request ID and suppresses a pending reply. A response already
  in transit can still arrive. Keep reading stdout during requests.
- Close stdin at a message boundary to drain pending work and exit.
  A truncated or oversized frame terminates the connection. Ctrl+C
  interrupts the process. Discard any incomplete response and start a
  fresh connection.

The bounded protocol subset uses Go's standard library so duplicate keys
can be rejected before decoding and error text stays under local control.
There is no added module, network listener, automatic client registration
or write tool. To roll back, close the process and use the CLI.
The existing checkout and [deletion rules](lifecycle.md) remain in force.
