# The first prompt

A lesson can help only if it reaches the receiver in time. A handoff offers
to continue an existing task. Seeing either in **Sessions → First prompt**
confers no permission to act. Ordinary launch, Desktop, background collection
and unattended continuation remain off.

## Try the isolated path

Run `./scripts/build-web` followed by
`./scripts/go test -race -count=1 ./internal/delivery ./internal/journal -run 'Test(Root|Match|First|Delivery|Receiver|Prompt|Envelope)'`.
The [launcher test](../internal/delivery/root_test.go) uses a temporary Git
checkout and a real registry with synthetic callbacks. The
[receiver tests](../internal/journal/receiver_test.go) start with reviewed
repairs, change versions and reopen the database. Neither launches a model.

The integration point is [delivery.Start](../internal/delivery/root.go) in
a trusted operator process. No new CLI command, installed hook or MCP tool
can assert origin or confirm a receipt.

1. Obtain separate consent for a disposable trial. Own an exclusive workspace
   and a dedicated, ordered callback channel for one isolated root. Disable
   delegation. Require the current [enrollment](enrollment.md) with capture
   and the relevant handoff or injection permission. Independently witness
   the original request, client and working directory. A callback cannot
   establish these facts. Do not start this path if attribution is missing.
2. At startup match the session, reserve its pending attempt and snapshot
   possible cross-client checkpoints. A resume cannot reserve another.
   Match a complete, locally registered request against fixed operator rules.
   Only the policy supplies the target, prerequisites and expected result.
   The first submit must match the launch request, session and client turn
   shape. Keep the comparison in memory. Do not store the prompt or its hash.
3. For example, “Resume repair validation” selects a goal and focus without
   specifying the sender or task. Recheck the unique current head and workspace.
   Several matches require an operator choice. More than 64 candidate
   checkpoints suppress automatic task selection. Drift takes priority over advice.
   A checkpoint can have only one receiver. A repeated offer cannot silently
   move to a new chat. Use the [explicit operator decision](handoff.md#offer-once)
   before continuation. Ignore premature callbacks before assigning a
   position or invalidating a checkpoint. Recheck stale progress on resume or compaction.
4. At the first matching submit, look up the exact rule and prerequisites
   locally. Compare approved committed inputs to the index and working files.
   Check the original failure still exists. Select up to three different
   current approved versions with eligible evidence. Skip suspended, ambiguous,
   conflicting or unsupported cases. Keep the target-specific exact rule
   separate from the [layout check](repairs.md).
5. Forward one synchronous hook response. Limit serialized context to the
   smaller of 1,152 bytes and the host allowance after wrappers. Require a
   verified conservative byte bound below 1,500 receiver tokens in total.
   Fall back to a short reference if whole advice cannot fit or the host
   could elevate it. Suppress even the reference when no safe bound exists.
   Free-form inline text is for controlled synthetic exercises only.
   See the restricted layout channel below for the fixed vocabulary.
6. Give startup and each hook at most two seconds each, with an earlier host
   deadline taking precedence. Allow a brief concurrent writer to finish
   within the remaining budget. Fence tool dispatch. Close the window on
   timeout, a lost channel, the first tool boundary or Stop. Forward errors
   as silence and discard late output. Never enqueue a retry. MCP startup
   plays no role here.

## Interpret a receipt

- **Selected only** means the lesson matched but its text was withheld.
- **Delivery attempted** means the renderer prepared context. A hook can
  return successfully even if the host drops its output.
- **First request confirmed** requires a separate trusted transport observer.
  Match the session and turn, a transient digest of the observed user
  input and one exact context block
  on request one before releasing an action. Only included versions receive
  exposure credit. A confirmed reference proves receipt of that reference
  alone. A later history copy, model reply or process exit cannot qualify.
  On the ordered channel, call `Root.Confirm` before forwarding the first
  `UserPromptSubmit` to capture, because any recorded turn or observation
  makes confirmation ineligible and a refused call is final for that launch.
  Before releasing a tool, the operator can reserve a
  [later outcome](standalone.md#inspect-one-later-task) for one eligible rule.
  Effectiveness remains a separate measurement.

| Surface | Evidence from temporary exercises | Remaining limit |
|---|---|---|
| Codex CLI 0.180.0 | Local provider observed one combined block in the developer role before the tool. A deliberately late submit produced no block. | Trust the launch separately. Ordinary hook input cannot prove root origin. Withhold inline advice. |
| Claude Code 2.1.358 | Local provider observed one wrapped block in user input before the tool. The late control produced no block. | Treat the host reminder as potentially privileged. The signed-in response cannot establish the first request. |
| Codex Desktop | No independently observed first request in this exercise. | Project trust, native attribution, the first request and late control still need separate qualification. A bundled CLI run cannot substitute. |

Both local transports also withheld unrelated advice. These observations
cover synthetic inputs and a local provider. They do not qualify live use
or establish benefit. See the [transport controls](transport.md).

## Storage and rollback

The additive `first_requests` and `prompt_lessons` tables extend the
existing registry. The optional `attempt.prompt` summary reports local
aliases, versions, selection, attempt and confirmation without lesson text.
The irreversible dispatch fingerprint prevents a second reservation for
the retained session. No model input, response or hook token is stored by
delivery. Conversation capture requires its own permissions.

Stop the isolated launcher to disable the path. Remove enrollment to
invalidate access. Forgetting a lesson removes its links. Session retirement
or checkout deletion removes the receipt and selections. They follow the
registry budget and age limits and cannot be reconstructed from an event
backup. Use the current version to forget test data before downgrading.
Older clients do not display these summaries or budget for them.

## Restrict delivery to an exact layout version

The [layout channel](../internal/delivery/layout.go) is an integration point
for an independently supervised operator. No ordinary client adapter
qualifies. The operator must witness a new human task and exclusive supplier,
hold all actions, inspect the actual first request and witness the writer.
A true field reports an external guarantee. It cannot establish one. Never
populate these fields from hook input, prompt content or a model response.

Set the launch's layout channel to one approved ID and revision, with
fixture mode off. Register one full phrase and one JSON layout condition.
Use a dedicated minimal startup object with the exact event name, checkout,
session and startup source. At submit use the event name, checkout, session,
prompt and client turn key. Unknown fields, partial event shapes, compact,
resume, fork, replay or delegation cannot supply this version.

Lore checks the failing target and prerequisite and matches the pinned
supervised approval to one of the two exact [layout transformations](../internal/journal/application.go).
No other wording can be sent on this channel. When the version changes or
the serialized advice cannot fit, send nothing. Never substitute a shorter
reference. The ordinary two-second deadline and any earlier host limit
still apply. Verify one copy independently with the ordered action gate
closed, then reserve the original receiver's action. Selection, confirmation
and reservation each check eligibility. Do not retry an uncertain write.
The channel does not combine a new task with a continuation.

New decisions reject default-ignorable characters, variation selectors and
the braille blank in addition to existing single-line restrictions. This
rule adapts Beacon's hidden-text checks under its [MIT license](../internal/journal/BEACON-LICENSE).
Existing records are not rewritten. Hidden advice is withheld from retrieval
and may still be suspended or forgotten. Replacement requires a fresh review.
No storage migration is necessary. Disable the channel before rollback.
Remove or replace affected earlier approvals before using a version without
the visibility guard.
