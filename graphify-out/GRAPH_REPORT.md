# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 421 nodes · 1695 edges · 12 communities (9 shown, 3 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 195 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `8cda49eb`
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
- Community 11

## God Nodes (most connected - your core abstractions)
1. `Fields` - 27 edges
2. `Source` - 18 edges
3. `run()` - 18 edges
4. `Projection` - 17 edges
5. `Entry` - 16 edges
6. `Session` - 16 edges
7. `ClaudeCode()` - 15 edges
8. `readEntries()` - 15 edges
9. `Value` - 14 edges
10. `Checkout` - 14 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `report` --references--> `Snapshot`  [EXTRACTED]
  internal/cli/output.go → internal/trace/trace.go

## Import Cycles
- None detected.

## Communities (12 total, 3 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.06
Nodes (36): ingest(), Decode(), Entry, Event, Scope, ClaudeCode(), CodexCLI(), Fixture() (+28 more)

### Community 2 - "Community 2"
Cohesion: 0.11
Nodes (21): Adapter, use, Adapter, details, projection, turn, blocks(), gap() (+13 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (19): evidenceArgs, Condition, Receipt, Journal, openJournal(), private(), privateFile(), Checkout (+11 more)

### Community 4 - "Community 4"
Cohesion: 0.14
Nodes (30): report, main(), printCheck(), printDrafts(), evidenceCommand(), identifier(), readPayload(), healthCommand() (+22 more)

### Community 5 - "Community 5"
Cohesion: 0.12
Nodes (17): failure(), only(), protocolString(), requestID(), success(), readFrames(), listTools(), parseLookup() (+9 more)

### Community 6 - "Community 6"
Cohesion: 0.11
Nodes (22): sessionOutput, CheckLink, ReviewDetail, Build(), Call, Snapshot, command(), Demo() (+14 more)

### Community 7 - "Community 7"
Cohesion: 0.14
Nodes (9): Monitor, Provider, Service, source, incidents(), summary(), Report, New() (+1 more)

### Community 8 - "Community 8"
Cohesion: 0.20
Nodes (17): checkExample, checkReport, Change, Check, Effect, Record, Rule, Trial (+9 more)

### Community 9 - "Community 9"
Cohesion: 0.33
Nodes (5): readLine(), Watch(), Adapter, Notify, watcher

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Fields` connect `Community 2` to `Community 4`, `Community 5`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.05722772277227723 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 5` to `Community 0`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.10935143288084465 - nodes in this community are weakly interconnected._
- **Why does `Projection` connect `Community 2` to `Community 0`, `Community 1`, `Community 9`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.08906882591093117 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.13636363636363635 - nodes in this community are weakly interconnected._