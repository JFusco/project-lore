# Project Lore — agent working agreement

## Project scope

Build a private, local knowledge base for coding agents. Preserve evidence
across interruptions and surface guidance only when the evidence supports it.
Use [the roadmap](docs/roadmap.md) to identify the current review unit.
Planned capabilities do not grant permission to enable them.

**Local development only.** Use disposable checkouts and synthetic input.
Keep real sessions, providers, global hooks, background watchers, external
delivery and automatic learning off. Do not configure a remote, publish,
register a real checkout or enroll this project in The Office. A future
integration requires separate authorization.

## Before editing

1. Check the repository root, branch, base, working tree and staged changes.
   Preserve unrelated work and active sessions. Use a clean worktree if the
   existing checkout is busy.
2. State the requested behavior, the failure it prevents and how to observe
   the result. Read the owning source and the relevant contract. Keep one
   coherent change per branch. Avoid unrelated cleanup.
3. For interrupted work, inspect the current diff, running processes and last
   durable result before acting. Never replay an uncertain write blindly.

## Go architecture and file standards

Use one module and the Go version in `go.mod`. Follow [Go module layout](https://go.dev/doc/modules/layout),
[package naming](https://go.dev/blog/package-names) and [Go review guidance](https://go.dev/wiki/CodeReviewComments).
See [ownership and lifecycle](docs/lifecycle.md) for the data flow.

| Owner | Responsibility |
|---|---|
| `cmd/lore` | Process startup, signals, interruptible stdin and final exit |
| `internal/cli` | Command grammar, help, stream handling, rendering and exit codes |
| `internal/project` | Inspect physical Git checkout and revision identity |
| `internal/event` | Own the versioned observation contract and source capabilities |
| `internal/journal` | Authorize access and own SQLite, retention, deletion and recovery |
| `internal/trace` | Derive outcomes from entries without storage, Git or client calls |
| `internal/repocheck` | Repository and portable wiki integrity |

- Organize by domain. Give each file one responsibility. When a file grows a
  second job, extract that job behind a narrow API. Keep related code together.
  Avoid catch-all packages such as `utils`, `common`, `services` and `types`.
- Keep dependencies directed inward. Future CLI, MCP and UI callers must use
  the same authorization and evidence rules. No transport may query SQLite
  directly, infer a grant or implement its own success rules.
- Prefer concrete types, useful zero values and explicit inputs. Define small
  interfaces at the consumer only when needed. Pass `context.Context` first
  for cancellable work. Bound input, stop goroutines and close resources.
- Return errors to the caller. Preserve meaningful causes for classification
  with `errors.Is` or `errors.As`. Render safe errors at the boundary. Reserve
  `os.Exit` for the executable after cleanup.
- Use the standard library where it fits. Explain a new dependency's purpose,
  alternatives and impact on the offline build. Keep `go.mod` and `go.sum` in
  sync. Avoid speculative abstraction, copied business rules, dead paths and
  special cases for one ticket, checkout or client.
- Fix the cause of a regression. If a necessary compromise remains, record
  its impact, the reason and a concrete removal condition in the handoff.

## CLI and compatibility

- Keep the entry point thin. Give each leaf a fresh `flag.FlagSet` and pass
  streams explicitly. Validate arguments before side effects. Help must work
  without a grant or database. Require explicit confirmation for deletion.
- Keep results on stdout and diagnostics on stderr. For finite `--json`
  commands emit one versioned result after validation. Reject invalid input
  without partial output, reflected values, paths or raw provider errors.
- Preserve exit 0 for success, 1 for local or access failure and 2 for invalid
  arguments or fixtures. An observed tool exit is data inside the report.
- Treat flags, JSON, the [event schema](internal/event/v1.schema.json) and
  persisted data as contracts. Explain compatibility, migration, rollback
  and deletion effects before changing them. Refuse unknown versions.
  Keep [observation semantics](docs/observations.md) and the wiki current.

## Privacy, evidence and recovery

- Never commit or log raw sessions, prompts, commands, tool arguments or
  output, native IDs, customer details, credentials, private paths, database
  files or operator settings. Validate and minimize before persistence.
- Resolve approval from trusted checkout identity and revision. Bind each
  managed read and write to its project, checkout, client, source and session.
  Reject unknown or copied checkouts and caller-supplied scope overrides.
- Keep authorization, mutation and cursor updates in the same transaction.
  Use the transaction handle throughout. Preserve conflicts and receipt order.
  Revalidate restored data against the current grant and deletion ledger.
  Include indexes, queued exports and recovery images in deletion work.
- Keep turn state, tool response, process exit and verified effect separate.
  Stop can leave a process alive. Stream loss cannot establish cancellation.
  Preserve unknowns, match late results by identity and count retries once
  only when they are proven redeliveries of the same observation.
- Never restart, kill, retry or award lesson credit because a result is
  missing. Check the intended target independently. Preserve contradictory
  evidence. See [recovery examples](wiki/topics/recovery.md).

## Development and verification

Test behavior that could break for a user. Choose the smallest check that
would fail for that regression. No test quota or one-test-per-file rule.

- Prefer arguments, stdin, stdout, stderr, exit status and durable results
  after reopening. Assert meaningful fields and absence of disclosure.
  Avoid snapshots of incidental wording and assertions about private calls.
- Exercise signals at the process boundary. Use real, disposable Git repos
  and SQLite stores. Reserve fault injection for hard-to-reach risks such as
  interrupted transactions, concurrent delivery or an old backup.
- Put Go tests beside the owning package and synthetic fixtures in
  `testdata/`. Keep user configuration and live client data out of tests.
- Run focused checks while editing, then `./scripts/verify` on the final
  change. It verifies modules, formatting, vet, tests, wiki links, Git
  hygiene and the compiled CLI. Run `./scripts/go test -race -count=1 ./...`
  for concurrency, cancellation or persistence changes. With dependencies
  cached, repeat verification in a clean checkout with `GOPROXY=off`.
- Inspect staged content for sensitive material. Filename checks cannot
  detect secrets inside otherwise valid files. Never bypass failed checks.
  Report exactly what ran, what failed and what remains untested.

## Commit message standard

Use an imperative Conventional Commit such as `fix(trace): keep disputed exits unknown`.
Use a lowercase scope, a subject of at most 50 characters and body lines of
at most 72 characters. Explain non-obvious tradeoffs. Flag breaking changes.

## Git delivery flow

1. Start from current local `main`. Use `codex/<short-slug>` or an assigned
   branch. Keep the local review unit tied to one roadmap objective.
2. Inspect the complete diff against the intended base and the staged
   changes. Commit only intended files. Keep generated and runtime data out.
3. Resolve findings with source and behavioral evidence. Record the reviewed
   revision, checks, follow-up changes, remaining risks and rollback path.
   A later fix does not change an earlier review verdict.
4. Merge only with authorization and passing checks on the exact revision.
   Verify the merged head before deleting the owned, merged branch or clean
   temporary worktree. Preserve dirty, advanced and unrelated work.

**Future Office assignments only.** Enrollment is inactive. If explicitly
enabled later, honor the assigned scope, prerequisites, holds and ownership.
A writer commits only to its assigned candidate. The harness owns publication,
board transitions, review routing, merge and closeout. No competing delivery
path. A board assignment never grants capture or data access.

## Context wiki and Graphify

Inspect source for current behavior. For rationale, start at the
[wiki index](wiki/INDEX.md) and follow only relevant links. Keep executed
plans in `wiki/plans/archive/`, update the journal and affected topics in the
same change, and maintain reciprocal relative links. Use the local Go wiki
check in `./scripts/verify`. Keep the wiki portable for a separate reader.

Graphify is a derived code map. Respect `.graphifyignore` and exclude fixtures,
logs, private state and generated output. No local rebuild hooks, publishing,
reader configuration or editor state in Git. Keep future automation separate
from authored documentation.
