---
topics: [recovery]
plans: [2026-12-30-preserve-tool-receipts-during-submission-races-ce08082917.md]
issue: 'https://github.com/jfusco/project-lore/issues/130'
issues: ['https://github.com/jfusco/project-lore/issues/130']
---

# Tool receipts during submission races

For [recovery](../topics/recovery.md), compare individual calls even when
the totals agree. In a disposable exercise a return for a different call
hid a missing start in the Desktop summary. The trace now identifies the
receipt and distinguishes a start received later from a still missing one.

A CLI tool can reach the recorder before its prompt. In capture-only mode
the recorder briefly releases the writer between checks for that exact
turn in the same authorized session. The prompt still has to arrive on
its own. Keep receiver restrictions, Desktop binding and deadlines intact.
No tool is run during reconciliation. Synthetic callbacks establish these
cases only. They cannot establish native host reliability.
