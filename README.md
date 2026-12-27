# Project Lore

A local evidence journal for coding agents. This first slice exercises event validation, interrupted work and restart recovery with synthetic observations. It does not monitor agents or create advice.

## Try it

Use Go 1.27.5 on macOS. The wrapper also detects a user-local toolchain in the project-lore cache. Go can fetch pinned dependencies on the first build.

```sh
./scripts/verify
./scripts/go build -trimpath -o bin/lore ./cmd/lore
./bin/lore doctor
./bin/lore demo
./bin/lore replay --json < cmd/lore/testdata/stop.events
```

The demo records a write, a wait and an interrupt, closes SQLite, then reopens it and redelivers the stream. Watch T1/C2. The tool responded, but the process was still running after Stop. The next turn checks the effect. The simulated process exit arrives last. There is no second write.

Every invocation uses a temporary owner-only database. On normal return the CLI removes it. No service, hook, remote or client configuration is required. Only use synthetic fixtures. No real project registration, production import or durable user history exists yet.

## Navigation

- [PR roadmap](docs/roadmap.md)
- [Observation contract and trust boundaries](docs/observations.md)
- [Project wiki](wiki/INDEX.md)
- [Contributor guide](AGENTS.md)
