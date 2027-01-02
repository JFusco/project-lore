# The first prompt

A lesson can help only if it reaches the receiver in time. A handoff offers
to continue an existing task. Seeing either in **Sessions → First prompt**
confers no permission to act. Ordinary launch, Desktop, background collection
and unattended continuation remain off.

## Check an installed CLI locally

Run `lore connect --help` to read the exact JSON layout rule before
approving the sample. Use a trusted environment with Git, the selected CLI
on PATH, a private temporary directory outside any checkout and
`/usr/bin/curl`. The command uses a loopback provider and fixed synthetic
input. Use an environment without additional managed hooks or provider
overrides. The temporary profile does not enforce operating-system network
isolation. Skip the exercise if you cannot ensure loopback-only operation.
Run each case in a new process.

```sh
lore connect --local --client claude-code --approve-sample --json
lore connect --local --client claude-code --approve-sample --unrelated --json
lore connect --local --client codex-cli --approve-sample --json
lore connect --local --client codex-cli --approve-sample --unrelated --json
```

Each invocation builds a disposable Git project and a private registry.
The sample writer fixes two distinct committed failures. Lore checks each
direct child once, enrolls the third failing base and applies the explicit
sample approval to one fixed draft. The installed client receives the task
on that third base. It never performs the sample repairs.

The [launcher](../internal/connection/host.go) creates a temporary profile
and installs only its generated hooks there. Codex runs with invocation-only
hook trust for this generated setup. Never reuse that option with unrelated
hooks or an existing checkout. Claude starts with tools disabled. The local
provider has no upstream and returns just a terminal response. Any observed
tool start fails the exercise. Use an isolated machine if you cannot trust
the installed executable or other processes running under the same account.
A temporary profile is not a security boundary against a same-user process.

The provider checks the original prompt and exact context in the first
request. Claude wraps the sample in user text. Codex supplies a developer
message. Only the recognized client metadata may precede the single user task in user text.
The environment block from Codex must match the temporary checkout.

The [Codex request check](../internal/connection/codex_request.go) targets
Codex CLI 0.180.0. It reads identity from the JSON body's `client_metadata`
and ignores HTTP headers. Both `session_id` and `thread_id` must match the
`SessionStart` session ID, and `turn_id` must match the `UserPromptSubmit`
turn ID. An optional `x-codex-turn-metadata` string inside `client_metadata`
must encode a JSON object with all three matching IDs.

The top-level `generate` may be omitted or set to `true`, and `type` may
be omitted or set to `"response.create"`. The body must omit
`previous_response_id`, `conversation` and `prompt`. In either metadata
object, `request_kind`, `history_initialization` and `root_turn_id` are
optional. If present, they must be `"turn"`, `"new"` and the submitted turn
ID, respectively. Either object is refused if it contains
`x-codex-parent-thread-id`, `x-openai-subagent`, `parent_turn_id`,
`parent_thread_id`, `forked_from_thread_id`, `forked_from_ordinal_exclusive`
or `subagent_kind`. This marker check is limited to those keys. The operator
must establish request order independently of the body.

Offline unit tests exercise the nested description and explicit generation
fields. The `connect` and `learn` process doubles supply the outer IDs.
The transport observations below predate these request checks. Compatibility
with an installed client is a separate operator check.

The command requires the correct session and turn through Stop,
a successful exit and the corresponding journal state. A changed format,
second request, missed deadline or ambiguous result fails verification.
The version 1 JSON result has mode `local_sample`, the client, delivery
`confirmed` with one first-request copy or `withheld` with zero for the
unrelated control. The command removes its temporary files on return.

The sample uses the synthetic rendering policy. It cannot establish an
ordinary human start, delivery to a remote model, application of a lesson,
a settled writer or release readiness. It cannot accept a receipt from
stdin. Stop invoking the command to disable it. No existing grant, lesson,
schema, client settings or automatic launch path needs to change.

## Try the isolated path

Run `./scripts/build-web` followed by
`./scripts/go test -race -count=1 ./internal/delivery ./internal/journal -run 'Test(Root|Match|First|Delivery|Receiver|Prompt|Envelope)'`.
The [launcher test](../internal/delivery/root_test.go) uses a temporary Git
checkout and a real registry with synthetic callbacks. The
[receiver tests](../internal/journal/receiver_test.go) start with reviewed
repairs, change versions and reopen the database. Neither launches a model.

