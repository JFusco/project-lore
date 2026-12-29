---
topics: [seeding]
plans: [2026-12-29-seed-selected-project-history-84901bd6c1.md]
issue: 'https://github.com/jfusco/project-lore/issues/82'
issues: ['https://github.com/jfusco/project-lore/issues/82']
---

# Inspect selected history in Sessions

The [seeding plan](../plans/2026-12-29-seed-selected-project-history-84901bd6c1.md) adds an explicit preview and confirmation for each source. The operator decides whether to retain filtered conversation text. Sessions shows imported exchanges separately so historical advice never enters active work.

The storage checks in `internal/journal/seed_test.go` cover interrupted transactions, repeat imports, independent live sessions and removal. The source checks in `internal/capture/seed_test.go` exercise client boundaries and review dispatches. See [imported conversations](../topics/seeding.md) for the durable decision.
