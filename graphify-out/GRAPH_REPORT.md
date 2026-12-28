# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 476 nodes · 2160 edges · 10 communities (7 shown, 3 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 356 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6420c22a`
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
1. `Checkout` - 53 edges
2. `Session` - 29 edges
3. `Fields` - 27 edges
4. `run()` - 20 edges
5. `Source` - 18 edges
6. `Projection` - 17 edges
7. `Entry` - 16 edges
8. `Registry` - 16 edges
9. `ClaudeCode()` - 16 edges
10. `Inspect()` - 16 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `run()` --calls--> `exercise()`  [INFERRED]
  internal/cli/run.go → internal/cli/replay.go
- `parseLookup()` --calls--> `only()`  [INFERRED]
  internal/mcp/tools.go → internal/mcp/protocol.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `run()` --calls--> `healthCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/health.go

## Import Cycles
- None detected.

## Communities (10 total, 3 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.07
Nodes (39): ClaudeCode(), available(), loadPermission(), suspendEnrollment(), scanLesson(), addCase(), ValidProposalText(), SearchTerms() (+31 more)

### Community 2 - "Community 2"
Cohesion: 0.06
Nodes (45): report, sessionOutput, Entry, Event, Scope, Source, exercise(), ingest() (+37 more)

### Community 3 - "Community 3"
Cohesion: 0.11
Nodes (26): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+18 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+20 more)

### Community 5 - "Community 5"
Cohesion: 0.10
Nodes (16): Monitor, Provider, Report, Service, source, healthCommand(), printHealth(), incidents() (+8 more)

### Community 6 - "Community 6"
Cohesion: 0.16
Nodes (27): evidenceArgs, main(), printCheck(), printDrafts(), displayComparison(), enrollmentCommand(), evidenceCommand(), identifier() (+19 more)

### Community 7 - "Community 7"
Cohesion: 0.13
Nodes (16): failure(), only(), protocolString(), requestID(), success(), readFrames(), listTools(), unavailable() (+8 more)

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 0` to `Community 1`, `Community 2`, `Community 3`, `Community 5`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.0694980694980695 - nodes in this community are weakly interconnected._
- **Why does `lessonCommand()` connect `Community 6` to `Community 0`, `Community 1`, `Community 3`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.061052631578947365 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 7` to `Community 0`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.10519480519480519 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08879492600422834 - nodes in this community are weakly interconnected._