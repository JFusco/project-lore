# Checkout identity and data lifecycle

## Ownership

| Package | Responsibility |
|---|---|
| cmd/lore | Signals, interruptible process input, exit status |
| internal/cli | Parse each command, translate errors, write human or JSON output |
| internal/mcp | Negotiate [stdio tools](mcp.md), bound requests and call the same eligible-only journal reads as the CLI |
| internal/capture | Validate disposable CLI callbacks and fresh review receipts, then select bounded display fields |
| internal/stream | Bound input, record loss and reconcile redelivery |
| internal/codex | Project Codex CLI exec JSON |
| internal/claude | Project Claude Code messages, nested tool uses and denials |
| internal/project | Inspect the physical Git checkout and read pinned Git artifacts |
| internal/evidence | Compare independent artifact checks and count distinct support for review |
| internal/event | Validate observations and identify permitted sources |
| internal/content | Bound and filter untrusted display values for optional local viewing |
| internal/journal | Enforce approvals, bind sessions, persist observations and proposals, expire and restore |
| internal/trace | Derive turns, calls and effects from validated entries without Git or SQLite |
| internal/webui | Serve embedded assets and present authorized journal snapshots over loopback |
| web/src | Render normalized data and own local navigation, display preferences and transient filters |
| internal/repocheck | Check the portable wiki for broken links |

