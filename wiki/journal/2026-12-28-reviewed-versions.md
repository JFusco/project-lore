---
topics: [independent-checks]
plans: [2026-12-28-review-and-recall-local-lesson-versions-31a261d1d3.md]
issue: 'https://github.com/jfusco/project-lore/issues/34'
issues: ['https://github.com/jfusco/project-lore/issues/34']
---

# Approve advice and check its later use

[Independent checks](../topics/independent-checks.md) supply evidence
for review. The reviewer supplies the actual advice. An exact version
binds the decision to the checkout, revision and displayed cases.
A fresh search indexes only current advice in that checkout. It uses
the same Unicode word boundaries for the query and the temporary index,
preserving the exact spelling of the returned lesson.
Multiple writes to the same target remain ambiguous even when their
paths differ by case or canonical Unicode spelling. A missing binding
leaves competing writes inconclusive.

A later task can acknowledge delivery and link a matching write before
the check completes. The operator's link alone leaves use unknown.
An independently verified persistent failure withdraws the version.
Synthetic CLI runs covered both recovery and contradiction. No live
agent or automatic advice delivery was enabled.
