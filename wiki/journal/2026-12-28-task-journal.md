---
topics: [recovery]
plans: [2026-12-28-preserve-one-task-across-interruptions-2f93a7eae3.md]
issue: 'https://github.com/jfusco/project-lore/issues/66'
issues: ['https://github.com/jfusco/project-lore/issues/66']
---

# Keep one task across interrupted turns

The [executed plan](../plans/2026-12-28-preserve-one-task-across-interruptions-2f93a7eae3.md)
extends [recovery](../topics/recovery.md) through durable dispatch and turn
records. A pending receiver has its own attempt before it records a tool.
A late exit still belongs to the sending call. Declining or reverting
preserves the original failure lineage.

Sessions pairs selected request and response fields under a separate local
permission. A conflict hides the affected pair. A missing response stays
unknown. No review supplies an independent success. Disposable tests cover
two writers, rollback, restoring an older import, late results, interrupted
turns and access loss. This step connects no client or history reader.
