# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 404 nodes · 1587 edges · 10 communities (8 shown, 2 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 188 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `20201dd1`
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
- Community 9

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
10. `lessonCommand()` - 14 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `run()` --calls--> `sessionCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/session.go
- `sessionCommand()` --calls--> `printTrace()`  [INFERRED]
  internal/cli/session.go → internal/cli/output.go
- `sessionCommand()` --calls--> `openRegistry()`  [INFERRED]
  internal/cli/session.go → internal/cli/project.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go

## Import Cycles
- None detected.

## Communities (10 total, 2 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.05
Nodes (36): Condition, Receipt, available(), Draft, Journal, Open(), openJournal(), private() (+28 more)

### Community 2 - "Community 2"
Cohesion: 0.08
Nodes (34): sessionOutput, ingest(), sessionCommand(), Decode(), Entry, Event, Scope, ClaudeCode() (+26 more)

### Community 3 - "Community 3"
Cohesion: 0.13
Nodes (20): Adapter, use, Adapter, details, projection, turn, blocks(), gap() (+12 more)

### Community 4 - "Community 4"
Cohesion: 0.12
Nodes (18): failure(), only(), protocolString(), requestID(), success(), readFrames(), Serve(), listTools() (+10 more)

### Community 5 - "Community 5"
Cohesion: 0.13
Nodes (28): evidenceArgs, report, main(), printCheck(), printDrafts(), evidenceCommand(), identifier(), readPayload() (+20 more)

### Community 6 - "Community 6"
Cohesion: 0.13
Nodes (11): Monitor, Provider, Service, source, incidents(), summary(), Report, New() (+3 more)

### Community 7 - "Community 7"
Cohesion: 0.19
Nodes (17): checkExample, checkReport, Change, Check, Effect, Record, Rule, Trial (+9 more)

### Community 8 - "Community 8"
Cohesion: 0.33
Nodes (5): readLine(), Watch(), Adapter, Notify, watcher

## Knowledge Gaps
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Fields` connect `Community 3` to `Community 1`, `Community 4`, `Community 5`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.05083986562150056 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 4` to `Community 0`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08123904149620105 - nodes in this community are weakly interconnected._
- **Why does `Projection` connect `Community 3` to `Community 8`, `Community 1`, `Community 2`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.12956810631229235 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.12298387096774194 - nodes in this community are weakly interconnected._