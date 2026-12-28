# Project Lore

A local evidence journal for coding agents. The CLI exercises interruption and recovery with synthetic inputs. An operator can approve a Git checkout explicitly. Always-on capture, advice and external delivery are disabled.

## Try it

Use Go 1.27.5, Git and Node 24.14 for local development. The wrapper also recognizes the pinned toolchain in the user cache. The first build can fetch dependencies.

```sh
./scripts/install-hooks
./scripts/verify
./scripts/go build -trimpath -o bin/lore ./cmd/lore
./bin/lore doctor
./bin/lore demo
./bin/lore replay --json < internal/cli/testdata/stop.events
./bin/lore project --help
```

The demo replays a synthetic Codex Desktop interruption. Follow T1/C2.

| Stage | Evidence |
|---|---|
| Stop | The wait was interrupted. The original process was last seen running. |
| Continue | After reopening SQLite, a check on turn 2 confirms the intended effect. The exit is still unknown. |
| Late exit | The original process exited with code 1. The check still stands. Only one write was recorded. |

Doctor, demo and replay use owner-only temporary databases. Replay reads synthetic v1 records from stdin and prints a report only after the final record. Ctrl+C interrupts the local reader without sending instructions to an agent.

## Checkout commands

Run these only at the exact root of a disposable Git checkout with a commit. Help requires no registration.

| Command | Effect |
|---|---|
| `lore project approve` | Record a private grant for this checkout at its current HEAD. |
| `lore project status --json` | Check for a matching grant. A missing approval returns exit 1. |
| `lore project forget --confirm` | Revoke this checkout and delete its managed data across revisions. This is irreversible. |

These three commands accept `--json`. A new HEAD requires fresh approval. No command registers other worktrees or starts a service. The replay CLI always stays ephemeral.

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

## Navigation

- [Repository delivery and hooks](docs/delivery.md)
- [Project overview](wiki/topics/overview.md)

- [Architecture and data lifecycle](docs/lifecycle.md)
- [Observation contract](docs/observations.md)
- [PR roadmap](docs/roadmap.md)
- [Project wiki](wiki/INDEX.md)
- [Contributor guide](AGENTS.md)
