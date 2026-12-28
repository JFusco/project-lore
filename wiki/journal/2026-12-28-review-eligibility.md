---
topics: [independent-checks]
plans: [2026-12-28-resolve-ambiguous-evidence-before-review-0e9ec6e324.md]
issue: 'https://github.com/jfusco/project-lore/issues/34'
issues: ['https://github.com/jfusco/project-lore/issues/34']
---

# Count independent cases before reviewing advice

[Independent checks](../topics/independent-checks.md) now find the
largest set of recoveries with distinct tasks and distinct revision
pairs. A flexible task can contribute a different change to leave a
shared change for the only other task that needs it.

New writes retain a scoped digest of the checkout-relative target.
Equivalent path spellings can no longer hide a second matching write.
Historical cases with multiple writes and no binding are inconclusive
because the original paths were intentionally discarded. A disposable
upgrade preserved a verified single-write case and restored eligibility
only after another independent recovery. No advice was approved.
