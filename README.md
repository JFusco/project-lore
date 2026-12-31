# Project Lore

Project Lore keeps a local record of coding sessions and tool calls. Inspect what returned, what was interrupted and what still needs verification. Import synthetic Codex CLI or Claude Code streams in an explicitly approved Git checkout. Check whether a committed edit fixed a problem and review a draft before recalling advice on a later task. Always-on capture, automatic advice and external delivery are disabled.

## Try it

Use Go 1.27.5, Git and Node 24.14 for local development. The wrapper also recognizes the pinned toolchain in the user cache. The first build can fetch dependencies.

```sh
./scripts/install-hooks
./scripts/verify
./scripts/go build -trimpath -o bin/lore ./cmd/lore
./bin/lore doctor
./bin/lore demo
./bin/lore demo --checks
./bin/lore demo --effectiveness
./bin/lore replay --json < internal/cli/testdata/stop.events
./bin/lore project --help
```

The demo replays a synthetic Codex Desktop interruption. Follow T1/C2.

| Stage | Evidence |
|---|---|
| Stop | The wait was interrupted. The original process was last seen running. |
| Continue | After reopening SQLite, a check on turn 2 confirms the intended effect. The exit is still unknown. |
| Late exit | The original process exited with code 1. The check still stands. Only one write was recorded. |

Doctor, the interruption demo and replay use owner-only temporary databases. Replay reads synthetic v1 records from stdin and prints a report only after the final record. Ctrl+C interrupts the local reader without sending instructions to an agent.

Run `lore demo --checks` to see how an independent artifact check can
distinguish a failed repair from a verified recovery. Add `--json` for
the cases and supporting task IDs. The example uses synthetic data,
reads no project files and saves no advice.

Run `lore demo --effectiveness` for paired simulations with and without
guidance. Compare repeated mistakes and wasted calls alongside verified
completion. See [personal v1 checks](docs/personal-v1.md) for custom
fixtures, the code map, a separate wiki reader and optional local standards.

