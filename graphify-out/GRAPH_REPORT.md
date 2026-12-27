# Graph Report - project-lore  (2026-12-27)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 158 nodes · 506 edges · 16 communities (8 shown, 8 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 62 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e3e79df7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Community 0
- Community 1
- Community 2
- Community 3
- Community 4
- Community 5
- Community 10
- Community 11
- Community 14
- Community 15

## God Nodes (most connected - your core abstractions)
1. `Session` - 15 edges
2. `Entry` - 12 edges
3. `readEntries()` - 12 edges
4. `Journal` - 11 edges
5. `Registry` - 11 edges
6. `sessionCommand()` - 11 edges
7. `run()` - 10 edges
8. `Watch()` - 10 edges
9. `Scope` - 9 edges
10. `Checkout` - 9 edges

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

## Communities (16 total, 8 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.18
Nodes (18): report, sessionOutput, main(), display(), printTrace(), openRegistry(), projectCommand(), exercise() (+10 more)

### Community 1 - "Community 1"
Cohesion: 0.14
Nodes (12): Journal, Open(), openJournal(), private(), privateFile(), Checkout, Registry, OpenRegistry() (+4 more)

### Community 2 - "Community 2"
Cohesion: 0.20
Nodes (10): fields, Notify, projection, turn, watcher, command(), mark(), object() (+2 more)

### Community 3 - "Community 3"
Cohesion: 0.35
Nodes (3): authorized(), retire(), trim()

### Community 4 - "Community 4"
Cohesion: 0.35
Nodes (4): digest(), args(), readEntries(), querier

### Community 5 - "Community 5"
Cohesion: 0.38
Nodes (6): CodexCLI(), Fixture(), Source, alias(), Session, fingerprint()

### Community 10 - "Community 10"
Cohesion: 0.60
Nodes (3): ingest(), Scope, appendObservation()

### Community 11 - "Community 11"
Cohesion: 0.67
Nodes (3): Decode(), Entry, Event

## Knowledge Gaps
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Journal` connect `Community 1` to `Community 10`, `Community 13`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `sessionCommand()` connect `Community 0` to `Community 2`, `Community 3`, `Community 12`, `Community 5`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Why does `Registry` connect `Community 1` to `Community 0`, `Community 6`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._