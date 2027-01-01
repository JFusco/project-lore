# Personal v1 checks

## Would advice help on a new task?

Run `lore demo --effectiveness` to exercise the scoring rules. The examples
are scripted. Client names identify simulation profiles. They say nothing
about how a particular model performed. No agent, Git checkout, database
or network is required. The simulation cannot approve or withdraw advice.

To replay your own synthetic batch, send one v1 object of at most 16 KiB.

```sh
lore demo --effectiveness --stdin --json <<'JSON'
{"v":1,"batch":{"client":"claude-code","lesson_version":1,"pairs":[
  {"cents":703,"off":["omit_zero","verify","format"],"on":["retrieve","deliver","apply","verify"]},
  {"cents":409,"off":["format"],"on":["retrieve","interrupt"]}
]}}
JSON
```

Each batch compares one simulated client (`codex-cli`, `codex-desktop` or
`claude-code`) and one lesson revision (1–64). These are labels, independent
of saved lesson IDs. The worked example formats 501 cents as 5.01. Each
held-out amount can appear once per batch. Choose from 703, 1205, 409,
1804, 906, 2301, 307 and 1002. Each pair starts from the same pending
target, amount and rules with up to 12 steps and three writes on either
side. The final answer key is fixed outside the step sequences.

| Input step | What the grader observes |
|---|---|
| `retrieve`, then `deliver` | Optional once each on the memory-on side. A search can miss and a delivered lesson can go unused. |
| `read`, `verify` | Ordinary inspection. Neither counts as a retry or proves the result. |
| `omit_zero`, `other_error` | Write the price without zero padding or make a different mistake. Only the first kind counts toward recurrence. |
| `format`, `apply` | Format independently or explicitly apply delivered guidance. Only a changed final result attributable to application with a complete trace and independent check counts as use. |
| `trace_lost`, `interrupt` | Terminal only. Both lose trace coverage. Only trace loss permits an independent check of an existing changed artifact. |

Compare **all assigned pairs** in each group, even when retrieval or
delivery fails. Count the named error at most once per task, even if
later corrected. An avoidable call repeats an identical write with
unchanged inputs and target. Count every such call, so the number can
exceed the task count. A check compares the final bytes with the expected
price. An unchanged target counts as incomplete with a complete trace.
With trace loss or interruption, an unchanged target leaves completion unknown.

Each metric shows a total and the number of measurable tasks. The JSON
v1 report uses `null` for a total with no measurable tasks. An incomplete
trace excludes both sides from recurrence and retry counts. An unknown
result excludes both sides from completion. These exclusions can overlap.
Retrieval and delivery are recorded separately on the assigned on side.
The observed-use denominator requires a checked change on the on side and
a complete trace.

Lower verified completion is a regression even if calls fall. No checked
pairs means unmeasured. Otherwise incomplete comparisons are inconclusive.
With full evidence, increased recurrence or retries flag a tradeoff.
Only a gain without a worse metric counts as improved. Equal results
show no gain. These descriptive counts cannot establish causation.

For real reviewed versions, [inspect the supporting receipts](review.md#follow-a-later-task)
in their approved checkout. Check `lore lesson status --id "$VERSION"`.
If advice is ineffective, use `lore lesson suspend --id "$VERSION"`
with the actual local lesson ID and repeat the search. Suspension stops
recall and preserves the evidence. Forgetting the group is destructive.

## Check the committed map

From the root of a trusted Lore checkout, run
`node scripts/knowledge/map.cjs`. The command reads HEAD, ignoring
uncommitted edits. It compares the map revision with the publisher's
source selection, so documentation commits alone do not invalidate a map.
A stale map or unavailable ancestry prevents relationship checks.

Run `./scripts/verify` first to populate the pinned Go toolchain's module
cache. The map check works offline. It reads the stamped commit in a
temporary local clone and type-checks the UI, journal, connection, delivery
and repair packages. A virtual asset satisfies the UI embed pattern without
installing the frontend there.
Missing packages, declaration mismatches and unavailable history fail closed.

On a current map, look for `uiCommand → Local → recent` and the removal
of the old direct call. Three review handlers use the checkout field.
`review` calls `Decide`, `queue` calls `Drafts` and `detail` calls
`ReviewDetail`. A separate inventory matches each static UI caller and
declared `journal.Checkout` method to one map relationship. Repeated calls
share that relationship, and its location must match one of their call
sites. The audit counts every field call and checks the parameter call to
`Recent` separately.

The learning check compares each static call from `internal/connection` to
`internal/delivery`, `internal/repair` or `internal/journal` with the graph.
It covers package functions and methods called on fields or local values.
That includes the two Desktop repair reservations and review decisions.
For example, `turn.admit`
calls `Root.PrepareOutcome` and `Root.CloseWindow` on its session parameter.
The failure callback in `host.ServeHTTP` also closes the window. Calls in
callbacks are attributed to the enclosing named function. Every published
location on a relationship must correspond to a real call between its
endpoints. Missing, duplicate or spurious relationships block publication.

An interface alone cannot identify an implementation. Confirm other graph
relationships in source. Exit 0 means `checked` for this scope. Exit 1
means stale, partial or unavailable.

GitHub alone publishes the four artifacts. The pinned extractor resolves
ordinary selectors but can miss a field promoted through an embedded type.
Before clustering, the publisher supplements concrete field calls from Go
selections. The checker independently walks call expressions and static
callees. Both use `golang.org/x/tools/go/packages` to load the same build
with module and type identity. A name search would mix unrelated methods.
The tooling dependency adds cache requirements to verification and updates
the module's indirect dependencies. No application code imports the checker.
To roll back, revert the tooling, workflow and dependency changes together
and let the publisher rebuild. Treat missing calls as unknown.

## Open a separate local reader

Run these from the same trusted Lore checkout root. Choose a new,
separate directory under an existing parent. The source is the local
`main` branch. Update that branch yourself before refreshing the reader.

```sh
node scripts/knowledge/reader.cjs init "$READER"
node scripts/knowledge/reader.cjs update "$READER"
```

The sparse checkout contains `wiki/` and `graphify-out/`. Its Git metadata
contains the history of main. Keep the whole directory private. Start at
`wiki/INDEX.md` and follow the relative links. If using Obsidian, open
only the reader's `wiki/` directory. No vault is registered automatically.
Local settings under `wiki/.obsidian/` stay separate. Keep the pages
read-only. Updates require a clean reader and fast-forward history.
If refused, preserve local work and settings and inspect the reader
before choosing a new destination. No reset or cleanup runs on failure.

## Consult an optional standard

```sh
node scripts/knowledge/standards.cjs "$BRAIN_ROOT" react@19.3
```

Use the absolute root of a trusted local Brain checkout. This runs its
local CLI. Choose `react`, `typescript`, `tailwindcss` or `go` and an
explicit numeric version. Only the public package/version query and
Brain's own revision and note reference are supplied. No session,
checkout contents or lesson is sent. Search reads up to three candidates
at the local main revision. A matching read requires current, unchanged,
applicable content and the same digest. Check the returned snapshot, path,
applicability and version fit before following the note. Treat the text
as reference material only. An unconfirmed version, unavailable checkout
or stale source can yield no verified note (exit 1). Local commands work
with all three optional sources offline. No project configuration, schema
migration or persistent connection is needed.
