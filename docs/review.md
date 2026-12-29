# Review and recall in one checkout

Work in an approved disposable Git checkout with synthetic data. Start
with a [pending draft](observations.md#independent-checks-and-drafts).
Lore never executes text from a draft or lesson.

## Review in the local app

Open the private link from `lore ui` and select **Review**. Pick a draft
or follow **Review evidence** from a file write. Compare the client, reason,
case outcomes and any objection. The case list distinguishes independent
recoveries, overlapping evidence and cases added since the latest version.
Select a linked session to inspect its trace, then **Back to review**.
Cases outside the recent session window retain their local references.

Reading a draft records no usage or decision. Leave it pending by navigating
away. To approve or replace a lesson, write the advice for this checkout.
To reject a pending draft, give a reason. Enter one non-sensitive line of
up to 480 UTF-8 bytes and confirm. A changed review requires a fresh look.
If the connection drops, check the current version before trying again.
Use the CLI for disputes, suspension and forgetting. The demo is read-only.

## Make a decision

Run `lore draft list`, then `lore draft show --id "$GROUP"`. Read the
summary, the reason, the latest decision if present, and each case.
The detail includes an opaque `review` token for the displayed evidence
and checkout revision. A collecting or disputed group has no token.
Use the token from the detail you reviewed as `REVIEW`.

```sh
printf '{"v":1,"review":"%s","advice":"Keep prices in cents until display."}\n' "$REVIEW" |
  lore draft approve --id "$GROUP" --stdin
```

For a [supervised repair](repairs.md), the approval editor starts with a suggestion. Only the human reviewer decides what to approve. To reject a pending group,
use `draft reject` with `reason` in place of `advice`. A stale decision
fails. Inspect the group again if a case, decision or checkout changed.
Retrying the identical decision after losing its receipt can return the
same version. Two conflicting decisions cannot both win.

Each decision returns a unique local lesson ID. Use that ID as
`VERSION` below. A replacement requires a fresh inspection and
`draft replace` with the new token and advice. It creates another ID,
up to 64 revisions per group. A replacement supersedes active advice.
Rejections and withdrawals retain their own status.

## Recall only active advice

```sh
printf '%s\n' '{"v":1,"query":"prices cents"}' | lore lesson search --stdin
lore lesson show --id "$VERSION"
lore lesson status --id "$VERSION"
```

Search matches all words against the topic and advice and returns up to
three current versions with their source group and client. It accepts
one to sixteen words. Punctuation separates words. Search normalizes
Unicode on both sides and keeps combining marks with their words. Results
retain the approved spelling. Operators such as
`OR` are literal words. Supply short, single-line, non-sensitive input
up to 480 bytes per text field. All commands support `--json`.

Search and direct reads require the current grant. Approving another
worktree of the same repository does not share its lessons. A new commit
requires approval of the new revision before reading retained lessons.

## Follow a later task

A plain search leaves no receipt. To measure a later task in this
checkout, use a fresh imported session on a different base commit.

1. Add `--session "$SESSION"` to the search to record retrieval of each
   returned version once for that session. A read alone leaves use and
   outcome unknown.
2. After delivering one version, run
   `lore lesson expose --id "$VERSION" --session "$SESSION"`. This
   records acknowledgment at the current event position. Repeat delivery
   preserves the first position. Lore does not deliver advice itself.
3. Import the extended session with the matching completed write. Start
   the same independent check on the failing base. Before finishing it,
   run `lore lesson link --id "$VERSION" --case "$CASE"`. A link records
   the operator's attribution. The check remains pending.
4. Finish the check on the separately approved direct child. Inspect
   `lesson status` for a verified recovery or persistent failure. Only
   these measured changes count as observed use. A verified change
   cannot establish why an agent chose it or whether advice caused it.

This comparison currently requires a Claude Code recovery case with the
same rule, target and prerequisites. A repeated task, an older write,
a different rule or a link after the outcome cannot establish use.
Unchanged or uncertain effects earn no credit. Explicit decisions and
corrections can record retrieval and delivery only.

## Withdraw or erase advice

- `lore lesson suspend --id "$VERSION"` withdraws active advice.
- A dispute blocks the group. A linked, independently checked persistent
  failure contradicts the active version. Both stop recall.
- Losing a reviewed source withdraws the version. See
  [retention and rollback](lifecycle.md#reviewed-versions-and-local-recall).
- `lore lesson forget --id "$VERSION" --confirm` requires the latest
  ID and deletes the group, all versions, cases and receipts. It leaves
  the imported sessions intact. Checkout deletion removes both.
