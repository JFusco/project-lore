# Project Lore — agent working agreement

## Project scope

Build a private, local knowledge base for coding agents. Preserve evidence
across interruptions and surface guidance only when the evidence supports it.
Use [the roadmap](docs/roadmap.md) to identify the current review unit.
Planned capabilities do not grant permission to enable them.

**Public source, private data.** Use disposable checkouts and synthetic
input. Keep live capture, external data delivery, global hooks and automatic
learning off. Do not enroll Lore in The Office. Only the repository delivery
workflows in [the delivery guide](docs/delivery.md) are active.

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
| `internal/stream` | Bound client input and reconcile full-prefix replay |
| `internal/codex` | Project Codex CLI exec JSON messages |
| `internal/claude` | Project Claude Code stream-json messages and permission evidence |
| `internal/project` | Inspect physical Git checkout and revision identity |
| `internal/event` | Own the versioned observation contract and source capabilities |
| `internal/content` | Bound optional display text and mask sensitive values before storage |
| `internal/journal` | Authorize access and own SQLite, retention, deletion and recovery |
| `internal/evidence` | Compare independent artifact checks and count distinct support for review |
| `internal/trace` | Derive outcomes from entries without storage, Git or client calls |
| `internal/webui` | Serve the local read-only app and project the authorized trace |
| `web/src` | React and strict TypeScript grouped by domain, Tailwind 4 and Brain UI |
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

## Frontend

Follow [frontend development](web/README.md). Keep selection, drawer pages,
filters and transport in their owning domains. Use shared semantic tokens
and native utilities. Verify the actual compiled UI in light, dark, compact
and reduced-motion states. Run `./scripts/build-web` before direct Go builds
or tests in a clean checkout. Never commit generated assets or node_modules.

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

1. Start from current `main`. For GitHub delivery, reuse or create the scoped
   issue, check saved labels and use `codex/<issue>-<slug>`. Keep local
   experiments isolated. Install the repository hooks with
   `./scripts/install-hooks`. Never push directly to an existing main branch.
2. Inspect the complete diff against the intended base and the staged
   changes. Commit only intended files. Keep generated and runtime data out.
   Use the PR template with the closing issue reference and check the saved
   result. Verify Quality, Commit message lint and Wiki integrity on the head.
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

## Graphify repository workflow

Use the code map for orientation. Confirm behavior in source. GitHub alone
refreshes the map after maintained Go files change on main. Keep the four
code-only outputs and bot-owned updates separate from authored changes.
Respect `.graphifyignore`. Keep caches, local configuration, telemetry and
fixtures out of the map. Do not install Graphify agent hooks.

<!-- wiki-skill:start -->
## Context wiki

Use `wiki/` as this repository's durable record of executed plans, decisions, and substantive change history. Never bulk-load `wiki/`.

- For an exact current-code, file, symbol, or command question, inspect the named source or use targeted source `rg`; do not load history.
- For a direct single-topic history or rationale question, start at `wiki/INDEX.md` when it exists and open only the page it routes to.
- Only for a cross-page why, wiring, ownership, or impact question, run `node scripts/wiki/navigate.cjs --intent why --query "<terms>"` before opening wiki pages. Use `wiring` for ownership/dependencies and `impact` for change scope.
- Query with exact slugs, identifiers, symbols, or repository-qualified GitHub references. Never use a bare issue or PR number such as `#123`.
- When both endpoints are known, use exact `--from` and `--to` node IDs.
- Trust the router's deterministic weighted shortest route, which accounts for relationship cost, hubs, and page bytes. Open only its itinerary; never add candidates, neighbors, or adjacent pages.
- Read itinerary pages sequentially, never speculatively in parallel, and stop as soon as the answer is grounded.
- If resolution is ambiguous, rerun with one returned exact ID; never open every candidate.
- Never use `grep`, `find`, or recursive `rg` as initial wiki discovery. After a router miss, run at most one root-scoped exact search: `rg -n --fixed-strings "<exact term>" wiki/`. If it fails, inspect one known source path or ask one focused question; never widen the search.
- After executing a Claude, Codex, or Cursor plan, archive it and add the journal/topic updates in the same delivery per `wiki/MECHANICS.md`.
- Run `node scripts/wiki/discover-plans.cjs` to recover missed plans and `node scripts/wiki/check.cjs` before completion.
- The router builds relationships directly from Markdown under `wiki/`; never add code nodes.

This managed block was installed for Codex, Cursor, and Claude (via `@AGENTS.md` in `CLAUDE.md`).
<!-- wiki-skill:end -->
