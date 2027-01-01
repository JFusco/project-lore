# Observation v1

The [closed JSON Schema](../internal/event/v1.schema.json) is embedded in the executable. The [example stream](../internal/cli/testdata/stop.events) is synthetic. The local replay command takes one flat JSON object per line, at most 1,024 bytes per record and 1,024 records per run. Use watch for the separate Codex input format.

## Identity

The journal binds project, checkout, client and session at its API boundary. Replay supplies one isolated fixture scope. Session identifiers and all aliases are positive integers assigned by trusted code. Adapters must establish these bindings before import. A numeric ID proves no authority by itself.

Within a scope, seq is a contiguous normalized position from one, independent of native time. The store assigns receipt time in milliseconds. Recovery resumes at the next position after the last committed row. Repeating an undisputed position with the same normalized fields has no effect. Different contents mark the original position disputed and fail the append. A disputed position rejects every redelivery, including identical original contents. A missing position fails the append. Use a deliberate gap observation for known loss. The CLI rejects malformed records and emits no partial report.

## Relationships

| Record | Meaning |
|---|---|
| turn.started, turn.completed, turn.interrupted, turn.failed | A turn lifecycle. Open means the terminal status is unknown. |
| call.started | The pair of turn and call names a unique action. Target is an artifact alias. Shell, agent and unsupported tool starts omit it. A nested call can carry an agent alias. A wait links to a call on the same turn with `wait_for`, which must differ from its own `call` ID. |
| permission.denied | An explicit client refusal linked to one call. A generic error may accompany a refusal. A reported success contradicts it. |
| call.returned | The tool response for owner and call, independently of any process it launched. |
| process.running, process.exited | Last observed process state for an original call. Only an explicit exit sets an exit code. |
| check.finished | A synthetic independent check observed on turn against owner and call. A mismatched target leaves the intended effect unverified. |
| hook.started, hook.returned, wrapper.started, wrapper.returned | Context only. Never counted as underlying actions or used to infer success. |
| stream.lost, stream.error, gap | Missing evidence. A disconnection counts once as a gap even if the turn start is missing and never implies cancellation. |

When a record arrives later, `turn` identifies the observation turn and `owner` names the originating turn. When present, `owner` must be less than or equal to `turn`. Neither a similar filename nor the closest timestamp establishes a join. Late evidence updates only its matching call. Multiple starts reusing an alias or contradictory terminal evidence require review. Results lacking a start remain gaps until a matching start appears.

A disputed `turn.started` cannot establish a turn. Unless an undisputed start exists, the trace omits that turn and counts otherwise undisputed records observed on it or results owned by it as gaps. Calls remain visible with unknown outcomes.

A journal dispute on a call start retains the call as disputed and prevents outcomes from being linked to it. A disputed response, process observation or check marks the matching call disputed and its value is ignored. A disputed terminal observation keeps a known turn in conflict even if another terminal observation is undisputed.

## Interpreting replay

A known interrupted wait may coexist with a running process. Missing responses, disputed calls, processes last seen running and writes with unverified effects contribute to the unresolved count. A terminal result can settle an uncertainty without establishing success. A search exit of one can be an expected miss, and a successful read can inspect the wrong file. Only a check records the intended condition. A count of zero unresolved calls never grants permission to learn, retry or resume work.

The replay checker consumes synthetic verdicts. It does not independently inspect a real artifact or prove the identity of a checker. Real checks require project, revision and source bindings. The journal never executes input. The CLI exits zero for a valid report, two for bad arguments or rejected input and one for a local failure.

## Desktop recovery example

Only the embedded `lore demo` fixture identifies its modeled client as
`codex-desktop` with source `synthetic`. It does not read Desktop sessions.
The `before_restart`, `after_continue` and final `snapshot` views show
what the journal could establish at each step. A replay supplied on stdin
has no trusted client identity.

A valid wait link marks its original call with `has_wait`. Apart from a
denied operation, a linked call stays unresolved without an explicit exit,
even if all process samples went missing and a later check passed. The
wait itself may already have returned. `exited_on_turn` identifies when
the exit was first observed. Disagreeing exits remove the exit and its
observation turn. The original turn stays interrupted.

These additive report fields require no storage migration. Older readers
omit the middle view and may undercount unresolved calls. Demo data is
temporary. Reopening the journal does not prove unattended reconnection.

