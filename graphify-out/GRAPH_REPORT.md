# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 258 nodes · 898 edges · 9 communities (6 shown, 3 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 99 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `dd62f46a`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Community 0
- Community 1
- Community 2
- Community 3
- Community 4
- Community 5
- Community 6
- Community 7
- Community 8

## God Nodes (most connected - your core abstractions)
1. `Fields` - 23 edges
2. `Source` - 18 edges
3. `Projection` - 17 edges
4. `Entry` - 16 edges
5. `Session` - 15 edges
6. `Value` - 14 edges
7. `run()` - 14 edges
8. `readEntries()` - 13 edges
9. `sessionCommand()` - 12 edges
10. `Journal` - 11 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `sessionOutput` --references--> `Entry`  [EXTRACTED]
  internal/cli/session.go → internal/event/event.go
- `projection` --embeds--> `Event`  [EXTRACTED]
  internal/codex/project.go → internal/event/event.go
- `History` --references--> `Value`  [EXTRACTED]
  internal/journal/recent.go → internal/content/value.go
- `session` --references--> `Value`  [EXTRACTED]
  internal/webui/page.go → internal/content/value.go

## Import Cycles
- None detected.

## Communities (9 total, 3 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.13
Nodes (17): ingest(), Decode(), Entry, Event, Scope, digest(), appendObservation(), args() (+9 more)

### Community 2 - "Community 2"
Cohesion: 0.09
Nodes (36): report, sessionOutput, main(), healthCommand(), printHealth(), display(), printTrace(), openRegistry() (+28 more)

### Community 3 - "Community 3"
Cohesion: 0.13
Nodes (20): Adapter, use, Adapter, details, projection, turn, blocks(), gap() (+12 more)

### Community 4 - "Community 4"
Cohesion: 0.13
Nodes (11): Monitor, Provider, Service, source, incidents(), summary(), Report, New() (+3 more)

### Community 5 - "Community 5"
Cohesion: 0.13
Nodes (12): Journal, Open(), openJournal(), private(), privateFile(), Checkout, Registry, OpenRegistry() (+4 more)

### Community 6 - "Community 6"
Cohesion: 0.33
Nodes (5): readLine(), Watch(), Adapter, Notify, watcher

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Projection` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 6`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.1482153660012099 - nodes in this community are weakly interconnected._
- **Why does `Value` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.12657004830917876 - nodes in this community are weakly interconnected._
- **Why does `Fields` connect `Community 3` to `Community 0`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.09090909090909091 - nodes in this community are weakly interconnected._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.13170731707317074 - nodes in this community are weakly interconnected._