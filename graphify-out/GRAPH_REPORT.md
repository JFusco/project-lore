# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 571 nodes · 2907 edges · 19 communities (15 shown, 4 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 463 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a757e102`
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
- Community 10
- Community 11
- Community 12
- Community 13
- Community 14
- Community 15
- Community 16
- Community 17
- Community 19

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 70 edges
2. `Session` - 51 edges
3. `Source` - 31 edges
4. `Fields` - 27 edges
5. `run()` - 22 edges
6. `available()` - 22 edges
7. `Entry` - 18 edges
8. `Value` - 17 edges
9. `Projection` - 17 edges
10. `Registry` - 16 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `run()` --calls--> `display()`  [INFERRED]
  internal/cli/run.go → internal/cli/output.go
- `run()` --calls--> `exercise()`  [INFERRED]
  internal/cli/run.go → internal/cli/replay.go
- `sessionCommand()` --calls--> `printTrace()`  [INFERRED]
  internal/cli/session.go → internal/cli/output.go

## Import Cycles
- None detected.

## Communities (19 total, 4 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.06
Nodes (54): call, dispatch, finding, hook, identity, result, review, reviewState (+46 more)

### Community 2 - "Community 2"
Cohesion: 0.09
Nodes (27): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+19 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+20 more)

### Community 4 - "Community 4"
Cohesion: 0.16
Nodes (15): Entry, Event, Decode(), digest(), args(), readEntries(), permitted(), fingerprint() (+7 more)

### Community 5 - "Community 5"
Cohesion: 0.14
Nodes (15): loadPermission(), suspendEnrollment(), objectID(), InspectAnchor(), gitCommand(), Inspect(), key(), physical() (+7 more)

### Community 6 - "Community 6"
Cohesion: 0.10
Nodes (26): report, sessionOutput, display(), printTrace(), Build(), command(), Demo(), demoDrafts() (+18 more)

### Community 7 - "Community 7"
Cohesion: 0.19
Nodes (6): available(), scanLesson(), Checkout, Decision, Lesson, Reader

### Community 8 - "Community 8"
Cohesion: 0.18
Nodes (10): addCase(), ValidProposalText(), SearchTerms(), searchWords(), authorized(), retire(), trim(), writeBinding() (+2 more)

### Community 9 - "Community 9"
Cohesion: 0.13
Nodes (15): failure(), only(), protocolString(), requestID(), success(), readFrames(), listTools(), unavailable() (+7 more)

### Community 10 - "Community 10"
Cohesion: 0.14
Nodes (9): Monitor, Provider, Report, Service, source, incidents(), summary(), New() (+1 more)

### Community 11 - "Community 11"
Cohesion: 0.25
Nodes (7): failureRule(), ArtifactPath(), Head(), baseline, Condition, Receipt, Commit

### Community 12 - "Community 12"
Cohesion: 0.21
Nodes (10): Scope, exercise(), ingest(), appendObservation(), Open(), openJournal(), private(), privateFile() (+2 more)

### Community 13 - "Community 13"
Cohesion: 0.24
Nodes (7): Source, ClaudeCode(), CodexCLI(), Fixture(), alias(), Imported(), reservation

### Community 14 - "Community 14"
Cohesion: 0.22
Nodes (6): desktopSource(), DesktopMarker(), Attempt, CheckLink, History, Identity

### Community 15 - "Community 15"
Cohesion: 0.36
Nodes (3): Dispatch, Exchange, Message

## Knowledge Gaps
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 7` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 6`, `Community 8`, `Community 11`, `Community 13`, `Community 14`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.06409130816505706 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 7`, `Community 8`, `Community 13`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08864767073722297 - nodes in this community are weakly interconnected._
- **Why does `lessonCommand()` connect `Community 1` to `Community 0`, `Community 2`, `Community 7`, `Community 8`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.08787878787878788 - nodes in this community are weakly interconnected._
- **Should `Community 5` be split into smaller, more focused modules?**
  _Cohesion score 0.1411764705882353 - nodes in this community are weakly interconnected._