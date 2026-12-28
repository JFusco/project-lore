# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 212 nodes · 726 edges · 8 communities (6 shown, 2 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 77 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `19848f08`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Community 0
- Community 2
- Community 3
- Community 4
- Community 5
- Community 6
- Community 7

## God Nodes (most connected - your core abstractions)
1. `Entry` - 15 edges
2. `Session` - 15 edges
3. `readEntries()` - 13 edges
4. `Value` - 12 edges
5. `run()` - 12 edges
6. `Journal` - 11 edges
7. `Registry` - 11 edges
8. `sessionCommand()` - 11 edges
9. `Checkout` - 10 edges
10. `Watch()` - 10 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `sessionOutput` --references--> `Entry`  [EXTRACTED]
  internal/cli/session.go → internal/event/event.go
- `projection` --embeds--> `Event`  [EXTRACTED]
  internal/codex/project.go → internal/event/event.go
- `watcher` --references--> `Entry`  [EXTRACTED]
  internal/codex/watch.go → internal/event/event.go
- `watcher` --references--> `Session`  [EXTRACTED]
  internal/codex/watch.go → internal/journal/session.go

## Import Cycles
- None detected.

## Communities (8 total, 2 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.12
Nodes (21): ingest(), Decode(), Entry, Event, Scope, CodexCLI(), Fixture(), Source (+13 more)

### Community 2 - "Community 2"
Cohesion: 0.11
Nodes (32): report, sessionOutput, main(), healthCommand(), printHealth(), display(), printTrace(), openRegistry() (+24 more)

### Community 3 - "Community 3"
Cohesion: 0.16
Nodes (16): details, fields, Notify, projection, turn, watcher, display(), tokens() (+8 more)

### Community 4 - "Community 4"
Cohesion: 0.20
Nodes (7): Monitor, Provider, Service, source, incidents(), summary(), Report

### Community 5 - "Community 5"
Cohesion: 0.23
Nodes (6): Journal, Open(), openJournal(), private(), privateFile(), OpenRegistry()

### Community 6 - "Community 6"
Cohesion: 0.26
Nodes (6): Checkout, Registry, Identity, Inspect(), key(), physical()

## Knowledge Gaps
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Journal` connect `Community 5` to `Community 0`, `Community 6`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.11529411764705882 - nodes in this community are weakly interconnected._
- **Why does `Value` connect `Community 3` to `Community 0`, `Community 2`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.10510510510510511 - nodes in this community are weakly interconnected._
- **Why does `Registry` connect `Community 6` to `Community 1`, `Community 2`, `Community 4`, `Community 5`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._