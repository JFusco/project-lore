# Project Lore

A local evidence journal for coding agents. The CLI exercises interruption and recovery with synthetic inputs. An operator can approve a Git checkout explicitly. Live capture, advice and external delivery are disabled.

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

The demo records a write, a wait and an interruption, reopens SQLite and redelivers the stream. Follow T1/C2. Its process survived Stop. The next turn checks the effect. The simulated process exit arrives last. There is one write.

Doctor, demo and replay use owner-only temporary databases. Replay reads synthetic v1 records from stdin and prints a report only after the final record. Ctrl+C interrupts the local reader without sending instructions to an agent.

## Checkout commands

Run these only at the exact root of a disposable Git checkout with a commit. Help requires no registration.

| Command | Effect |
|---|---|
| `lore project approve` | Record a private grant for this checkout at its current HEAD. |
| `lore project status --json` | Check for a matching grant. A missing approval returns exit 1. |
| `lore project forget --confirm` | Revoke this checkout and delete its managed data across revisions. This is irreversible. |

All three accept `--json`. A new HEAD requires fresh approval. No command registers other worktrees or starts a service. Persistent session operations are internal APIs exercised with temporary fixtures. The replay CLI always stays ephemeral.

## Navigation

- [Repository delivery and hooks](docs/delivery.md)
- [Project overview](wiki/topics/overview.md)

- [Architecture and data lifecycle](docs/lifecycle.md)
- [Observation contract](docs/observations.md)
- [PR roadmap](docs/roadmap.md)
- [Project wiki](wiki/INDEX.md)
- [Contributor guide](AGENTS.md)
