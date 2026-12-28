# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 195 nodes · 664 edges · 7 communities (5 shown, 2 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 75 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `33d6f70e`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Community 0
- Community 2
- Community 3
- Community 4
- Community 5
- Community 6

## God Nodes (most connected - your core abstractions)
1. `Entry` - 15 edges
2. `Session` - 15 edges
3. `readEntries()` - 13 edges
4. `Value` - 12 edges
5. `Journal` - 11 edges
6. `Registry` - 11 edges
7. `run()` - 11 edges
8. `sessionCommand()` - 11 edges
9. `Checkout` - 10 edges
10. `Watch()` - 10 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `uiCommand()` --calls--> `openRegistry()`  [INFERRED]
  internal/cli/ui.go → internal/cli/project.go
- `run()` --calls--> `uiCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/ui.go
- `Demo()` --calls--> `summarize()`  [INFERRED]
  internal/webui/demo.go → internal/webui/page.go
- `projection` --embeds--> `Event`  [EXTRACTED]
  internal/codex/project.go → internal/event/event.go

## Import Cycles
- None detected.

## Communities (7 total, 2 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.12
Nodes (17): Decode(), Event, Scope, CodexCLI(), Fixture(), Source, appendObservation(), args() (+9 more)

### Community 2 - "Community 2"
Cohesion: 0.16
Nodes (16): details, fields, Notify, projection, turn, watcher, display(), tokens() (+8 more)

### Community 3 - "Community 3"
Cohesion: 0.13
Nodes (26): report, sessionOutput, main(), display(), printTrace(), openRegistry(), projectCommand(), exercise() (+18 more)

### Community 4 - "Community 4"
Cohesion: 0.14
Nodes (12): Journal, Open(), openJournal(), private(), privateFile(), Checkout, Registry, OpenRegistry() (+4 more)

### Community 5 - "Community 5"
Cohesion: 0.20
Nodes (7): uiCommand(), command(), Demo(), Recent(), handler(), Serve(), Load

## Knowledge Gaps
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Journal` connect `Community 4` to `Community 0`, `Community 1`, `Community 3`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.1196808510638298 - nodes in this community are weakly interconnected._
- **Why does `Value` connect `Community 2` to `Community 0`, `Community 3`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.1310344827586207 - nodes in this community are weakly interconnected._
- **Why does `Registry` connect `Community 4` to `Community 1`, `Community 3`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._