## Codex CLI input

`lore watch --stdin [--json]` accepts a single fresh, one-turn stream in the
[Codex exec JSON format](https://github.com/openai/codex/blob/rust-v0.180.0/codex-rs/exec/src/exec_events.rs).
Use synthetic input in an approved disposable checkout. Stdin is supplied
by the operator. Lore cannot attest which process produced it or verify its
working directory. No observation authorizes an action or earns credit.

- Start with a newline-terminated `thread.started` header. The current
  checkout must be approved before reading. A second thread or turn start
  ends the import. A new client invocation resuming the same native thread
  is unsupported. Turn 1 is a local ordinal.
- Limit input to 4,096 lines and 16 MiB, including the header. A record fits
  in 64 KiB including the newline. Decode at most 64 top-level fields per
  envelope or item and 128 bytes per identifier. Invalid complete records,
  oversized lines, duplicate envelope or item keys and unsupported event
  kinds become gaps. Ignore reasoning, unrelated fields and nonterminal
  progress updates. The default reader also skips all display text.
- Each shell start names a call. Command completion supplies a response.
  Only an explicit integer from 0 through 255 supplies an exit. A declined
  command needs no exit. A wrapper start or return is context only. A
  successful turn does not settle an unresolved command or verify an effect.
- In JSON mode watch emits a versioned session header, one entry per newly
  committed receipt and a final snapshot on normal return. Receipt times
  come from the journal clock. They include processing delays. They do not
  measure native execution time. `lore session ID [--json]` rereads the
  authorized session, including its receipt history and current snapshot.
- EOF before a terminal turn, a partial final line or an input read error
  leaves the committed prefix and records `stream.lost`. Ctrl+C stops just
  the reader with exit 1 and attempts a bounded disconnect write. A hard
  kill may leave only the prefix. Invalid framing or total limits yield
  exit 2. Streaming output and prior commits can survive either error.
- Refeed the same stream from its header, including the complete final
  line. Old disconnects stay visible but consume no input position.
  Identical projections retain their original receipts. A different
  projection at a committed position disputes it and stops the import.
  A competing writer that advanced the cursor forces a fresh read.
  Never supply only a tail or rerun an uncertain action to obtain a result.

## Claude Code input

Use `watch --stdin --client claude-code` on a single synthetic invocation.
Select the same client with `session ID --client claude-code`. The default
remains Codex CLI. These inputs are operator supplied. Neither source
attests the upstream process, authenticates the agent or proves an effect.

The adapter accepts a subset of [stream-json](https://code.claude.com/docs/en/headless)
and [SDK messages](https://platform.claude.com/docs/en/agent-sdk/typescript).
Begin with a system init record. Its session ID must match subsequent
envelopes. This defines one local turn through the result message. A
second init, foreign session or further envelope after a result stops
the reader. The shared line and byte limits above apply. Each message
has at most 128 content blocks or denials. At most 8,192 projected
observations follow the header per import. An actual input read failure
records `stream.error`. Loss or truncation alone records `stream.lost`.
A read error at the same boundary can follow a recorded truncation.
Replay the complete prefix from init, never just a tail. A result with
subtype `success` and `is_error: false` completes the turn. Other results
with a nonempty subtype and a boolean `is_error` mark the turn failed.

- Match complete assistant tool uses to user tool results by native ID
  within their parent namespace. A null parent means the main session.
  IDs become local aliases. File or directory targets use the reported
  string up to 4,096 bytes. Omitted search paths mean the current directory.
  MCP targets identify the reported tool, independent of file aliases.
  A target does not establish which artifact was actually checked.
- Recognize Read, Write, Edit, MultiEdit, Grep, Glob, Bash, Agent, Task,
  Skill and qualified MCP names. Other well-formed uses stay paired under
  an unsupported operation. Ignore partial deltas, progress, replay
  messages, reasoning and conversational text. A `system` message with
  subtype `status` and a `status` of `compacting` or JSON `null` describes
  the session. So does a `rate_limit_event` with `rate_limit_info.status`
  of `allowed`, `allowed_warning` or `rejected`. Ignore a `system` notice
  of subtype `thinking_tokens` only with the same session ID, a nonempty
  `uuid`, unsigned 32-bit `estimated_tokens` and `estimated_tokens_delta`
  counts and no additional fields. These notices add no
  calls, denials or gaps. Other compaction or rate limit notices and
  unrecognized message kinds still add a gap. Hook starts and responses are
  separate receipts and never supply a second call or a verified effect.
- A [tool result](https://platform.claude.com/docs/en/agents-and-tools/tool-use/handle-tool-calls)
  with `is_error: true` reports an error. False or absent means returned.
  Only explicit result-message permission denials with an unambiguous
  tool ID and matching name establish refusal. A tool error cannot tell us
  whether a downstream MCP transport failed. Reader failure is separate.
  Never infer an exit, check or cancellation from the result text.
- `--details` can retain the init model, Bash command, plain string
  tool output, final result text and reported input and output token
  counts. The same filtering and budgets apply as for Codex. Skip
  arbitrary arguments, hook bodies and structured results. No original
  request is reconstructed from replay messages.

### Tool coverage

Each imported session has coverage by operation within its authorized
checkout and client. Only a complete turn without gaps, unresolved
identity or unsupported uses can show measured call counts, including
zero. An open stream with clean evidence is pending. An unknown response
becomes missing when the turn ends or an undisputed disconnect follows the
call start. Incomplete or disputed evidence is otherwise unknown.
Operations outside the producer’s scope are unsupported. The
list of observed calls remains available even when totals are unknown.
This is a report on the supplied stream, never a claim of complete
client history or learning eligibility.

## Optional details

`watch --stdin --details` opts a single import into filtered local display
values. The event schema and replay cursor stay unchanged. Only a newly
inserted observation can carry a value. Replays cannot add or replace text.
Treat text as untrusted context. It cannot verify an action, supply commands
to an agent or approve advice.

| Codex receipt | Display data when supplied |
|---|---|
| Turn start | Explicit `prompt` and `model` on `turn.started`. The normal exec stream often omits both. Never reconstruct a missing request. |
| Command start | The command field of a validated command execution. |
| Tool return | The command's aggregated output. A zero exit remains separate from a checked effect. |
| Turn end | The last completed agent message in this turn and reported input, cached input and output token counts. Missing counts remain unknown. A failed turn still shows failure. No reply is inferred on reader loss. |

Only the listed fields enter local storage. Skip private reasoning, native
identifiers and raw envelopes. A credential marker, private key indicator,
known home path or unsafe control character suppresses the entire affected
value before UTF-8 truncation at 4,096 bytes. Pattern matching cannot
recognize every secret. Never supply sensitive input. Omit additional values
once the 64 KiB per-session display budget would be exceeded. Display text
is outside the evidence and recovery contracts.

## Independent checks and drafts

For qualified client edits use [supervised repair checks](repairs.md). The operator integration checks the failed base before dispatch. The following manual import workflow remains separate.

Use `lore demo --checks` for a self-contained example. For a durable
check use an explicitly imported synthetic Claude Code stream containing
one successful file write to the target in a completed turn. The denied
write in the coverage example does not qualify. Supply the local session
and call numbers from the import. Start at the approved **base commit**,
before committing the edit. The file must already exist and fail the
expected condition.

```sh
check_input() {
  printf '%s\n' '{"v":1,"path":"state.txt","expected":"ready","goal":"Verify the release marker.","prerequisite":"profile.txt"}'
}
check_input | lore check start --session "$SESSION" --call "$CALL" --stdin
# Save the returned case number as CASE. Commit the edit separately.
lore project approve
check_input | lore check finish --id "$CASE" --stdin
lore draft list --all
lore draft show --id "$GROUP"
```

Use the returned group number for `GROUP`. If a response is lost, list
with `--all` and inspect the group to recover the case number. The same
request can be retried on the same revision. Exact UTF-8 bytes matter,
including trailing newlines. The optional prerequisite must exist and
retain the same bytes. Only regular committed files up to 1 MiB qualify.
Dirty working files, symlinks, merges and skipped revisions cannot pass.
The check verifies an observed change in committed content. It cannot
prove who caused that change or whether the rest of a task succeeded.

Each input is one JSON object up to 64 KiB. Supply only safe synthetic
text. A goal, summary, reason or objection is a single line up to 480
bytes. Lore rejects recognized sensitive values, but the filter cannot
recognize every secret. The registry retains these statements and scoped
digests for comparison. It does not save the target path, expected text
or Git blob as part of a check. Keep those details out of free text.

Two independent recoveries for the same checkout, client, target, goal,
condition and prerequisites yield one pending draft. Each needs a
different native task and a different base-to-child revision pair.
When tasks and changes overlap, Lore counts the largest set of independent
cases. Each task and revision pair can appear at most once. Equivalent
relative and absolute spellings of a write target, including a leading
`./`, cannot establish separate writes to different files. An older
multi-write case without enough target evidence becomes inconclusive.
A recovered full-prefix replay can close a transport gap. An incomplete
turn, conflicting result or ambiguous write cannot earn credit. A later
conflict blocks the group. The first recorded objection also blocks it.
`draft list` shows pending and blocked groups. `--all` includes groups
still collecting evidence and past decisions. In `draft show --json`, `support` identifies
the cases that count. `persistent_failures` separately lists independent
tasks by case where a changed file still failed the same check.

Both Codex CLI and Claude Code imports accept explicit operator
statements. Each starts pending with session provenance and no inferred
support. Use `decision` or `correction` as appropriate.

```sh
printf '%s\n' '{"v":1,"summary":"Store prices in cents.","reason":"Avoid rounding."}' |
  lore draft correction --session "$SESSION" --stdin
printf '%s\n' '{"v":1,"reason":"The currency has a different minor unit."}' |
  lore draft dispute --id "$GROUP" --stdin
```

All check and draft commands accept `--json`. Version 1 supports up to
256 groups per checkout and 256 cases per group. Each case follows the
[source session lifecycle](lifecycle.md#independent-checks-and-local-proposals).
Only [explicit review](review.md) can authorize advice. No agent is started.

## Task journal

The internal live v1 contract distinguishes Codex CLI, Claude Code and
Codex Desktop from imports and fixtures. Desktop has a separate disposable callback exercise.
All examples and tests use disposable data. The [enrollment](enrollment.md)
must authorize capture at the current checkout, revision and generation.

1. Stage a stable dispatch key before the first action. A task can own
   multiple attempts. Each attempt gets a client session. A handoff needs
   permission and reserves a pending receiver under the same task even if
   the receiver never starts. Decline is durable. A replay returns the
   existing attempt. A contradictory parent disputes the allocation.
   Allocation never grants permission to run or repeat an action.
2. Record the turn start and a contiguous sequence of observation v1
   records. Resume the same session and original sequence numbers after
   restart. An out-of-order receipt leaves a gap until the missing prefix
   and that receipt arrive. Conflicting positions stay disputed. Resolve
   late exits by owner turn, parent agent and original item. A turn ending
   cannot resolve a surviving child. Read existing effects independently.
3. When staging a failure, bind the original commit and digests for the
   target, failing bytes, exact expectation and optional prerequisite.
   A newly approved direct child with a changed target and unchanged
   prerequisite can record one observed transition. Changing a goal,
   declining, reverting or redoing cannot multiply that evidence. This
   records neither attribution nor success and spends no verification grant.

### Local model exchanges

A trusted producer assigns a stable invocation key within the attempt and
turn. Repeat the same key and context for both sides, even out of order.
Use distinct keys for parallel calls and retries. Sessions shows the client,
workflow, role, stage and input origin. It distinguishes a prompt from
the actual dispatched instructions, and a requested model from one
observed in the reply. The journal retains only explicitly recognized model
names. Other nonempty names become `unknown`, so differences solely between
unrecognized names cannot establish a conflict. The journal has no reader
for referenced packets or earlier conversations.

Supply only selected display text from the actual request, user-visible
reply, refusal or structured result. Tool input origins carry no raw tool
output. Never supply reasoning, code, provider IDs, packets, credentials
or logs. The producer must exclude those fields before calling the API.
Filtering can miss sensitive prose. Conversation text defaults off and
requires its own opt-in. The journal checks the whole selected value before
shortening to 4,096 bytes. It accepts up to 128 exchanges per session and
omits text over 1 MiB or beyond the 64 KiB session display budget.
For callback turns beyond 128, Sessions shows a limit notice. The optional
`omitted_turns` count describes those turns. Tool and turn observations
continue even with text retention off.

Missing, withheld, redacted, omitted, truncated and unsupported values
remain explicit. A conflicting retained side or context disputes the pair
and hides both sides. Identical filtered deliveries are idempotent. A
reviewer's response never advances a tool cursor, supplies a check, becomes
an independent case or enters automatic lesson context.

An otherwise identical redelivery naming `claude-sonnet-4-6` preserves a
stored side whose model is `unknown`. Older writers used that value for
Sonnet. The compatibility check keeps the original model and text.

### CLI receipts

The [disposable pilot](enrollment.md#disposable-cli-pilot) accepts callbacks
only from the enrolled physical root at the approved revision. A startup
creates an attempt. A resume must find the existing session. Turn and item
identifiers become local numbers. The journal allocates a callback position
and writes its observation and optional exchange in one transaction. A
delivery repeated at that position cannot add a second operation. Reusing
a tool label under different item or agent identities keeps separate calls.
Child activity stays on the task. Parentage beyond supplied identities is
unknown. Only callbacks feed this producer. Imported streams stay separate
and cannot add live support for the same operation.

The capture command budgets 1.8 seconds for opening the registry,
reading stdin and recording a callback. A prompt arriving before startup
can wait up to 750 ms within that budget for the same enrollment, client
and session. In a capture-only CLI enrollment (optionally with conversations),
a tool start, return or denial can also wait up to 750 ms for its exact
submission after startup. Each lookup requires the same local session,
checkout, grant and native turn. The wait releases the writer lock.
A missing session cannot be allocated by a tool or a prompt. A receiver
or a Desktop tool never waits for a prompt. The deadline does not extend
and an uncertain commit cannot trigger a retry. A timeout, missing
turn or failed commit leaves the observation unconfirmed. Reopen the
journal to reconcile matching positions before treating it as missing.
Never rerun the underlying command to fill a gap.

The registry checks elapsed time between short lock attempts. It reserves
a quarter of the remaining window for scheduling and cleanup, bounded
to 25–450 ms. A lock released near the deadline may therefore be too late.
Only a plain SQLite lock conflict can trigger another lock attempt.
A short managed write acquires exclusive access to the registry and
recovery file before changing either. This can briefly delay readers.
A cancellation while waiting leaves no mutation to undo. Ordinary writes
retain their usual locking policy. No mutation or commit runs again.
A process pause or disk sync can still delay exit. An expired host timer
alone cannot establish whether an in-flight commit succeeded.

Compare the independently expected events with callback arrivals, hook
exits and reopened observations separately. A successful startup can leave
an empty session. A complete one-tool turn normally adds four positions
for submission, tool start, return and Stop. Duplicate envelope keys, repeated tool
error flags, replay markers, lossy identifiers and unsupported parent
identities are refused. Redelivery of the same valid callback still
uses its original position.

Prompt submission can carry automated text and always has unknown origin.
Stop supplies only the final visible answer. A refusal can remain visible
as text. An explicit denial differs from a missing callback. A pre-tool
notification records an attempt, even when a different hook blocks it.
An MCP error flag contradicts an apparently successful callback. A tool
return proves neither process exit nor file effect. Session loss, a missing
Stop or an interrupted wait leaves any unobserved outcome unresolved.

For one fresh review, the helper run groups delegated attempts. Each call
has its own client, stage, role and attempt. Inline input supplies selected
instructions and requirements from the wire. A reference supplies only
the short dispatch excerpt. The reader never opens the referenced packet.
After a successful process exit it checks the run, stage, revision and
target on the final structured CLI result. A single recognized model in
Claude usage can identify the observed model. A requested name alone
cannot. Sessions shows filtered summary and finding excerpts. The reader
skips tool streams and intermediate model output. Unsupported or absent
sides remain explicit. A missing dispatch never supplies instructions from
the packet. The observer waits for delayed final output while the run is
active. At closure, an unknown exit or unreadable result leaves an open
turn with an evidence gap. There is no backfill if the observer stops early.
Reviewers never create independent task support or authorize an action.

## Manual Desktop recovery

The [Desktop procedure](transport.md#desktop-stop-and-reopen) stages a
local task before any action. `lore desktop arm --json` and
`lore desktop recover --session ID --json` return version 1, mode
`manual`, numeric local `session` and `task` aliases, and these flags.

| Field | Meaning when true |
| --- | --- |
| `checked` | The operator reconciled the fixed marker at least once. |
| `drift` | The marker path was present after an absent baseline. This records one change, regardless of the number of checks. |
| `disputed` | The marker was present with the wrong type or disappeared after observation. This stays set. |
| `stop_reported` | An operator supplied `--stop-reported`. This says nothing about process state. |

The CLI and Sessions display the task alias in base 36. Use the full
decimal session number for recovery. No receipt establishes the native
prompt origin, author or process exit. The three JSON fields `origin`,
`author` and `exit` stay `unknown`. A missing marker can still arrive late.
The check observes the type of a single directory entry. It cannot detect
a change that is undone between samples or distinguish two directories
of the same type at that path. It never retries an action.

A probe is a separate, non-recording source. Its optional
`attempt.desktop` in Sessions contains the four flags. There are no
fabricated turns, model exchanges, calls, verifications or lesson credit.
The event schema and the synthetic demo are unchanged.

## Desktop callback report

The [callback exercise](transport.md#single-chat-callback-exercise)
occupies the same one-per-enrollment slot as the manual probe. It uses
live v1 observations. Neither mode can adopt the other. The first fresh
startup claims the session. Only the exact original synthetic submission
can bind the first turn. A submission can briefly wait for startup under
the [CLI limits](#cli-receipts). An unrelated first request closes this
exercise. A second turn requires a recorded human Stop report and the
exact Continue request. Another chat cannot take over. Neither callback
input nor the private settings authenticate the user.

`lore desktop status --json` checks the marker. Version 1 includes local
`task` and `session` numbers, the four [marker flags](#manual-desktop-recovery),
and `origin`, `author` and `exit` set to `unknown`. The callback fields are
independent of those flags.

- `bound`, `resume_callback` and `continue_callback` report accepted input.
  Reopening the app need not produce a resume callback. A callback alone
  cannot prove a human reopened it.
- `closed` seals the exercise after an unexpected submission. A late
  return on a known turn can still arrive. The trace pairs returns by
  original turn and call. A missing start leaves a gap.
- `tool_starts`, `tool_returns`, `interruptions` and `stops` count distinct
  observed callbacks. A Stop callback can lack a final message. It does
  not mean a person pressed Stop. The `trace` snapshot shows unresolved
  outcomes. Neither a response nor a marker settles a process.

Equal totals can hide two different calls. Plain status names calls without
an observed return, disputed calls, and individual return issues. Trace
snapshots can include an optional `return_issues` array in receipt order.
Each item gives the return position `seq`, observation `turn`, original
`owner`, local `call` and one `reason`. A disputed receipt takes precedence
(`disputed_return`), then an unavailable turn (`missing_turn`), an absent
or ambiguous start (`missing_start` or `disputed_start`), then a start
received after its return (`start_received_later`). A matching start
can resolve a missing-start gap while preserving the observed order.
An ordinary late return after its start needs no warning. These diagnostics
describe storage order only. They create no action or evidence of execution.
They are derived on read, so older readers can omit them. No event,
storage, deletion or recovery format changes.

The additive schema 3 table `desktop_links` keeps one session row with
scoped digests and flags. It is charged to retention, deleted with the
session and never restored from a recovery image. No chat lookup, native
identifier, transcript, command or tool output is required for status.
Display text follows the separate conversations grant. Before downgrading,
stop the pilot, remove its settings and forget the disposable project.
Earlier binaries lack the binding checks. Existing manual probes and the
event schema are unchanged.

## Handoff evidence

[Scoped handoffs](handoff.md) use the original live callback attempt.
The latest terminal callback can request reconciliation. Only a selected
operator-approved progress report may add a goal and area. Treat a reported
failure count separately from observed turn and call counts. Missing exits
stay unknown. No report proves passing checks or earns lesson credit.
A pending recipient, emitted hook output, confirmed receipt, operator
decision and actual effect are distinct facts.

## Selected history

[Imported conversations](seeding.md) have no observation sequence. Their cursor measures only the committed prefix of the selected input. A live link never changes the original evidence.

## First prompt

An isolated launch can reserve a pending receiver before any callback
turn. Its optional `attempt.prompt` summary distinguishes selection,
attempted output and a confirmed first request. The [delivery contract](first-prompt.md)
defines timing, privacy, retention and the independent evidence required.

The [supervised Desktop exercise](first-prompt.md#supervised-desktop-exercise)
keeps the local provider, the runner's native edit observation and the
committed layout check separate. Its offline client double cannot qualify
ordinary Desktop callbacks for lesson delivery or repair credit.
