# Compare one approved lesson privately

Before **any real assignment**, qualify capture, first-request delivery,
handoffs and independent isolation on the same candidate. Obtain separate
study authorization. Use the [fixed decision rule](standalone.md#freeze-the-comparison-before-assignment).
For offline rehearsal run the [synthetic tests](../internal/cli/pilot_test.go).
The commands below never launch a client, open a registry or change a grant.

Keep the records outside the checkout in private operator storage. Use one
v1 JSON document on stdin and one result on stdout. Each input is limited
to 2 MiB. Rejects exit 2 with no result. Local I/O failures exit 1. Use new
files and retain prior comparisons. Never send a schedule, arm, exposure
record, profile, transcript or file content to a scorer.

## 1. Freeze before dispatch

Run once for an approved study. Set a restrictive umask and refuse to
overwrite files. These names refer to files in a new private directory.

```sh
umask 077
set -C
lore pilot freeze --stdin --json < study.json > frozen.json
lore pilot tickets --stdin --json < frozen.json > tickets.json
```

Supply the following fields in study.json. Digests are nonzero lowercase
SHA-256 hex. Use canonical encodings of the same inputs for repeat checks.

| Field | Meaning |
| --- | --- |
| v | 1 |
| candidate | Full 40-character lowercase Git commit ID |
| policy | Digest covering one family, exact approved text, isolation, scope, detectors, budgets and predeclared failure rules |
| lesson, lesson_version | Positive local lesson alias and version from 1 through 64 |
| receivers | One object each for codex-cli, codex-desktop and claude-code |
| Each receiver | client, build digest and fixtures, an ordered array of ten distinct digests of task, failing base, prerequisites and answer key |

The private output contains v, pin and schedule. Archive the **pin separately**
in an independent, immutable registration before any work. For each reload,
check it against that registration. A self-supplied digest alone cannot
authenticate a schedule. The CLI checks the digest of the typed schedule
and validates its contents. Reordering pairs, substituting a fixture or
changing an assignment invalidates the original pin.

Run slots in their frozen order. Each pair shares a fixture and randomly
orders on and off. Each slot names client, manifest, fixture, ticket and
arm. Retain the manifest for the independent auditor. Give each isolated
worker only its task and the configured channel. Keep assignment private.
The tickets command returns only v and the random tickets sorted by value,
independent of assignment order. Use this order for blind scoring.

## 2. Score one opaque ticket

Run `lore pilot score --stdin --json` in the separate scoring environment
for each available record. Supply only v, ticket, trace, writes and check.
Keep scoring inaccessible to the dispatcher until scores are sealed.
A trusted observer supplies the normalized write evidence and applies
the frozen detector. The CLI cannot establish the observer's independence.

- For trace `complete`, writes is an array of up to 10,000 attempts. Each
  has input and edit digests and detector `same_error` or `clear`. Within
  each ticket use opaque, ticket-specific digests. Bind input to target
  and pre-write state, and edit to the normalized operation. A recurrence
  means at least one attempt reproduced the original error. Each subsequent
  identical input and edit counts as a redundant write. Conflicting
  detector labels for the same operation are invalid.
- For trace `missing`, supply an empty writes array. Zero placeholder counts
  on this mark do not enter the paired trace denominators.
- For check use `complete` for a verified successful change, `failed_change`
  for a verified change that failed, `unchanged` for a verified absence of
  change, or `unknown`. Check independently of the trace. No self-report
  or successful tool response proves completion. A complete trace with zero
  write attempts permits only `unchanged` or `unknown`. If the trace is
  genuinely missing, use `missing` and keep the independent check result,
  including a verified change.

Save the emitted mark unchanged. Keep a missing ticket assigned. Never
substitute an empty successful trace for absent evidence.

## 3. Audit after scoring

Run `lore pilot compare --stdin --json` with v, frozen (the original freeze
result checked against the archived pin), scores (an array of marks) and
audits (an array of independent witness records). Empty arrays are valid.
Each audit contains all the following fields.

- ticket, manifest and fixture identify the actual observed scope. Never
  copy expected values into a gap. Omit an unavailable audit.
- isolation is `verified`, `unknown` or `contaminated`. This covers client
  identity, a fresh profile and an equivalent base without other help.
- lesson and lesson_version identify the assigned version even on an
  observed miss. Supply zero for both on a clean control. Report any
  unexpected lesson or exposure on a control.
- exposure is `unknown`, `miss`, `retrieved` or `delivered`. The last
  requires independent first-request proof. Application is recorded in
  application as `matched`, `different` or `unknown`. A known application
  requires delivery. If the score's check is `unchanged` or its complete
  trace has no write attempts, record `unknown` when application cannot be
  established and preserve any conflicting evidence, since a known
  application in either case causes `compare` to reject the input.
  Delivery does not prove use.

Only the operator joins by ticket. Duplicate, foreign and contradictory
records are rejected. Omissions remain assigned with the affected metrics
excluded. The private result shows the pin and separate results for each
client, with counts and denominators, wins, losses, ties and exclusions.
A zero denominator yields a null total. Exclusions may overlap.
No verdict activates delivery or establishes eligibility on a later build.

To roll back, stop the workflow. No database migration or settings change
is involved. Preserve the private registration, evidence and reports under
the study's retention agreement. Never rerandomize a prior comparison.
