# Control one disposable checkout

Use a reviewed Lore binary and Git from a trusted operator environment.
Run these examples only in a disposable Git root. Stop old Lore processes
first. Keep the operator account, registry, Git metadata and decision channel
outside the worker's control. Enrollment alone starts no producer. A checked-in file cannot enroll a project.

## Operator commands

```sh
lore enrollment preview --capture
lore enrollment enable --capture --confirm
lore enrollment status --json
lore enrollment pause
lore enrollment remove --confirm
```

Preview checks the checkout and lists requested permissions without creating
files. Enable checks ownership and installs one inert, owner-only marker
in this worktree's Git administration directory. It leaves hooks and client
settings alone. Each enable replaces all choices and issues a fresh
generation for up to 24 hours. All choices default off.

| Option | What it allows |
|---|---|
| `--capture` | Operator-supplied imports, staging and disposable callbacks, metadata only by default |
| `--text` | Optional filtered display values when capture and `watch --details` are also selected |
| `--conversations` | With capture, retain selected filtered prompt and response text for [task attempts](observations.md#task-journal). Independent of import display values. |
| `--handoff` | With capture, permit [selected handoffs](handoff.md) in isolated operator-controlled CLI launches. |
| `--injection` | Eligible version lookup for the opt-in fixture receiver |

Explicit `lore lesson search` and `lore lesson show` commands and a manually
started `lore mcp serve` can still read eligible approved lessons while the
enrollment is active, even with `--injection` off.

The commands accept `--json` and report version 1, state, the four original option flags,
an optional `conversations` flag (absent means false) and
`live: false`. A missing enrollment is `absent`. A changed commit reports
`revision-changed` and blocks ordinary reads and writes. Only an enabled
enrollment reports active options. Pause revokes immediately. Remove also
deletes the matching marker. A foreign file stays in place and removal
reports an error even though the grant is revoked.

Check status and inspect ownership before clearing a conflict. If the
original marker of an enrolled checkout is gone, clear the conflict first,
then run `lore enrollment remove --confirm` to retire the old enrollment.
Enable again only after a fresh operator decision. An orphan marker from
an interrupted first installation grants nothing. Never replace a conflicting
file automatically.

## Identity and retention

Follow the [physical identity checks](lifecycle.md). An alias to that same
root has no additional authority. Copies, retargeted aliases and siblings
cannot inherit approval. Protect the local Git config, refs, object store and
HEAD reflog. The latter must be a regular, single-link file. Switching branches,
resetting back to the approved SHA or rewriting the reflog invalidates the
recorded position. Missing or conflicting evidence fails closed. Restoring
an entire machine image or a compromised operator account is outside scope.

An enrolled checkout cannot fall back to manual approval. Pause and removal
preserve retained data and a disabled row. Use `lore project forget --confirm`
to purge the checkout under the existing deletion policy. A renewed grant
cannot revive old session handles or prior review tokens. A fresh operator
can still review retained cases and lessons across generations. Manual-only
checkouts keep their existing command flow.

Enrollment or staging upgrades the private registry to schema 3. Opening
an older store adds empty tables. Existing schema 2 enrollments keep their
session bindings with conversation retention off. No earlier text is
imported. Observation and recovery formats stay the same. Older binaries refuse this registry. For rollback, stop clients, remove
enrollments with the current version and keep the protected registry offline.
Use a fresh empty store for older code. Never lower the schema number or
restore an earlier grant database over a newer deletion ledger.

## One verification after a repair

The trusted controller selects an existing failed exact-file case on the
approved base. Its task, condition and prerequisite are fixed before the
writer publishes a commit. The fixture obtains the writer's object ID from
its own commit operation, independently of the imported Claude response.
A HEAD observation or an agent assertion alone cannot establish authorship.
No CLI, hook or MCP endpoint accepts production receipts.

The registry spends the grant's single transition in a durable transaction
before reading the artifact. Only the witnessed immediate single-parent
child can qualify. Check continuity, the pinned parent and the prerequisite
before reading the exact target once. Recheck the grant and checkout before
saving the verdict. A failure spends the read. A crash after the claim leaves
the result inconclusive. No worker receives file content. Any other access
at the child requires a fresh operator decision. The manual check path still
requires fresh approval.

## Check the worker boundary

A confirmation flag or a private directory alone cannot identify a human.
An unrestricted process running as the operator can approve itself and
modify the registry. **Keep automation off** unless the specific adapter
enforces a supported isolation boundary around every worker and descendant.
Run the following opt-in check on macOS with a trusted CLI build, Node 24 and
Codex CLI installed.

```sh
node scripts/transport/boundary.cjs /path/to/trusted/lore
```

The fixture creates temporary homes, a fresh Git root and a Codex sandbox
profile. It checks a positive workspace write, CLI enrollment, a real review
token for a synthetic decision, registry access and Git metadata protection.
Only the deliberately unrestricted control may approve the fixture decision.
This tests one sandbox invocation. It cannot qualify an ordinary client,
an unsandboxed plugin, or an inherited host configuration.

## Rehearse one Claude Code lesson in Codex

Use the [transport experiment prerequisites](transport.md). Build the
test executable in a private temporary directory. Run it from `internal/cli`.

```sh
./scripts/build-web
scratch=$(mktemp -d)
./scripts/go test -c -o "$scratch/rehearsal" ./internal/cli
(cd internal/cli && "$scratch/rehearsal" -test.run '^TestPriceRehearsal$' -test.v -price-controls)
(cd internal/cli && "$scratch/rehearsal" -test.run '^TestPriceRehearsal$' -test.v -price-rehearsal)
```

The controls can run without approval. The second invocation displays the
exact synthetic advice and waits for the operator before creating version 1.
Remove the temporary executable and empty directory after the test.
Ordinary Go tests use an isolated simulated decision and never start a client.

Two explicitly synthetic Claude Code imports on distinct failing commits
must independently recover the same price of `7.03`. A separate fixture
task maps the approved rule to 905 cents with an independent answer key of
`9.05`. The prompt hook asks for only that exact version. A loopback provider
compares the first request before the first tool call. A scripted formatter
and the fixture controller produce the target file. Go reads it separately.

Compare confirmed delivery with withheld advice, an unrelated prompt and a
dropped first-request acknowledgment. Later requests cannot repair missing
proof. Both the assisted and withheld comparisons can pass. The provider
uses a script, so the result establishes neither motive nor benefit. Temporary
stores and profiles are isolated from all live evidence and counts.

## Disposable CLI pilot

Use only with separate authorization for the disposable checkout and
synthetic data. Do not install global hooks or attach this to ordinary
work. A same-user program can imitate callbacks. Even an interactive
terminal accepts automated input. Neither client proves the trusted root
and human origin needed for unattended use. The pilot supplies no advice,
lesson evidence, verified effects or authorization for another project.

- For a trusted, isolated launcher, use `lore capture hooks --client codex-cli`
  or `lore capture hooks --client claude-code` from the enabled checkout
  root. Treat the generated settings as private. Supply them only to the
  approved invocation. They include the executable location and a binding
  for this generation and client. Lore installs nothing. Regenerate old
  settings to apply the two-second timeout. Keep any earlier host deadline.
  The wrapper suppresses recorder output and lets the client continue
  on success or failure. Only the [Codex Stop wrapper](https://learn.chatgpt.com/docs/hooks#stop)
  returns an empty JSON object to the host. Regenerate older settings
  for that response. It does not confirm storage. Inspect Sessions for
  missing records.
  Discard the settings on pause, removal or rollback.
- Review capture requires both `--capture` and `--conversations` at enrollment.
  In a private launcher, create a fresh v3 review-plan or review-implementation
  run with owner-only directories and files outside the checkout. Start
  `lore capture review --run "$run"` as a background child in that checkout
  and wait for `Ready for this review.` before starting the normal helper
  run. Wait for the observer on completion. Never attach it to a used run.
  It reads one run's state and direct call receipts. It never launches or
  controls the helper. This works even when delegated clients skip hooks.
- Inspect [CLI receipts](observations.md#cli-receipts) with `lore ui`.
  Pause to revoke the generation. Stop the launcher and discard its private
  settings. Remove enrollment and forget the project when disposing of
  the test. A helper owns its originals under its separate retention rules.

The pilot adds an empty position table and session deletion trigger to
schema 3. Earlier schema 3 builds ignore these positions. Stop all producers
before switching versions. Session deletion removes callback positions
and exchanges. No live session enters a recovery image. No history import,
profile edit or enrollment option change occurs on upgrade.
