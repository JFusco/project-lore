---
topics: [code-map]
plans: [2026-12-31-map-the-learning-loop-163844b6dc.md]
issue: 'https://github.com/jfusco/project-lore/issues/150'
issues: ['https://github.com/jfusco/project-lore/issues/150']
---

# Trace outcome verification in the code map

The map missed the reservation of a learning outcome and two calls that
close the delivery window. All three calls use a receiver reached through
a field. The [code map](../topics/code-map.md) now resolves those fields
and independently checks the calls into delivery and repair. The test
module includes nested fields, a callback and an interface with the
same method name to distinguish an omission from an unsupported guess.
