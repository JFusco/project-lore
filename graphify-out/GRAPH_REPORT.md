# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 782 nodes · 4507 edges · 23 communities (16 shown, 7 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 673 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `fdf4c6b2`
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
- Community 10
- Community 11
- Community 12
- Community 13
- Community 14
- Community 15
- Community 16
- Community 17
- Community 18
- Community 19
- Community 21
- Community 22
- Community 23

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 100 edges
2. `Session` - 64 edges
3. `Source` - 33 edges
4. `available()` - 32 edges
5. `Fields` - 28 edges
6. `run()` - 24 edges
7. `Entry` - 20 edges
8. `Condition` - 19 edges
9. `Outcome` - 19 edges
10. `Value` - 18 edges

## Surprising Connections (you probably didn't know these)
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `run()` --calls--> `displayComparison()`  [INFERRED]
  internal/cli/run.go → internal/cli/effectiveness.go
- `Head()` --calls--> `gitCommand()`  [INFERRED]
  internal/project/artifact.go → internal/project/identity.go
- `DesktopMarker()` --calls--> `Head()`  [INFERRED]
  internal/project/desktop.go → internal/project/artifact.go
- `run()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go

## Import Cycles
- None detected.

## Communities (23 total, 7 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (47): hook, Adapter, use, Adapter, details, projection, turn, decodeHook() (+39 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (51): evidenceArgs, report, main(), run(), Scope, captureCommand(), desktopCommand(), printCheck() (+43 more)

### Community 3 - "Community 3"
Cohesion: 0.07
Nodes (37): sessionOutput, Value, Entry, Event, Decode(), permitted(), Imported(), Build() (+29 more)

### Community 4 - "Community 4"
Cohesion: 0.08
Nodes (39): call, dispatch, finding, identity, result, review, reviewState, side (+31 more)

### Community 5 - "Community 5"
Cohesion: 0.11
Nodes (14): Source, Hook(), operation(), toolError(), hookSettings(), ClaudeCode(), CodexCLI(), Fixture() (+6 more)

### Community 6 - "Community 6"
Cohesion: 0.12
Nodes (20): loadPermission(), suspendEnrollment(), retire(), DesktopMarker(), InspectAnchor(), gitCommand(), Inspect(), key() (+12 more)

### Community 7 - "Community 7"
Cohesion: 0.10
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 8 - "Community 8"
Cohesion: 0.14
Nodes (10): Eligible(), scanLesson(), ValidProposalText(), explainRepair(), trim(), writeBinding(), Case, Checkout (+2 more)

### Community 9 - "Community 9"
Cohesion: 0.10
Nodes (17): exchangeRecord, export, Monitor, Provider, Report, Service, source, healthCommand() (+9 more)

### Community 10 - "Community 10"
Cohesion: 0.10
Nodes (19): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, Count, Metrics (+11 more)

### Community 11 - "Community 11"
Cohesion: 0.11
Nodes (16): Launch, Root, Route, match(), phrase(), Start(), matches(), checkpoint (+8 more)

### Community 12 - "Community 12"
Cohesion: 0.14
Nodes (6): desktopSource(), authorized(), Attempt, PromptStatus, PromptVersion, SeedHistory

### Community 13 - "Community 13"
Cohesion: 0.21
Nodes (8): Live(), available(), renderEnvelope(), cleanHandoffFacts(), handoffClient(), Handoff, HandoffSource, Launch

### Community 14 - "Community 14"
Cohesion: 0.24
Nodes (6): failureRule(), Head(), objectID(), baseline, Condition, Commit

### Community 15 - "Community 15"
Cohesion: 0.21
Nodes (7): addCase(), alias(), HistoryScope(), applicationPlan, SeedBatch, SeedReader, SeedSelection

### Community 16 - "Community 16"
Cohesion: 0.26
Nodes (4): digest(), args(), readEntries(), querier

## Knowledge Gaps
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 8` to `Community 0`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05405940594059406 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 5` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 6`, `Community 8`, `Community 11`, `Community 12`, `Community 13`, `Community 15`, `Community 16`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.07142857142857142 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 1` to `Community 6`, `Community 17`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.07407407407407407 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08067375886524823 - nodes in this community are weakly interconnected._