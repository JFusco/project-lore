# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 369 nodes · 1447 edges · 10 communities (8 shown, 2 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 174 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3d9aa4db`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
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
1. `Fields` - 24 edges
2. `Source` - 18 edges
3. `Projection` - 17 edges
4. `run()` - 17 edges
5. `Entry` - 16 edges
6. `Session` - 16 edges
7. `ClaudeCode()` - 15 edges
8. `readEntries()` - 15 edges
9. `Value` - 14 edges
10. `lessonCommand()` - 14 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go
- `Demo()` --calls--> `summarize()`  [INFERRED]
  internal/webui/demo.go → internal/webui/page.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `evidenceArgs` --references--> `Condition`  [EXTRACTED]
  internal/cli/evidence.go → internal/journal/check.go

## Import Cycles
- None detected.

## Communities (10 total, 2 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.07
Nodes (26): Condition, Receipt, available(), Draft, Journal, Open(), openJournal(), private() (+18 more)

### Community 2 - "Community 2"
Cohesion: 0.10
Nodes (22): ingest(), Decode(), Entry, Event, Scope, ClaudeCode(), CodexCLI(), Fixture() (+14 more)

### Community 3 - "Community 3"
Cohesion: 0.08
Nodes (43): evidenceArgs, report, sessionOutput, main(), printCheck(), printDrafts(), evidenceCommand(), identifier() (+35 more)

### Community 4 - "Community 4"
Cohesion: 0.12
Nodes (21): Adapter, use, Adapter, details, projection, turn, blocks(), gap() (+13 more)

### Community 5 - "Community 5"
Cohesion: 0.20
Nodes (17): checkExample, checkReport, Change, Check, Effect, Record, Rule, Trial (+9 more)

### Community 6 - "Community 6"
Cohesion: 0.16
Nodes (9): ArtifactPath(), Commit, Head(), objectID(), gitCommand(), Identity, Inspect(), key() (+1 more)

### Community 7 - "Community 7"
Cohesion: 0.24
Nodes (7): Monitor, Provider, Service, source, incidents(), summary(), Report

### Community 8 - "Community 8"
Cohesion: 0.33
Nodes (5): readLine(), Watch(), Adapter, Notify, watcher

## Knowledge Gaps
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Projection` connect `Community 4` to `Community 0`, `Community 8`, `Community 2`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.06558558558558558 - nodes in this community are weakly interconnected._
- **Why does `Fields` connect `Community 4` to `Community 0`, `Community 3`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.10122448979591837 - nodes in this community are weakly interconnected._
- **Why does `Value` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.08163265306122448 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.1202020202020202 - nodes in this community are weakly interconnected._