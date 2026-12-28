# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 555 nodes · 2772 edges · 11 communities (8 shown, 3 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 448 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `00c5ef7c`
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
1. `Checkout` - 67 edges
2. `Session` - 46 edges
3. `Source` - 30 edges
4. `Fields` - 27 edges
5. `available()` - 21 edges
6. `run()` - 21 edges
7. `Entry` - 18 edges
8. `Value` - 17 edges
9. `Projection` - 17 edges
10. `Registry` - 16 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `printLessons()` --references--> `Lesson`  [EXTRACTED]
  internal/cli/lesson_output.go → internal/journal/review.go
- `report` --references--> `Snapshot`  [EXTRACTED]
  internal/cli/output.go → internal/trace/trace.go

## Import Cycles
- None detected.

## Communities (11 total, 3 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.06
Nodes (45): Source, Hook(), hookSettings(), ClaudeCode(), CodexCLI(), available(), loadPermission(), suspendEnrollment() (+37 more)

### Community 2 - "Community 2"
Cohesion: 0.06
Nodes (45): sessionOutput, Entry, Event, Scope, ingest(), Decode(), Fixture(), digest() (+37 more)

### Community 3 - "Community 3"
Cohesion: 0.10
Nodes (28): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+20 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (39): evidenceArgs, report, main(), captureCommand(), printCheck(), printDrafts(), displayComparison(), enrollmentCommand() (+31 more)

### Community 5 - "Community 5"
Cohesion: 0.09
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+20 more)

### Community 6 - "Community 6"
Cohesion: 0.10
Nodes (12): Monitor, Provider, Report, Service, source, incidents(), summary(), New() (+4 more)

### Community 7 - "Community 7"
Cohesion: 0.11
Nodes (18): hook, operation(), Live(), failure(), protocolString(), requestID(), success(), readFrames() (+10 more)

### Community 8 - "Community 8"
Cohesion: 0.14
Nodes (19): call, dispatch, finding, identity, result, review, reviewState, side (+11 more)

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 0` to `Community 1`, `Community 2`, `Community 3`, `Community 8`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.061303581914268934 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 2` to `Community 0`, `Community 1`, `Community 3`, `Community 8`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.06481481481481481 - nodes in this community are weakly interconnected._
- **Why does `lessonCommand()` connect `Community 4` to `Community 0`, `Community 1`, `Community 3`, `Community 6`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.096045197740113 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.09397163120567376 - nodes in this community are weakly interconnected._