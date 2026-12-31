# Graph Report - project-lore  (2026-12-31)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 957 nodes · 5941 edges · 25 communities (20 shown, 5 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 836 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `86c734d7`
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
- Community 20
- Community 21
- Community 22
- Community 23
- Community 24

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 112 edges
2. `Session` - 73 edges
3. `available()` - 34 edges
4. `Source` - 33 edges
5. `Fields` - 31 edges
6. `run()` - 27 edges
7. `Live()` - 21 edges
8. `Lesson` - 20 edges
9. `Entry` - 20 edges
10. `Condition` - 20 edges

## Surprising Connections (you probably didn't know these)
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `exercise()` --calls--> `token()`  [INFERRED]
  internal/connection/learning.go → internal/connection/host.go
- `Learn()` --calls--> `condition()`  [INFERRED]
  internal/connection/learning.go → internal/connection/sample.go
- `command()` --calls--> `workFile()`  [INFERRED]
  internal/connection/profile.go → internal/connection/worker.go
- `original()` --calls--> `identifier()`  [INFERRED]
  internal/delivery/layout.go → internal/cli/evidence.go

## Import Cycles
- None detected.

## Communities (25 total, 5 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (51): Adapter, use, Adapter, details, projection, turn, nativeOutput, stage (+43 more)

### Community 2 - "Community 2"
Cohesion: 0.15
Nodes (32): evidenceArgs, captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand(), printCheck(), printDrafts() (+24 more)

### Community 3 - "Community 3"
Cohesion: 0.08
Nodes (19): Source, DesktopHook(), Hook(), operation(), toolError(), CodexCLI(), Fixture(), Live() (+11 more)

### Community 4 - "Community 4"
Cohesion: 0.06
Nodes (49): call, dispatch, exchangeRecord, export, finding, identity, result, review (+41 more)

### Community 5 - "Community 5"
Cohesion: 0.07
Nodes (33): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+25 more)

### Community 6 - "Community 6"
Cohesion: 0.08
Nodes (26): phase, sampleRepo, session, Run(), token(), Learn(), matched(), pending() (+18 more)

### Community 7 - "Community 7"
Cohesion: 0.11
Nodes (19): cleanHandoffFacts(), handoffClient(), ArtifactPath(), ExpectedWorkspace(), sample(), Workspace(), workspace(), envelope (+11 more)

### Community 8 - "Community 8"
Cohesion: 0.09
Nodes (30): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+22 more)

### Community 9 - "Community 9"
Cohesion: 0.09
Nodes (20): host, Launch, LayoutChannel, Root, Route, command(), runWriter(), runWriter() (+12 more)

### Community 10 - "Community 10"
Cohesion: 0.10
Nodes (20): hook, decodeHook(), readHook(), failure(), only(), protocolString(), requestID(), success() (+12 more)

### Community 11 - "Community 11"
Cohesion: 0.09
Nodes (17): available(), loadPermission(), suspendEnrollment(), authorized(), writeBinding(), objectID(), InspectAnchor(), physical() (+9 more)

### Community 12 - "Community 12"
Cohesion: 0.17
Nodes (9): uiCommand(), attemptLabel(), label(), recent(), Local(), handler(), Serve(), App (+1 more)

### Community 13 - "Community 13"
Cohesion: 0.10
Nodes (19): sample(), ClaudeCode(), Eligible(), scanLesson(), failureRule(), addCase(), ValidProposalText(), SearchTerms() (+11 more)

### Community 14 - "Community 14"
Cohesion: 0.12
Nodes (19): Entry, Event, Scope, exercise(), ingest(), Decode(), digest(), appendObservation() (+11 more)

### Community 15 - "Community 15"
Cohesion: 0.11
Nodes (4): registryConn, registryConnector, registryTx, sqliteConn

### Community 16 - "Community 16"
Cohesion: 0.14
Nodes (10): explainRepair(), DesktopMarker(), Application, Attempt, Case, CheckLink, History, PromptStatus (+2 more)

### Community 17 - "Community 17"
Cohesion: 0.22
Nodes (10): Monitor, Provider, Report, Service, source, healthCommand(), printHealth(), incidents() (+2 more)

### Community 22 - "Community 22"
Cohesion: 0.20
Nodes (13): report, sessionOutput, display(), printReturnIssues(), printTrace(), DesktopRecovery, DesktopReport, Call (+5 more)

### Community 23 - "Community 23"
Cohesion: 0.40
Nodes (5): printBatch(), seedCommand(), seedJSON(), Inspect(), key()

### Community 24 - "Community 24"
Cohesion: 0.67
Nodes (3): main(), run(), Run()

## Knowledge Gaps
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 13` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 11`, `Community 12`, `Community 14`, `Community 16`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05051480051480051 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 2` to `Community 5`, `Community 6`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 3` to `Community 0`, `Community 1`, `Community 4`, `Community 7`, `Community 9`, `Community 11`, `Community 13`, `Community 14`, `Community 16`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.07876712328767123 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.05952380952380952 - nodes in this community are weakly interconnected._