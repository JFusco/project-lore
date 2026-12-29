# Seed an enrolled checkout

Start in **Sessions → Imported → Seed history from this checkout**. Choose a source, lookback and whether to keep filtered text. The browser shows the commands. Only a trusted operator in the project root can authorize a read, confirm an import or remove a batch. Nothing runs at startup. Use a disposable project, protected Git metadata and an operator registry outside the project.

## Choose the evidence

Use `lore seed scope --json` to identify a physical checkout and revision. It reads local Git identity and requires no enrollment. A trusted exporter must witness those keys at the time of the work. Do not stamp an unknown file with today's keys. Keep the original source private. Reject copied, mixed or uncertain evidence. A scope key is a digest, never permission or proof of authorship.

- For Codex CLI, Claude Code or another CLI, explicitly select one private version 1 JSON export. This is a projection by the trusted producer. Never pass a transcript, history directory, raw provider response or tool stream.
- For review-plan or review-implementation, explicitly select the original completed version 3 run directory in the local account's standard review store. Approve only a run whose physical checkout and revision the operator independently witnessed. The helper records the project path and base but cannot attest physical identity on its own. Lore checks the canonical run location, project, run ID, mode, base, original target, both recorded HEADs and individual dispatch identities. Runs whose original and current inventories do not both record the pinned base as HEAD are excluded. Launch time uses the private start receipt's modification time. Use intact original receipts only. The date and attribution depend on a trusted producer.
- A review requires content consent. Only the instruction excerpt and selected requirements from the actual dispatch, or the reference instruction alone, can be retained. The reply comes from the matching visible structured result. Lore never follows a packet reference, reads a Codex tool stream or infers a reply from process exit.
- Desktop history is unsupported. No account-wide discovery, client installation or enrollment in another project is involved.

## Export format

Use a regular private file and private parent directory outside the checkout. Use 0600 and 0700 respectively. No links. Replace the placeholders below with the original 64-character lowercase digest values. Supply only selected display fields. Omit both text fields in a metadata-only export.

```json
{
  "version": 1,
  "source": "codex-cli",
  "checkout": "CHECKOUT",
  "revision": "REVISION",
  "records": [{
    "checkout": "CHECKOUT",
    "revision": "REVISION",
    "client": "codex-cli",
    "session": "fixture-session",
    "turn": 1,
    "at": "2026-12-28T17:30:00Z",
    "prompt": "Count the sample rows.",
    "answer": "Four."
  }]
}
```

The source and client must agree. Allowed export clients are `codex-cli`, `claude-code` and `other-cli`. Use the original client session key and one-based native turn order. The session key remains private. Timestamps use RFC 3339. Optional `requested` and `observed` name the request and response models respectively. Unknown names stay unknown. Optional `input` defaults to `prompt` and also accepts `reference`, `partial` or `redacted`. Optional `output` defaults to `answer` and also accepts `structured`, `refusal`, `partial` or `redacted`. Missing text remains missing when enabled. Use visible text only. Masking is a last check and cannot detect every secret.

## Confirm or cancel

With the [enrollment](enrollment.md) enabled for capture and, separately, conversations when retaining text, authorize the exact historical scope. Substitute the original keys, an absolute file or run path and the returned batch number.

```sh
lore seed preview --authorize --source codex-cli --checkout CHECKOUT --revision REVISION --file PATH --days 7 --content
lore seed list
lore seed import --batch ID --file PATH --limit 1 --confirm
lore seed import --batch ID --file PATH --confirm
lore seed forget --batch ID --confirm
```

The default window is the preceding 30 days. Shorten it to any whole number of days from 1 through 30. Preview stores the decision parameters, counts, estimated source bytes and fingerprints without conversation text. Inspect counts in Sessions before confirming. Forget also cancels a preview. Each page of up to 64 rows commits its cursor with its data. Stop between pages or interrupt the process. Repeat the same import to resume. Changed export bytes or a changed review projection require a fresh preview. Forget the obsolete batch. A deleted batch cannot resume.

Search imported prompts and replies in Sessions. Turns in the same native session and source share a parent across revisions. Repeated records add no second copy. Different versions of one turn share a search result, with each attested revision and owning batch shown separately. Disagreeing revisions mark every version as disputed. A matching live session remains independently owned. Only a version attested at the checkout revision at import can link to a live session, and opening that link requires the session to be in the current window. A callback session link alone cannot establish which native turn was observed. Each batch owns only what it added. Forgetting removes those records even if another import previously skipped them.

## Storage and rollback

Exports are limited to 4 MiB, each record to 64 KiB and each display field to 4 KiB after filtering. Review inputs are bounded separately with a 16 MiB wire budget, 1 MiB per dispatch and 4 MiB per result. Each checkout has separate allowances of 64 jobs and 64 retained records per source. The registry limits imported records to 1,024 and their bodies to 16 MiB. Forget completed batches to free capacity.

Earlier development builds stored revision-specific parent and turn keys. Those rows remain readable and removable, and an exact repeat adds zero records. The old keys cannot be converted from the stored digests alone. To group older rows across revisions, forget the affected batches and preview and import their original selections again with current authorization.

Two additive tables and deletion triggers extend the version 3 registry. History never enters the recovery image, observation journal, automatic context, verification, learning or measurement paths. Search uses the current in-memory projection. Close the browser to clear local views. Pausing, removing or replacing the enrollment clears its import batches. The grant expires within 24 hours and retention also sweeps jobs at 30 days. For rollback, forget batches and remove the enrollment with the current binary first. External exports, copies and whole-system snapshots remain under operator control.