To check a newly launched CLI with synthetic data, see the [local first-request exercise](docs/first-prompt.md#check-an-installed-cli-locally). Run `lore connect --help` to inspect the rule and required approval.

To review a lesson and check a subsequent edit, run the [supervised Codex CLI or Claude Code exercise](docs/repairs.md#check-a-later-edit-locally) with synthetic data and a local scripted provider.

## Checkout commands

Run these only at the exact root of a disposable Git checkout with a commit. Help requires no registration.

| Command | Effect |
|---|---|
| `lore project approve` | Record a private grant for this checkout at its current HEAD. |
| `lore project status --json` | Check for a matching grant. A missing approval returns exit 1. |
| `lore project forget --confirm` | Revoke this checkout and delete its managed data across revisions. This is irreversible. |

These three commands accept `--json`. A new HEAD requires fresh approval. These checkout commands never register other worktrees or start a service. The replay CLI always stays ephemeral.

## Watch a synthetic Codex stream

Build Lore above. From the approved root of a disposable checkout, run the
following with `LORE_ROOT` pointing to the Lore source directory.

```sh
"$LORE_ROOT/bin/lore" watch --stdin < "$LORE_ROOT/internal/cli/testdata/codex.events"
# Use the session number from the previous command.
read -r SESSION
"$LORE_ROOT/bin/lore" session "$SESSION" --json
```

Enter the local session number when the shell waits for input.
Watch emits committed receipts as they arrive. Add `--json` for one JSON
object per line. Refeeding the same fixture shows the existing session
without repeating receipts. Exit 7 belongs to the simulated command.
See [input and recovery limits](docs/observations.md#codex-cli-input).
This is an explicit stdin reader. It never starts an agent or installs a hook.

## Watch a synthetic Claude Code stream

From the same approved disposable checkout, use the explicit Claude client.

```sh
"$LORE_ROOT/bin/lore" watch --stdin --client claude-code --details < "$LORE_ROOT/internal/cli/testdata/claude.events"
read -r SESSION
"$LORE_ROOT/bin/lore" session "$SESSION" --client claude-code --json
```

Open **Tool calls** and expand **Tool coverage**. The example includes
parallel reads, a nested read, hook activity, an MCP lookup and a denied
write. A missing observation stays distinct from a measured zero.
See the [supported Claude messages](docs/observations.md#claude-code-input).

## Review drafts and recall lessons

Run `lore draft list` in an approved disposable checkout. Add `--all`
to see unfinished checks. `lore draft show --id GROUP` explains which
cases count. Two independent recoveries can produce one pending draft.
An operator can also submit a decision or correction. A dispute blocks
the draft. Nothing is approved automatically.

Approve a specific version, then search for up to three matching lessons
in that checkout. Inspect delivery and independently checked results on
later tasks with `lore lesson status --id VERSION`. See the
[review and recall guide](docs/review.md) for the full CLI workflow.

Start `lore mcp serve` from the same approved root for [read-only MCP
access](docs/mcp.md). Clients can search, read a version or request matching
lessons for a task. Only the operator can change what is approved.

See [independent checks and drafts](docs/observations.md#independent-checks-and-drafts)
for the exact-file workflow, supported inputs and retention limits.

## Browse sessions and events

Run `./bin/lore ui --demo` for the synthetic examples, or `lore ui` at
the approved checkout root for recent Codex CLI and Claude Code observations. Open the
private loopback link printed in the terminal. Keep the link private.
Ctrl+C closes the server. No client launches automatically.

Start in **Sessions** to inspect one trace in receipt order. **Events**
combines recent receipts, newest first. Select a row to see its client,
original call and results. Follow **Call history** for a late exit or
check and **Event record** for the normalized observation. Escape closes
the topmost detail view. The demo includes synthetic Desktop examples.

In Session Details, **Events** shows every receipt. **Tool calls** lists
each original call once, with its response, process exit and effect check.
Open a row to follow the related events across turns. Use **View input**
or **View output** to expand available tool text. In the event drawer,
follow a recorded response, exit or check to its exact observation.
For a checked Claude Code write, **Review evidence** opens its case.

**Review** lists pending drafts first. Inspect the cases and any objections.
Only this tab accepts a [lesson decision](docs/review.md#review-in-the-local-app).
Anyone with the private launch link can read data and submit decisions
for that checkout. The demo has no decision controls.

Text capture is off by default. In an approved checkout, use
`lore watch --stdin --details` only for input you are willing to keep
locally. The [optional details](docs/observations.md#optional-details) can
include a request, reply, command and output. Filters miss some sensitive
values. The local browser can read retained text. The CLI receipt stream
does not echo it. Existing sessions are never backfilled.

The Go binary embeds the React app. Run `./scripts/build-web` before a
standalone Go build and after frontend changes. Verification does this
automatically. The first build needs npm and Go dependency access.
See [frontend development](web/README.md).

## Check tooling health

Run `lore health` for a single report. `lore health --watch` checks again
one minute after each refresh until you press Ctrl+C. Add `--json` for
a versioned report or one JSON object per refresh in watch mode.
No project approval or model credentials are needed.

The command reads coding-related components from the [OpenAI summary](https://status.openai.com/api/v2/summary.json)
and [Claude summary](https://status.claude.com/api/v2/summary.json). The
[xAI incident feed](https://status.x.ai/feed.xml) covers the entire provider.
“No active incident reported” cannot confirm the availability of a
particular model, account or region. Status pages may lag an incident.

Each provider reports its check time in UTC and a freshness state.
A current report can still contain an unknown component. After a failed
refresh, stale data carries the previous observation time. If no result
was available, the source remains unavailable. An outage in a valid
report and an unsuccessful status check are separate outcomes. Both
are data in a successful CLI report.

These explicit reads contact only the public status endpoints above.
They never send project or session data or execute prompts. The cache
lives in memory for this command only. Built-in checks use offline fixtures.

Open **Health** in the browser to check the same public feeds. It only
polls while the tab is visible. Expand a provider to see its components
and a link to the source. Health always uses public feeds, even when
the session examples are synthetic. Sessions, Events and Review work offline.

## Navigation

- [Repository delivery and hooks](docs/delivery.md)
- [Project overview](wiki/topics/overview.md)

- [Architecture and data lifecycle](docs/lifecycle.md)
- [Observation contract](docs/observations.md)
- [PR roadmap](docs/roadmap.md)
- [Project wiki](wiki/INDEX.md)
- [Contributor guide](AGENTS.md)
