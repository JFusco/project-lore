# Verify a supervised repair

The operator integration is a local Go API in `internal/repair`. It is off by default. Use a disposable checkout with synthetic input, a trusted launcher and a separate writer. An ordinary terminal, imported session, callback or Desktop window cannot supply these guarantees. No CLI, browser or MCP command can submit a production receipt. The [manual Claude comparison](observations.md#independent-checks-and-drafts) remains available separately.

## Check a later edit locally

On macOS or Linux, use a trusted installation of Codex CLI or Claude Code with Git and
`/usr/bin/curl`. Meet the [temporary profile prerequisites](first-prompt.md#check-an-installed-cli-locally)
first. The operator needs a private temporary directory outside any project.
Use a host without managed hooks, external provider overrides or untrusted
executables. There is no operating-system sandbox against a hostile client.

```sh
lore learn --local --client codex-cli --json
lore learn --local --client claude-code --json
```

Choose one client per exercise. The command creates disposable bases, runs the
fixed checks and launches isolated client processes for this exercise only.
It uses a fresh registry and a new profile for each turn. A local script
supplies the tool requests. No account, API key or existing checkout is
needed. Standard repository tests substitute a synthetic child process.

1. The operator commits compact JSON arrays containing 1 and 2 on separate
   failing bases. Each Codex CLI process applies one patch to a private copy
   of `sample.json`. Each Claude Code process gets one read and one write.
   The operator compares the native stream with the file on disk, checks
   that the worker stopped, publishes the witnessed bytes against the
   original parent and rechecks that child once.
2. On a fresh third base, inspect the two verified recoveries and exact
   pending rule on stderr. Type the complete approval line shown there to
   approve version 1 for the new task. Any other answer or end of input
   stops the exercise. There is no saved approval or command-line shortcut.
3. The third input contains 3. The [connection](first-prompt.md#check-an-installed-cli-locally)
   inspects the original request before the first tool. Lore reserves the
   outcome for the same session and approved version, then releases its
   first tool. The script offers no shell or delegation step. A missing
   permission, mismatched result, second write, failed exit or remaining
   process group prevents success.
4. The operator verifies the committed edit once. A fresh fourth base lets
   it inspect the receipt without reopening any checked child. Success
   requires an exact match, a recovered layout and the same two independent
   sources. The exposed task cannot vote for its own lesson.

### Codex CLI evidence

The temporary profile requests write access only to `work/sample.json`,
disables shell tools and uses the bundled patch tool description with a
loopback provider. The command uses invocation-only hook trust for the
generated hooks. A client that lacks these capabilities cannot complete
the exercise. Never switch to a broader sandbox to make it pass.

The provider receives the actual first request. The third task must carry
one exact approved block in developer input. Lore pairs the patch with
its pre-tool and post-tool hooks by session, turn, call ID, target and
patch text. The next provider request must return the same input followed
by that call and its exact result. Both requests must carry the
[original root and turn](first-prompt.md#check-an-installed-cli-locally).
An incremental continuation omits part of the input and cannot satisfy
this local check. The native file-change item has its own
ID. Both halves of that item must agree on the update and absolute target.
A clean exit alone earns no credit. The controller also checks the final
bytes and verifies the resulting commit.

### Results and limits

A successful invocation writes one version 1 JSON result in `local_script`
mode or a short summary without `--json`. An unverified exercise exits 1
with no success result. Invalid arguments exit 2. Never repeat an uncertain
write. The command removes the temporary project and registry on normal
return. Stop using the command to roll back. No storage migration, global
hook or installation persists.

This proves the supervised path using a script that knows the intended edit.
Only a separate observation can show what a model chose. Use the
[comparison protocol](standalone.md) to measure whether a lesson helps.

## Before editing

1. Get independent approval for the checkout, client, original task, check, prerequisites and edit. [Enroll](enrollment.md) the approved base with capture enabled. Protect the operator account, Git metadata and registry from the worker. If any prerequisite is unavailable, stop before launch.
2. Select a `journal.RepairPlan` in the trusted controller. Use a stable opaque task key across attempts and client changes. Set the origin from witnessed task history. Only a fresh isolated root with no advice qualifies as `independent`. Use `handoff`, `exposed` or `unknown` for other work. Never derive identity, approval, origin or the check from an agent, a lesson or repository instructions.
3. Call `repair.Run` once with the checkout, plan and trusted launch and commit functions. Lore pins the committed failing blob and optional prerequisite before the launcher runs. The check cannot run arbitrary code. A passing baseline, unknown check or missing file stops here.

### Available checks

- **exact-v1** compares the committed bytes against an operator-selected UTF-8 value. Matching requires the same checkout, target, goal, expected content and optional prerequisite path and bytes. Supervised evidence stays separate from imported evidence.
- **json-layout-v1** checks a UTF-8 JSON document. The fixed inventory requires the original compact token sequence, canonical two-space indentation and exactly one final LF. Changing keys, order, spellings or values, or supplying invalid JSON, leaves the comparison inconclusive. An unchanged retry earns no credit. The limit is 64 KiB per snapshot and 32 nesting levels. Preflight checks that the formatted result fits, including its final newline. Leave the expected string empty. The comparison binds one target throughout. Different files may support the same rule within one checkout when the optional prerequisite path and contents match. Human labels cannot change this contract.

## Witness one edit

The launcher owns a fresh isolated worker and its descendants. Record the initial target digest before dispatch. Verify that the worker operated on a private copy of the selected regular file, no other file changed and every possible writer exited. Supply the absolute worker root, original SHA-256 digest, complete native output, final bytes and settlement evidence only in memory. The launcher must enforce bounds before returning the result. Use at most 4 MiB of native output with lines under 1 MiB. A process exit by itself cannot verify a repair.

- Codex CLI requires a matched start and completion for one native file update. A generic exec wrapper alone cannot identify an edit.
- Claude Code requires a single top-level write with its successful matching result. Only paired reads of that target may accompany it. Denials, gaps, delegated calls and ambiguous results cannot qualify.

The controller rechecks the starting bytes and current grant before handing the output to the exclusive writer. The writer owns the only authorized edit. Publish those exact bytes as a single-parent commit against the original base using a guarded ref update. Return SHA-256 of the decoded object ID obtained directly from the commit operation. Never infer that ID from HEAD. Keep all other work out of the commit.

The [one-time verification](enrollment.md#one-verification-after-a-repair) spends the read before inspecting the child. It checks the target against the witnessed bytes and repeats the selected check. A changed target still failing the check is a persistent failure. Drift or a lost receipt cannot establish recovery. Reconcile uncertain operations independently before any further work. No automatic retry is available. Obtain fresh authorization for every other access at the child, including review.

## Inspect the result

After fresh approval, open **Sessions** for the verification summary and follow **Review evidence**. The source link shows only case data. It cannot reopen an older session body. Review retains case references outside the recent window. The existing [review controls](review.md) also support CLI inspection.

Each successful change belongs to its first occurrence, keyed by the target and original failed bytes within the rule. Lore marks a repeat while the earlier recovery is known. A revert cannot earn another vote by outliving the original receipt. Lore matches distinct original tasks to distinct failing base revisions. Two independent recoveries produce one pending draft. Conflicting results stay visible. The suggestion describes the check and observed transitions without claiming causation. Explicit corrections and decisions stay separate.

The draft detail adds optional `producers` and `suggestion` fields and case-level `client`, `check` and `origin`. A supervised group and its lesson use `supervised` as the aggregate client. Inspect each case for the actual source. Approve or edit the exact suggestion, reject it, or leave it pending. No new version is recalled until a human approves it. An objection blocks the group. Suspend an approved version to stop recall.

## Verify and roll back

Run `./scripts/build-web` and `./scripts/go test -race -count=1 ./internal/repair ./internal/evidence ./internal/journal`. The [controller test](../internal/repair/controller_test.go) exercises both producer formats in temporary Git repositories without launching clients. A signed-in exercise requires separately authorized synthetic work and an isolated launcher. Compare the committed target independently after reapproval.

The additive `repair_checks` table in registry schema 3 holds local fingerprints, the rule type, origin and a flag for an earlier recovery of the same change. The existing proposal and case limits apply. Session expiration and deletion, lesson forgetting and checkout deletion remove dependent evidence. No receipt enters a recovery image. Stop the launcher to disable verification. Before downgrading, remove disposable enrollments and forget the affected disposable checkouts with the current binary. Older readers cannot interpret supervised proposals. Do not restore an older registry over current deletion records.
