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
