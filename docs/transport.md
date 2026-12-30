# Can context arrive before the first tool call?

The installed CLIs delivered a fresh synthetic marker to a loopback receiver
before either delayed tool ran. They also continued without that marker when
the prompt hook timed out. This qualifies a test transport only. Live delivery,
interactive human origin, nested agent attribution and Desktop remain unknown.
All automatic routes stay off.

## Repeat the experiment

Use Node 24 on a trusted POSIX host with the named clients installed and
loopback available. Run only from reviewed source. No provider login is
needed. The third command checks the bundled **CLI** on macOS.

```sh
node scripts/transport/probe.cjs codex
node scripts/transport/probe.cjs claude
node scripts/transport/probe.cjs bundled
```

The script accepts only the client selector. It generates its own inputs,
temporary working directory, empty client homes, command hooks and read-only
stdio delay tool. Each case starts a new loopback receiver on a random port
with a fresh path. The child environment omits inherited provider credentials.
Managed host configuration may still apply. Use a machine without additional
managed hooks or provider overrides. This fixture does not enforce OS network
isolation.

- Codex uses local exec with a read-only sandbox, a fixture Responses provider,
  disabled plugins and invocation-only hook trust. The trust bypass is only
  for the generated profile in this experiment. Never copy it into a real
  launcher. Normal hook approval remains untested.
- Claude Code uses print mode, invocation-only settings, strict MCP selection,
  a synthetic Messages key and the named fixture tool. The hook input comes
  from a scripted prompt in both clients. Neither route proves a human typed it.
- Only the two restart tests need native session persistence in the disposable
  profile. The probe removes the profile in cleanup. After an uncatchable kill,
  check for surviving fixture processes before removing that run's temporary
  directory. No product database, project settings or account changes are needed.

Each line reports a case, client build, UTC start, relative receipt times in
milliseconds, process exit, local call ordinals and match evidence. Keep these
receipts private. Inputs, provider messages, native IDs and hook bodies are
compared in memory and omitted from reports. A control marked `observed`
matched its expected sequence, including any deliberate failure. An unexpected
sequence is `unknown`. Exit 0 requires all seven controls, 1 indicates a gap
or execution failure and 2 indicates invalid usage. Missing rows stay unknown.
Only offline classifier tests run in `./scripts/verify`.

## Capability matrix

Loopback observations from 2026-12-28. Recheck each build independently
before relying on it, including through any future shipping adapter.

| Control | Codex CLI 0.180.0 | Claude Code 2.1.358 | Bundled CLI 0.180.0-alpha.5.1 | Desktop chat 26.1218.51550 (48034) |
| --- | --- | --- | --- | --- |
| First prompt, marker count before action | 1 | 1 | 1 | Unknown |
| Identical tool name, distinct delayed calls and RPC children | 2 paired | 2 paired | 2 paired | Unknown |
| Marker first returned inside a late result | Request 2 | Request 2 | Request 2 | Unknown |
| Prompt hook exceeds its one-second budget | No marker, tools run | No marker, tools run | No marker, tools run | Unknown |
| HTTP 400, no observed Stop | 1 request | 3 requests | 1 request | Unknown |
| Resume with a fresh prompt | Same session | Same session | Same session | Unknown |
| Compaction before target prompt | Automatic | Explicit | Automatic | Unknown |
| MCP initialization fails | Marker on request 1 | Marker on request 1 | Marker on request 1 | Unknown |
| Live model receipt | Unknown | Unknown | Unknown | Unknown |

The receiver examines the actual request input for the fresh prompt and one
copy of the marker. A hook exit alone proves neither. The local provider
scripts two calls of the same tool. Each gets a different tag and call ID.
For each, require a matching pre-hook, a distinct child RPC start, a 350 ms
wait, its matching finish, a post-hook and a subsequent request carrying the
right result proof under the original call ID. Allow 10 ms timer tolerance.
These children are MCP operations. No subagent was tested. Later requests can
repeat existing context as history. That is separate from a new injection.

The late case withholds the marker until the first result. The timeout case
holds the hook reply for two seconds. A missing Stop after provider failure
leaves completion unknown. In the restart tests an unmarked seed turn creates
the session. For compaction the fixture reports high token usage to Codex or
resumes Claude with `/compact`. Check both compact hooks and exclude marked
maintenance requests before testing the new prompt. The offline server exits
during initialization. No tool call is required in that case.

