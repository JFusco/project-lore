---
topics: [handoff]
plans: [2026-12-30-keep-handoff-rechecks-within-the-hook-deadline-052e5956f3.md]
issue: 'https://github.com/jfusco/project-lore/issues/138'
issues: ['https://github.com/jfusco/project-lore/issues/138']
---

# Repeat handoff checks under contention

The [handoff](../topics/handoff.md) bridge checks current work again on
a repeated prompt, compaction or resume. Slow Git commands in series
exhausted the two-second window in a disposable exercise. Each sample
now gathers independent inventories together. Finish one sample before
starting the next. Reject partial output and preserve the original
fingerprint order. Silence on a repeat cannot establish that work
remained unchanged or that the operator chose Continue.
