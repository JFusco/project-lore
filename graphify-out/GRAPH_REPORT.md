# Graph Report - project-lore  (2026-12-27)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 124 nodes · 369 edges · 11 communities (5 shown, 6 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 47 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ef20d08e`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Community 0
- Community 1
- Community 2
- Community 3
- Community 4
- Community 9
- Community 10

## God Nodes (most connected - your core abstractions)
1. `Session` - 15 edges
2. `Registry` - 12 edges
3. `readEntries()` - 12 edges
4. `Journal` - 11 edges
5. `Checkout` - 10 edges
6. `Scope` - 9 edges
7. `run()` - 9 edges
8. `Inspect()` - 9 edges
9. `exercise()` - 8 edges
10. `OpenRegistry()` - 8 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `Build()` --references--> `Entry`  [EXTRACTED]
  internal/trace/trace.go → internal/event/event.go
- `ingest()` --references--> `Scope`  [EXTRACTED]
  internal/cli/replay.go → internal/event/event.go
- `Session` --references--> `Source`  [EXTRACTED]
  internal/journal/session.go → internal/event/source.go
- `Session` --references--> `Checkout`  [EXTRACTED]
  internal/journal/session.go → internal/journal/registry.go

## Import Cycles
- None detected.

## Communities (11 total, 6 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.21
Nodes (10): Event, Decode(), Entry, Scope, digest(), appendObservation(), args(), readEntries() (+2 more)

### Community 1 - "Community 1"
Cohesion: 0.20
Nodes (15): report, main(), display(), printTrace(), projectCommand(), exercise(), ingest(), help() (+7 more)

### Community 2 - "Community 2"
Cohesion: 0.22
Nodes (8): Fixture(), Source, alias(), authorized(), retire(), trim(), Checkout, Registry

### Community 3 - "Community 3"
Cohesion: 0.23
Nodes (6): Journal, Open(), openJournal(), private(), privateFile(), OpenRegistry()

### Community 4 - "Community 4"
Cohesion: 0.27
Nodes (4): Identity, Inspect(), key(), physical()

## Knowledge Gaps
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Journal` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 5`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Are the 4 inferred relationships involving `readEntries()` (e.g. with `.QueryContext()` and `.Backup()`) actually correct?**
  _`readEntries()` has 4 INFERRED edges - model-reasoned connections that need verification._
- **Why does `Registry` connect `Community 2` to `Community 3`, `Community 6`?**
  _High betweenness centrality (0.050) - this node is a cross-community bridge._
- **Why does `Session` connect `Community 0` to `Community 2`, `Community 5`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._