Use a single executable with internal packages. Keep transport choices out of the underlying operations. [Go module layout](https://go.dev/doc/modules/layout), [package naming](https://go.dev/blog/package-names) and the [GitHub CLI entry point](https://github.com/cli/cli/blob/v2.74.0/cmd/gh/main.go) illustrate the conventions. Each leaf uses a fresh [FlagSet](https://pkg.go.dev/flag#FlagSet). A consumer can invoke the CLI runner with its own streams.

## Trust and scope

For a disposable checkout, [operator enrollment](enrollment.md) adds
generation checks to these manual grants. The only automatic exception at
a new revision is the preselected verification of a witnessed repair. All
other operations still require fresh approval.

- The operator approves the exact Git root and current committed HEAD. Dirty changes are outside this identity. An approval cannot verify an artifact's content.
- Hash the resolved path and filesystem identity of the common Git directory for the repository. Separately bind the physical root and per-worktree Git directory. Verify a linked worktree's reverse pointer as described in [Git worktree details](https://git-scm.com/docs/git-worktree#_details). A copied directory, nested path, unapproved worktree, invalid pointer or missing commit fails closed. Separate Git directories outside this layout are unsupported.
- Grant related worktrees the same private project alias only after individual approval. Assign random checkout and session aliases. Store digests for local identity and revision. Identifiers alone confer no access. Local permissions and control of the operating system account are trusted.
- Every managed operation inspects Git and matches the grant and session inside the database transaction. A revision change blocks access until approved. Existing sessions remain pinned to their original revision. Forget can still revoke the checkout at a different HEAD.
- Managed sessions support fixture replay v1, Codex CLI exec JSON v1 and Claude Code stream-json v1. The internal [task journal](observations.md#task-journal) also binds live v1 sessions to an enabled capture generation. Stream writes have producer-specific capabilities. Other clients, transports and versions are denied. The [disposable CLI pilot](enrollment.md#disposable-cli-pilot) installs no agent or profile. The standalone synthetic CLI uses a separate ephemeral journal that cannot address the registry.

## Expiration and forgetting

Store managed state in the user configuration directory under Project Lore, outside a Git checkout. On macOS this is under Library/Application Support. Require owner-only state directories and regular, single-link, owner-only database files.

Age is measured from session creation. Sweep at registry open and during managed access. There is no background worker. Expire a whole session at 30 days. On insertion, evict the oldest nonempty sessions until canonical observations, optional display values, model exchange bodies, lesson values and proposal text (summaries, reasons and objections) across the registry total at most 256 MiB. The bound excludes SQLite overhead, recovery copies and metadata. Whole-session eviction keeps retained streams contiguous. An evicted session cannot be resumed.

Forgetting deletes observations and their index entries, queued export references, managed snapshots and session metadata in one transaction. Checkout forgetting also removes its approval. Keep only a random deleted session ID to deny restoration. Search uses a temporary index. No export transport is enabled.

## Managed recovery

The private registry holds the approval, deletion ledger and expected digest. A separate recovery database holds a session image. A new observation or dispute invalidates the image. Restore requires a live grant, a matching session and a current digest. Revalidate event shape and sequence, then compare the restored content to the expected digest before commit. Opening a stale recovery file removes forgotten images. A recovery file alone cannot rebuild the registry.

The [schema 3 upgrade](enrollment.md) preserves imported sessions and
their eligible recovery images. Live attempts depend on parent, dispatch,
turn and conflict state that observation images cannot represent. They
reject backup, restore and export. Reopen the committed journal and read
existing effects before considering another action. Removing a session
deletes its exchanges and attempt. A surviving sibling keeps the task and
its original failure digests until the last associated session is removed.
A parent alias alone cannot restore a forgotten session.

Both files use SQLite rollback journals on disk for [atomic attached transactions](https://www.sqlite.org/lang_attach.html). Keep all related operations on the [same Go transaction](https://go.dev/doc/database/execute-transactions). This supports recovery of managed observation rows with intact authority. Restoring both files to an earlier system snapshot can also rewind deletion history. External copies, filesystem snapshots, secure media erasure and loss of the registry are outside this guarantee.

## Regression policy

Start with a concrete user-visible failure. Test the public runner with arguments, stdin, separate output streams and exit codes. Assert the relevant fields and privacy properties. Use the actual process for signal behavior. Reserve package-level fault injection for cases such as a crash mid-transaction or replay of an old database. Prefer temporary Git checkouts and SQLite over mocks. See [Go testing](https://pkg.go.dev/testing), [Go code review guidance](https://go.dev/wiki/CodeReviewComments#interfaces) and [GitHub CLI command tests](https://github.com/cli/cli/blob/v2.74.0/pkg/cmd/issue/list/list_test.go).

## Stream identity and rollback

The registry adds a private `stream_keys` table and a deletion trigger when
opened. Existing sessions need no backfill. A digest scoped to the checkout
alias, revision and producer identifies the input thread. Session-scoped
digests bind item identifiers to local call numbers. Claude Code also
scopes nested IDs by their parent and assigns separate agent and target
aliases. These numbers may skip as they share a sequence. No migration is
needed. Existing Codex fingerprints remain stable. The digests are
pseudonymous lookup keys, unsuitable for authentication. They stay in the
registry and share the session lifetime. They never enter the backup or CLI
output. Retention and forgetting delete them with the session.

The v1 observation schema also recognizes agent and unsupported tool
starts, optional agent aliases on starts, explicit permission denials
and reader errors. Older readers cannot interpret those kinds. Before downgrading,
forget the disposable checkout if its managed data can be discarded. If
preserving the data, use the newer reader to inspect it. Older clients
cannot address the new source. Never delete or rewind just one database.

## Sessions and Events

The UI binds an ephemeral IPv4 loopback port. It accepts only its own host,
checks the browser origin and requires a per-launch bearer key for all API requests.
The initial private URL carries the key in its fragment. The browser clears
the fragment and retains the key for this tab. Avoid sharing the URL or
terminal output. No browser data cache or external assets.

Only the approved checkout app accepts decisions. The Review tab reads
a compact queue and the selected group through the journal. Evidence
links use the exact session and write. A group may include cases from
earlier revisions, but only visible recent sessions link back to a trace.
The sole write route accepts a same-origin JSON POST to `/api/review`
with a draft ID header, exact evidence token and operator decision.
The CLI and UI share the same transactional eligibility and version checks.
No new storage or migration is needed. Reverting the UI leaves decisions
in the existing journal. Use the normal lesson or checkout deletion flow
to erase them.

The operator view refreshes every four seconds. Each fetch runs normal
journal access, including expiry and rechecking the physical checkout,
grant, revision, producer and deletion ledger. A failed refresh clears the
visible data and open drawer. Already rendered data may remain until a
refresh completes. The view requests up to 25 recent whole sessions
within a 16,384-observation budget. Filtering applies to that window.
Session detail uses receipt sequence. For ordering and Last received,
Sessions uses the latest observation's receipt time, or creation time
if there are no observations. A newly retained model exchange side or a change to a manual
Desktop check updates that time without advancing the observation cursor or extending
retention. Identical replays leave it unchanged. Creation time and session
ID break ties. The demo bypasses the registry entirely. No client installation.

The optional [display values](observations.md#optional-details) live in a
separate local SQLite table created on registry open. No observation rewrite
or historical backfill is needed. A fresh receipt and its filtered value
commit together. Only an authorized recent-session read includes these
values. They count toward the retention limit and are deleted with the
session. They stay out of the recovery file and CLI output. Forget the
checkout before downgrading if the content must be erased. Older versions
ignore the extra table and cannot enforce its byte budget.

## Independent checks and local proposals

The registry adds checkout-scoped proposals, session evidence and a scoped
Claude task fingerprint. The v1 stream and observation formats stay intact.
The new tables are additive. Existing sessions have no invented task or
effect. Replaying a Claude header can establish its task fingerprint.
Older binaries cannot display proposals. Their session deletion also
fires the new cleanup triggers. Forget the checkout in this version before
downgrading to erase its checks and text. A recovery image contains no
proposals and cannot reinstate a deleted session.

Each check begins against a session on its approved base. Finishing after
a separate approval can compare only a direct, single-parent child of that
base in the same checkout. The comparison reads immutable Git blobs, never
uncommitted files. An approved checkout can inspect its retained proposals
and case aliases across revisions. The original session data stays pinned
to its own revision. A case expires with its session. Removing the last
case removes the proposal. See [review and recall](review.md) for versioned decisions.

### Write aliases and review eligibility

New imports retain session-scoped digests of the normalized Git path and
its canonically decomposed, case-folded form alongside the original replay
alias. The selected write must still match the Git spelling exactly. Only
ambiguity detection uses Unicode normalization and full case folding from
the already pinned `golang.org/x/text` module. If a target cannot be bound,
such as through a symlink below the checkout root, the registry records its
rejection at import. Prefix replay preserves that decision. A multiply
linked file cannot establish distinct targets in a session with competing
writes. The registry adds the binding table on open and removes its rows
with their sessions. It stores no paths or filesystem identifiers. Older
readers can still replay observations and read recovery images. Use this
version to inspect eligibility. A single write imported by an older version
can still be checked using its literal fingerprint. Multi-write cases with
missing bindings or an alias of the selected write are inconclusive.

## Reviewed versions and local recall

The registry adds review versions, source references and optional local
receipts. Existing proposals start unreviewed. No prior task is credited.
A review applies only to the draft and current checkout revision shown.
Advice is retained only while eligible. Its bytes count toward the registry
limit. A suspension, contradiction, rejection or replacement cannot supply
advice. A reviewed source expiring makes its version ineligible. Removal
of the final case removes the proposal and its history. An age eviction
can leave an opaque version alias and expiry time in that checkout for
another 30 days to explain a missing version.

The full-text index is built in memory for each query and discarded.
No review or receipt enters the recovery image. Forgetting a lesson
deletes the whole proposal, evidence links, versions and usage receipts.
Source sessions have their own deletion controls. Forgetting the checkout
also erases expiry markers. Older readers ignore review data and its
budget. Use this version to forget data before a downgrade.

## Desktop exercise retention

The managed version 3 registry adds `desktop_probes` on open. One row
per manual session stores four monotonic flags under the existing grant,
checkout, revision, task and session. The activity index also records a
changed check time. Neither paths nor native identifiers enter the row.
No event schema change or historical backfill is needed. The probe cannot
produce an event, export or recovery image. Expiry and project forget
delete the row with its session. Pausing or replacing a grant blocks reads.

To roll back, remove the disposable enrollment with
`lore enrollment remove --confirm`, run `lore project forget --confirm`
in that checkout and revert the implementation. Earlier version 3 readers
ignore this source and table. Older incompatible readers still refuse
version 3 registries.

## Handoff retention

[Handoff checkpoints](handoff.md) are private, generation-bound rows in
the main rollback journal. Access deletes expired snapshots and clears
their launch bindings, except for the data needed to authenticate and
deduplicate a stale warning to an accepted receiver. The binding can last
until that grant ends, at most 24 hours from enrollment. A warning requires
a newer authorized checkpoint even when work spans the original expiry.
The binding cannot restore progress or renew a decision.
Forgetting the source or receiver
removes that warning binding. Receiver attempts follow normal session
retention. The task pointer never falls back.
Deleting the last session removes the pointer. The attached recovery ledger
cannot restore a live session or a checkpoint.
