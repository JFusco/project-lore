# Project Lore — agent working agreement

## Project scope

Build a private, local knowledge base for coding agents. Preserve evidence
across interruptions and surface guidance only when the evidence supports it.
Use [the roadmap](docs/roadmap.md) to identify the current review unit.
Planned capabilities do not grant permission to enable them.

**Public source, private data.** Use disposable checkouts and synthetic
input. Scoped capture and delivery code does not authorize live use. Keep
live capture, external data delivery, global hooks and automatic learning off.
Do not enroll Lore in The Office. Only the repository delivery workflows
in [the delivery guide](docs/delivery.md) are active.

## Before editing

1. Check the repository root, branch, base, working tree and staged changes.
   Preserve unrelated work and active sessions. Use a clean worktree if the
   existing checkout is busy.
2. State the requested behavior, the failure it prevents and how to observe
   the result. Read the owning source and the relevant contract. Keep one
   coherent change per branch. Avoid unrelated cleanup.
3. For interrupted work, inspect the current diff, running processes and last
   durable result before acting. Never replay an uncertain write blindly.

## Where changes belong

Use one module and the Go version in `go.mod`. Follow the [Go review
guide](https://go.dev/wiki/CodeReviewComments) and read the [data
lifecycle](docs/lifecycle.md) before changing stored data or approvals.

| Owner | Responsibility |
|---|---|
| `cmd/lore` | Startup, signals, interruptible input and final exit |
| `internal/cli` | Command grammar, help, rendering and exit codes |
| `internal/mcp` | Bound [stdio requests](docs/mcp.md) and expose only eligible journal reads |
| `internal/webui` | Loopback API, embedded assets and authorized views and review actions |
| `web/src` | Render authorized data and manage navigation and transient UI state |
| `internal/stream` | Bound client input and reconcile full-prefix replay |
| `internal/codex` | Project Codex exec messages into observations |
| `internal/claude` | Project Claude Code stream messages and permission evidence |
| `internal/capture` | Validate scoped callbacks and project review receipts |
| `internal/event` | Versioned observation contract and source capabilities |
| `internal/content` | Bound and mask optional display values before storage |
| `internal/project` | Inspect physical checkout identity and pinned Git artifacts |
| `internal/journal` | Authorize access and own SQLite, review, retention, deletion and recovery |
| `internal/trace` | Derive turns, calls and effects from events without I/O |
| `internal/evidence` | Compare independent artifact checks and count distinct support |
| `internal/delivery` | Gate guidance for a single isolated CLI launch |
| `internal/repair` | Bind one prepared repair to its independent check |
| `internal/connection` | Coordinate supervised client exercises and verify request order |
| `internal/evaluation` | Compare paired simulations without changing lessons |
| `internal/health` | Fetch public status without sending checkout or journal data |
| `internal/repocheck` | Check repository boundaries and portable wiki links |
| `scripts/` | Build, verification, delivery, knowledge maps and transport checks |

## Coding standards

- Find the owner above and trace one similar path before extending it.
  A new client translates its wire format into the shared event contract.
  Commands, MCP tools and UI actions share authorization. MCP stays read-only.
  Keep SQL in `internal/journal`. Keep trace derivation independent of storage,
  clients and Git. Define each eligibility or outcome rule once.
- Add durable state to `internal/journal` only when it must share a transaction
  with the protected operation. Derive other views from the source of truth
  instead of maintaining a second store. Keep network calls, process control
  and rendering outside that transaction. Cover upgrades and deletion.
- Give each file one job. Extract a second responsibility at the smallest
  useful boundary. Create a package for a distinct responsibility with a
  clear dependency direction and update the table in the same change.
  Avoid catch-all packages, speculative layers and unrelated moves.
- Prefer concrete types and explicit inputs. Define small interfaces where
  consumed. Pass context first for cancellable work. Bound input, stop
  goroutines and close resources. Preserve error causes for classification,
  render safe errors at the boundary and reserve `os.Exit` for the executable.
- Prefer the standard library. Explain a new dependency's purpose,
  alternatives and offline impact. Keep `go.mod` and `go.sum` in sync.
- Fix the cause of a regression. Avoid dead paths and exceptions for one
  ticket, checkout or client. Record any necessary compromise, its impact,
  reason and concrete removal condition in the handoff.

Keep shared rules here. Root `CLAUDE.md` imports this file with
`@AGENTS.md`. Add directory instructions only for a distinct, recurring
workflow. Link them here for root starts and keep only the local differences
there. Use a sibling `CLAUDE.md` import when Claude needs those local rules.

## Frontend

Follow [frontend development](web/README.md) for React, strict TypeScript
and Tailwind. Keep selection, drawer pages,
filters and transport in their owning domains. Use shared semantic tokens
and native utilities. Verify the actual compiled UI in light and dark schemes,
compact layouts, forced colors and reduced motion. Run `./scripts/build-web` before
direct Go builds or tests in a clean checkout. Put browser logic tests in
`web/tests/*.test.mjs`. Never commit generated assets or node_modules.

## CLI and compatibility

- Keep the entry point thin. Give each leaf a fresh `flag.FlagSet` and pass
  streams explicitly. Validate arguments before side effects. Help must work
  without a grant or database. Require explicit confirmation for deletion.
- Keep results on stdout and diagnostics on stderr. For finite `--json`
  commands emit one versioned result after validation. Reject invalid input
  without partial output, reflected values, paths or raw provider errors.
- Preserve exit 0 for success, 1 for local or access failure and 2 for invalid
  arguments or fixtures. An observed tool exit is data inside the report.
- Treat flags, JSON, MCP tool schemas, the [event schema](internal/event/v1.schema.json)
  and persisted data as contracts. Explain compatibility, migration, rollback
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

Follow [repository delivery](docs/delivery.md). Start from current `main`,
verify the issue and saved labels, use `codex/<issue>-<slug>` and install
`./scripts/install-hooks`. Keep experiments local. Inspect the entire diff
and staged changes. Commit only intended files. Never push directly to an
existing main branch.

Use the PR template. Check the saved body and closing reference. Resolve
findings with evidence and recheck fixes. Record the reviewed revision, checks,
remaining risks and rollback. A later fix cannot change an earlier verdict.
Merge only with authorization and passing Quality, Commit message lint
and Wiki integrity on the exact head. Verify the merged head before
removing an owned, merged branch or clean temporary worktree. Preserve
dirty, advanced and unrelated work.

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