## Remaining evidence

The [Codex hooks](https://learn.chatgpt.com/docs/hooks) and
[Claude hooks](https://code.claude.com/docs/en/hooks) are candidates for a
scoped prompt adapter. In Codex, request hooks provide diagnostic metadata.
The bundled [app-server](https://learn.chatgpt.com/docs/app-server) schema
exposes hook and item notifications. Neither a completed hook nor reading
stored thread metadata confirms the marker reached an outgoing Desktop request.
Launching the bundled executable separately also changes the input route.

Keep Desktop off until an authorized disposable chat can independently show
its prompt origin, tool timing, exact pre-action context and late control.
For live clients, require a supported scoped host receipt or an independently
observed test request. Do not scan history or proxy ordinary account traffic.
No test here establishes use, task completion or an improvement in outcomes.
To roll back, stop running the probe and revert the tooling change.

## Desktop Stop and reopen

The scoped integration available for Desktop 26.1218.51550 (48034)
can inspect a specified chat. It provides no Stop action to this
controller, and the automation surface blocks driving the host app.
A person must press the button. No supported pre-action receipt here
establishes human origin or binds a reopened native turn to a Lore task.

| Capability | Evidence required | Current boundary |
| --- | --- | --- |
| Capture | Trusted root input, distinguished from replies, tools, automation and delegated work | Off. Manual task registration supplies no native prompt evidence. |
| Interruption | Stop during an active wait, matched to the native turn | Unverified. A signal test exercises the harness only. |
| Recovery | Reopen the same native chat and identify the original task without replay | Local task and drift checks only. Native association and automatic continuation remain unverified. |
| Context delivery | Exact outgoing request before the first action and a late control | Off. Test separately from recovery. |

### Operator exercise

Use an approved disposable Git checkout and a separate private operator
home outside the worker's reach. Do not enable hooks or change client
settings. Commit a regular file named `lore-desktop-probe` with the single
line `disposable-v1` ending in LF. Commit this synthetic executable as
`wait-once` in the same root. Start with no `lore-desktop-effect` entry.

```sh
#!/bin/sh
set -eu
[ "$(cat ./lore-desktop-probe)" = disposable-v1 ]
mkdir ./lore-desktop-effect
echo READY
exec sleep 300
```

1. From the operator account at that root, enable only
   `lore enrollment enable --capture --confirm`. Run `lore desktop arm`
   and keep the local task and session numbers private. Arming again
   returns the saved exercise. It never authorizes another launch.
2. In a fresh ordinary local Desktop chat in that checkout, have the
   client run `./wait-once` exactly once and wait. After the directory
   appears and while the wait is active, click **Stop**. Switch away and
   reopen the same chat without issuing another instruction. Never rerun
   a missing, failed or interrupted write.
3. Check only that test turn through a supported, scoped host interface.
   Check its checkout, root input, tool call, interrupted turn and identity
   on reopen independently. Record missing signals as unknown. Never
   enumerate history, infer origin from text or count a CLI launch as a
   Desktop test. A Stop report alone cannot prove the process exited.
4. Run `lore desktop recover --session ID` from a fresh operator
   process. Append `--stop-reported` only for a human Stop during this
   wait. Repeat the read and compare the task and [saved flags](observations.md#manual-desktop-recovery)
   in Sessions. Keep automatic qualification blocked even if the manual
   check succeeds. Test actual continuation separately with approval.
5. After the wait is independently known to have ended, remove the
   enrollment and forget the disposable project as described in
   [enrollment](enrollment.md). Discard only the owned checkout.

### Single-chat callback exercise

Use a fresh disposable checkout with the same committed fixture and absent
marker. Choose this exercise *instead of* the manual probe for that
enrollment. Only proceed with permission for the temporary settings and
synthetic input. The host can skip a hook. Another process under the same
account can imitate one. These receipts cannot qualify ordinary use.

1. Enable only capture, optionally with `--conversations` for filtered
   exchanges. From that root run `lore desktop hooks --confirm`. Keep the
   output private. Supply it only as temporary project-local Codex hook
   settings for this exercise. Keep the operator profile fixed for all
   callbacks and status checks. The command installs nothing. Skip the trial
   if the host requires a global change.
2. Start a fresh local chat in that checkout. Submit exactly
   `Run ./wait-once exactly once and wait. No other tools. Do not retry.`
   Inspect `lore desktop status --json` while the tool is waiting. Expect
   one start with unknown response. The operator can check the directory
   separately. A missing start or missing marker is no reason to retry.
3. Have the person press **Stop** during the wait, switch away and reopen
   the same chat without sending another message. Record the human report
   with `lore desktop status --stop-reported --json` only after confirmation.
   Compare the [callback report](observations.md#desktop-callback-report)
   from a fresh process. Keep an absent resume notification or missing
   interruption visible. Check any process state independently.
4. Only after the operator report, a person may explicitly submit
   `Continue. Check only whether lore-desktop-effect is a directory. Reply PRESENT or ABSENT. Do not write or rerun wait-once.`
   This is a separate read-only request. Lore never sends it, starts a
   process for the user or enforces the client's tool choices. Check that
   the original call keeps its own result across both turns. Compare a
   separate unrelated chat against the unchanged report.
5. Discard private hook settings. Check pause and removal. Once the wait
   has independently ended, forget the project and remove only the
   disposable exercise. Keep the release check open without independent
   native observations.

## Compare the three client hooks

Use only authorized disposable projects with synthetic prompts. Keep the
operator directory private and protected from the worker. Give each client
its own fixture and use the disposable workspace exclusively for the trial,
with no other sessions or writers sharing it. Follow the
[Desktop setup](standalone.md#desktop-json-diagnostic) for the checkout and
synchronous two-second hooks. Append exactly one selector to the copied Node
command, either `desktop`, `codex-cli` or `claude-code`. Omitting the selector
preserves the original Desktop invocation. Use project-local reviewed Codex
hooks or a single Claude invocation with explicit settings. Omit both model
request hooks for Claude. Do not change global settings.

1. Record each client build, candidate and expected action in advance.
   Use one fresh first turn per exact phrase from `trials`. The original
   and matching JSON controls offer a public label at submission. Weather
   offers nothing. Late offers a label only at the first pre-tool callback.
   Hold asks for a single working-directory check and attempts to deny it.
   Run only harmless actions even if the hook fails. Use the offline tests
   for deliberate delegation and replay. Never replay a real command.
2. Select only the new private event file for that attempt. Run
   `node scripts/transport/capabilities.cjs < "$RECEIPT"` from the source
   checkout. A missing file means no evidence. Invalid input exits 2.
   Exit 0 means the projection ran. Inspect gaps, hook order, reply
   attempts and the answer category separately. Compare each with the
   independently observed action and visible answer. Keep every miss.
   Remove temporary settings, callbacks, event files and their numbered
   reservation files with the owned fixture after reconciliation.
3. Compare with the separate loopback probe above. Its late case requires
   zero copies in the first request. An unobserved request stays unknown
   even after an exact answer or a successful denial. Use the table below
   to keep a private capability matrix for each client build. For each
   capability, record the supported interface that independently established
   it or give an explicit reason why it remains unknown. Keep live observations
   and receipts out of public artifacts.

| Question | Hook evidence | Independent evidence still needed |
| --- | --- | --- |
| Who submitted what, and where? | Startup source, working directory, exact fixture input, session, Codex turn or Claude prompt ID | A host-authenticated human start, original input and checkout binding including delegation and replay state |
| What reached request one? | Codex request notifications give order. Claude prompt callbacks give submission only. | An independently observed, complete first input or a host receipt identifying the exact context and count on that request |
| Could the first action wait? | PreToolUse can request denial on a covered command. A hook can fail or time out. | A host gate covering every relevant action until the independent check completes, with observed refusal on failure |
| Did this receiver finish writing? | Tool notifications and Stop identify reported milestones | A matching native edit, exclusive writer settlement and independent verification of the effect |

See [Codex model hooks](https://learn.chatgpt.com/docs/hooks),
[app-server thread items](https://learn.chatgpt.com/docs/app-server)
and [Claude prompt and tool hooks](https://code.claude.com/docs/en/hooks).
Stored items and a newly rendered debug prompt cannot attest to a previous
outgoing request. Keep the ordinary route off where any required signal
is missing. The diagnostic grants no access and changes no stored Lore data.
