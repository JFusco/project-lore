# Observation v1

The [closed JSON Schema](../internal/event/v1.schema.json) is embedded in the executable. The [example stream](../cmd/lore/testdata/stop.events) is synthetic. The local replay command takes one flat JSON object per line, at most 1,024 bytes per record and 1,024 records per run. No raw client export is supported.

## Identity

The journal binds project, checkout, client and session at its API boundary. The CLI supplies one isolated fixture scope. Session identifiers and all aliases are positive integers assigned by trusted code. Future adapters must establish these bindings before import. A numeric ID proves no authority by itself.

Within a scope, seq is a contiguous normalized position from one, independent of native time. The store assigns receipt time in milliseconds. The last committed row is the resume cursor. Repeating a position with the same normalized fields has no effect. Different contents mark the original position disputed and fail the append. A missing position fails the append. Use a deliberate gap observation for known loss. The CLI rejects malformed records and emits no partial report.

## Relationships

| Record | Meaning |
|---|---|
| turn.started, turn.completed, turn.interrupted, turn.failed | A turn lifecycle. Open means the terminal status is unknown. |
| call.started | The pair of turn and call names a unique action. Target is an artifact alias. A wait links to a call on the same turn with wait_for. |
| call.returned | The tool response for owner and call, independently of any process it launched. |
| process.running, process.exited | Last observed process state for an original call. Only an explicit exit sets an exit code. |
| check.finished | A synthetic independent check observed on turn against owner and call. A mismatched target cannot pass. |
| hook.started, hook.returned, wrapper.returned | Context only. Never counted as underlying actions or used to infer success. |
| stream.lost, gap | Missing evidence. A disconnection contributes to the gap total and never implies cancellation. |

When a record arrives later, turn identifies the observation turn and owner names the originating turn. Neither a similar filename nor the closest timestamp establishes a join. Late evidence updates only its matching call. Multiple starts reusing an alias or contradictory terminal evidence require review. Results lacking a start remain gaps until a matching start appears.

## Interpreting replay

A known interrupted wait may coexist with a running process. Missing responses, disputed calls, processes last seen running and writes with unverified effects contribute to the unresolved count. A terminal result can settle an uncertainty without establishing success. A search exit of one can be an expected miss, and a successful read can inspect the wrong file. Only a check records the intended condition. A count of zero unresolved calls never grants permission to learn, retry or resume work.

The replay checker consumes synthetic verdicts. It does not independently inspect a real artifact or prove the identity of a checker. Real checks require project, revision and source bindings. The journal never executes input. The CLI exits zero for a valid report, two for bad arguments or rejected input and one for a local failure.
