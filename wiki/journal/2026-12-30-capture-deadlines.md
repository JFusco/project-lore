---
topics: [recovery]
plans: [2026-12-30-bound-capture-lock-waits-d7316bf8b4.md]
issue: 'https://github.com/jfusco/project-lore/issues/134'
issues: ['https://github.com/jfusco/project-lore/issues/134']
---

# Capture lock deadlines

A synthetic pause during a lock wait pushed a callback past the host
limit. Another exercise released a reader after cancellation and the
old commit still succeeded. Both affect [recovery](../topics/recovery.md).

Use elapsed time across startup and commit. Retry only a known lock
conflict. For a short write, wait for both files before changing either.
This avoids a costly rollback if a reader is still active. Never repeat
a commit. Check the durable result after reopening. These controls cannot
establish how often a native host pauses or omits a callback.
