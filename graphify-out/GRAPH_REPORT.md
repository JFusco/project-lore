# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 328 nodes · 1214 edges · 11 communities (8 shown, 3 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 141 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `300e8147`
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
- Community 8
- Community 9
- Community 10

## God Nodes (most connected - your core abstractions)
1. `Fields` - 24 edges
2. `Source` - 18 edges
3. `Projection` - 17 edges
4. `Entry` - 16 edges
5. `run()` - 16 edges
6. `Session` - 15 edges
7. `Value` - 14 edges
8. `readEntries()` - 14 edges
9. `ClaudeCode()` - 13 edges
10. `Checkout` - 12 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `run()` --calls--> `sessionCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/session.go
- `sessionCommand()` --calls--> `printTrace()`  [INFERRED]
  internal/cli/session.go → internal/cli/output.go
- `sessionCommand()` --calls--> `openRegistry()`  [INFERRED]
  internal/cli/session.go → internal/cli/project.go
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go

## Import Cycles
- None detected.

## Communities (11 total, 3 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.08
Nodes (29): sessionCommand(), Decode(), Entry, Event, Scope, ClaudeCode(), CodexCLI(), Fixture() (+21 more)

### Community 2 - "Community 2"
Cohesion: 0.12
Nodes (21): Adapter, use, Adapter, details, projection, turn, blocks(), gap() (+13 more)

### Community 3 - "Community 3"
Cohesion: 0.10
Nodes (33): evidenceArgs, report, sessionOutput, main(), printCheck(), printDrafts(), evidenceCommand(), identifier() (+25 more)

### Community 4 - "Community 4"
Cohesion: 0.12
Nodes (13): Monitor, Provider, Service, source, healthCommand(), printHealth(), incidents(), summary() (+5 more)

### Community 5 - "Community 5"
Cohesion: 0.14
Nodes (11): Condition, Receipt, ArtifactPath(), Commit, Head(), objectID(), gitCommand(), Identity (+3 more)

### Community 6 - "Community 6"
Cohesion: 0.19
Nodes (17): checkExample, checkReport, Change, Check, Effect, Record, Rule, Trial (+9 more)

### Community 7 - "Community 7"
Cohesion: 0.20
Nodes (8): Journal, Open(), openJournal(), private(), privateFile(), Checkout, Registry, OpenRegistry()

### Community 8 - "Community 8"
Cohesion: 0.33
Nodes (5): readLine(), Watch(), Adapter, Notify, watcher

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Projection` connect `Community 2` to `Community 0`, `Community 1`, `Community 8`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.08294209702660407 - nodes in this community are weakly interconnected._
- **Why does `Fields` connect `Community 2` to `Community 1`, `Community 3`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.12367864693446089 - nodes in this community are weakly interconnected._
- **Why does `Value` connect `Community 2` to `Community 0`, `Community 1`, `Community 3`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.0953058321479374 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.12169312169312169 - nodes in this community are weakly interconnected._