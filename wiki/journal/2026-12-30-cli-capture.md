---
topics: [tool-coverage]
plans: [2026-12-30-bound-project-cli-callback-work-52ceb48e13.md]
issue: 'https://github.com/jfusco/project-lore/issues/102'
issues: ['https://github.com/jfusco/project-lore/issues/102']
---
# Keep a racing prompt with its CLI session

A prompt could arrive before the journal knew the startup identity.
Issue 102 bounds the wait for that exact session and combines lookup,
permission checks and recording. A missing startup leaves no replacement
session. A successful process exit alone cannot confirm a stored reply.

The racing submission and writer contention tests in
`internal/journal/callback_ingress_test.go` cover the timing failures.
The recovery tests in `internal/capture/hook_test.go` keep a late tool
return on the original call. See [tool coverage](../topics/tool-coverage.md).