The integration point is [delivery.Start](../internal/delivery/root.go) in
a trusted operator process. `lore connect` confirms delivery only from its
own loopback observation in the temporary sample registry. CLI commands,
installed hooks and MCP tools cannot assert human origin or accept
caller-supplied receipts.

1. Obtain separate consent for a disposable trial. Own an exclusive workspace
   and a dedicated, ordered callback channel for one isolated root. Disable
   delegation. Require the current [enrollment](enrollment.md) with capture
   and the relevant handoff or injection permission. Independently witness
   the original request, client and working directory. A callback cannot
   establish these facts. Do not start this path if attribution is missing.
2. At startup match the session, reserve its pending attempt and snapshot
   possible cross-client checkpoints. A resume cannot reserve another.
   Match a complete, locally registered request against fixed operator rules.
   Only the policy supplies the target, prerequisites and expected result.
   The first submit must match the launch request, session and client turn
   shape. Keep the comparison in memory. Do not store the prompt or its hash.
3. For example, “Resume repair validation” selects a goal and focus without
   specifying the sender or task. Recheck the unique current head and workspace.
   Several matches require an operator choice. More than 64 candidate
   checkpoints suppress automatic task selection. Drift takes priority over advice.
   A checkpoint can have only one receiver. A repeated offer cannot silently
   move to a new chat. Use the [explicit operator decision](handoff.md#offer-once)
   before continuation. Ignore premature callbacks before assigning a
   position or invalidating a checkpoint. Recheck stale progress on resume or compaction.
4. At the first matching submit, look up the exact rule and prerequisites
   locally. Compare approved committed inputs to the index and working files.
   Check the original failure still exists. Select up to three different
   current approved versions with eligible evidence. Skip suspended, ambiguous,
   conflicting or unsupported cases. Keep the target-specific exact rule
   separate from the [layout check](repairs.md).
5. Forward one synchronous hook response. Limit serialized context to the
   smaller of 1,152 bytes and the host allowance after wrappers. Require a
   verified conservative byte bound below 1,500 receiver tokens in total.
   Fall back to a short reference if whole advice cannot fit or the host
   could elevate it. Suppress even the reference when no safe bound exists.
   Free-form inline text is for controlled synthetic exercises only.
   See the restricted layout channel below for the fixed vocabulary.
6. Give startup and each hook at most two seconds each, with an earlier host
   deadline taking precedence. Allow a brief concurrent writer to finish
   within the remaining budget. Fence tool dispatch. Close the window on
   timeout, a lost channel, the first tool boundary or Stop. Forward errors
   as silence and discard late output. Never enqueue a retry. MCP startup
   plays no role here.

## Interpret a receipt

- **Selected only** means the lesson matched but its text was withheld.
- **Delivery attempted** means the renderer prepared context. A hook can
  return successfully even if the host drops its output.
- **First request confirmed** requires a separate trusted transport observer.
  Match the session and turn, a transient digest of the observed user
  input and one exact context block
  on request one before releasing an action. Only included versions receive
  exposure credit. A confirmed reference proves receipt of that reference
  alone. A later history copy, model reply or process exit cannot qualify.
  On the ordered channel, call `Root.Confirm` before forwarding the first
  `UserPromptSubmit` to capture, because any recorded turn or observation
  makes confirmation ineligible and a refused call is final for that launch.
  Before releasing a tool, the operator can reserve a
  [later outcome](standalone.md#inspect-one-later-task) for one eligible rule.
  Effectiveness remains a separate measurement.

| Surface | Evidence from temporary exercises | Remaining limit |
|---|---|---|
| Codex CLI 0.180.0 | Local provider observed one combined block in the developer role before the tool. A deliberately late submit produced no block. | Trust the launch separately. Ordinary hook input cannot prove root origin. Withhold inline advice. |
| Claude Code 2.1.358 | Local provider observed one wrapped block in user input before the tool. The late control produced no block. | Treat the host reminder as potentially privileged. The signed-in response cannot establish the first request. |
| Codex Desktop | No independently observed first request in this exercise. | Project trust, native attribution, the first request and late control still need separate qualification. A bundled CLI run cannot substitute. |

Both local transports also withheld unrelated advice. These observations
cover synthetic inputs and a local provider. They do not qualify live use
or establish benefit. See the [transport controls](transport.md).

## Storage and rollback

The additive `first_requests` and `prompt_lessons` tables extend the
existing registry. The optional `attempt.prompt` summary reports local
aliases, versions, selection, attempt and confirmation without lesson text.
The irreversible dispatch fingerprint prevents a second reservation for
the retained session. No model input, response or hook token is stored by
delivery. Conversation capture requires its own permissions.

Stop the isolated launcher to disable the path. Remove enrollment to
invalidate access. Forgetting a lesson removes its links. Session retirement
or checkout deletion removes the receipt and selections. They follow the
registry budget and age limits and cannot be reconstructed from an event
backup. Use the current version to forget test data before downgrading.
Older clients do not display these summaries or budget for them.

## Restrict delivery to an exact layout version

The [layout channel](../internal/delivery/layout.go) is an integration point
for an independently supervised operator. No ordinary client adapter
qualifies. The operator must witness a new human task and exclusive supplier,
hold all actions, inspect the actual first request and witness the writer.
A true field reports an external guarantee. It cannot establish one. Never
populate these fields from hook input, prompt content or a model response.

Set the launch's layout channel to one approved ID and revision, with
fixture mode off. Register one full phrase and one JSON layout condition.
Use a dedicated minimal startup object with the exact event name, checkout,
session and startup source. At submit use the event name, checkout, session,
prompt and client turn key. Unknown fields, partial event shapes, compact,
resume, fork, replay or delegation cannot supply this version.

Lore checks the failing target and prerequisite and matches the pinned
supervised approval to one of the two exact [layout transformations](../internal/journal/application.go).
No other wording can be sent on this channel. When the version changes or
the serialized advice cannot fit, send nothing. Never substitute a shorter
reference. The ordinary two-second deadline and any earlier host limit
still apply. Verify one copy independently with the ordered action gate
closed, then reserve the original receiver's action. Selection, confirmation
and reservation each check eligibility. Do not retry an uncertain write.
The channel does not combine a new task with a continuation.

New decisions reject default-ignorable characters, variation selectors and
the braille blank in addition to existing single-line restrictions. This
rule adapts Beacon's hidden-text checks under its [MIT license](../internal/journal/BEACON-LICENSE).
Existing records are not rewritten. Hidden advice is withheld from retrieval
and may still be suspended or forgotten. Replacement requires a fresh review.
No storage migration is necessary. Disable the channel before rollback.
Remove or replace affected earlier approvals before using a version without
the visibility guard.

## Supervised Desktop exercise

The [internal exercise](../internal/connection/learning.go) has no installed
Desktop launcher or command. Its [offline test](../internal/connection/desktop_learning_test.go)
uses a client double, a scripted local provider and a temporary registry.
The script supplies the edit. This checks the evidence rules. It cannot show
that an installed client delivered advice, that a person started a chat or
that advice improved a model's work.

The trusted runner must verify the application, a fresh profile for
each turn and the exact project before submitting a task. The temporary
project has a unique display name. Its full path must still match.
The four-minute Desktop limit covers cold startup and shutdown. Hook
deadlines stay unchanged. Limit edits to the worker copy of `sample.json`
and stop every writer before reporting completion.
Observe every native action in the turn, fail the exercise on any action
other than the single patch, and never omit an observed action from the
projection.

Immediately before Send, the operator must identify the app server and
every helper in the temporary profile, verify the displayed project,
and inspect all its native diagnostics. Stop on an unexplained process,
restart, missing diagnostic or earlier work. Report these fields once
through the runner's private `beforeSend` callback before forwarding any
hook. Cancel on error. No hook or HTTP endpoint can supply this check.

| Observation | Required value |
|---|---|
| `root`, `thread` | Exact project path and fresh native root thread ID |
| `provider`, `isolated` | `sample` and `true` for the local exercise |
| `profiles`, `servers`, `threads` | One each |
| `unknown_processes`, `turns`, `inferences`, `tools` | Zero each |

The first session callback must match the observed thread. Keep watching
through shutdown. A later matching edit cannot clear an earlier conflict.

The separate [signed-in startup check](../internal/connection/desktop_start.go)
requires `openai` in place of `sample`. It returns only the observed thread.
The operator must verify sign-in independently, keep account requests away
from the local script and match that thread to the original request, tool
call, result and completion. A quiet start alone proves neither delivery
nor learning. An automated submission cannot establish a human start.

### Identify an automatic suggestion before Send

Desktop can start a suggestion turn before an operator submits anything.
The project may receive `UserPromptSubmit` for that turn. A hook name,
timing or the absence of tool calls cannot identify the initiator.

To diagnose this refusal, call `SignedDesktopStart` with the same profile
fields, exactly one turn, zero requests and tools, and a `before_send`
array. The trusted operator must observe the full interval before Send,
verify a fresh root and reject copied, resumed, delegated or additional
activity. Use only records from that interval. Group the two native
observations first and the two project hooks second, preserving order
within each source. Each row has a `type` and exactly the other fields
listed here.

| Row type | Other fields |
|---|---|
| `session_configured` | Native `thread` and `thread_source` equal to `ambient_suggestions` |
| `task_started` | Native `thread` and `turn` |
| `SessionStart` | Hook `session`, `cwd` and `source` equal to `startup` |
| `UserPromptSubmit` | Hook `session`, `cwd` and `turn` |

The native thread and hook sessions must match the observed root thread.
Both directories must match the project and the turns must agree. Omit
prompt bodies. The operator must check original records for conflicts
before reducing them. The check cannot authenticate the operator or
detect a replay of an entire previously valid observation on its own.

A match returns `ErrDesktopSuggestions` and no thread. Conflicting or
incomplete evidence gets a generic refusal. End the exercise in either
case. Never remove the turn from the counts or reuse its profile.

For an authorized control, leave a fresh window idle, then open a
disposable project with an empty composer. Vary the delay before opening.
Confirm the selected workspace independently and compare the native
source with the hooks. Missing diagnostics leave the result unknown.
Keep ordinary delivery disabled. Run the control in a fresh, isolated
profile, make no persistent changes and discard the profile afterward.

### Inspect the original requests

The runner must inspect the original requests before reducing them to the
exercise fields. Count advice across the entire request, check the original
task including any client framing, and reject credentials, alternate
providers, continuations and delegation. After Send, a separate auxiliary
request to the local script must receive no model response, advice or tools. Account for it separately
only when its identities are disjoint and it has no task workspace.
Stop on ambiguous activity or any additional task request.

The private hook and provider endpoints accept only plain local requests.
The HTTP `Host` must exactly match the generated loopback host and port.
The permitted ordinary headers are `Content-Length`, `Content-Type`,
`User-Agent`, `Accept`, `Accept-Encoding` and `Connection`. Send bodies
with `Content-Length` and omit transfer encoding.
An unexpected `Host`, path, query string, trailer or extra header invalidates
the exercise, even after an edit. Desktop may declare resource and model
lookups alongside the image viewer, tool search and patch tool. The
script can emit only one fixed patch. A tool declaration never authorizes
an extra call.

The exercise requires the same `originator` (`Codex` or `Codex Desktop`)
on both requests in addition to the Codex identity checks above. It refuses
unclassified request, identity, message or text-part fields. An inner
originator must agree. A matching checkout environment frame must precede
the task. The runner wraps each private hook in an object with `client`
set to `codex-desktop` and the callback in `event`. These labels check
consistency with the runner's observation. Stop must omit background tasks
and scheduled work. Both requests must preserve the original advice count.
The CLI sample still permits an absent originator, or `codex_exec` or
`codex_cli_rs` when supplied. Compatibility with installed versions
requires separate verification.

Only two unexposed, independently verified commits can trigger a decision
on the pending layout rule. Refusal ends the run. The next fresh task must
carry version one exactly once in request one before the patch is released.
The operator checks the patch, permissions, returned result and worker
bytes. The [journal](../internal/journal/desktop_layout.go) also checks the
runner's separate, ordered projection of file-change start, completion and
turn completion against the same thread, turn, call and path. The projection
is an internal contract. No raw app stream or existing history is imported.
Any missing evidence prevents credit. One check of the witnessed direct
child spends the verification. A matching exposed edit leaves support at two.
The temporary registry is removed on exit. Ordinary Desktop delivery and
handoffs remain disabled.
