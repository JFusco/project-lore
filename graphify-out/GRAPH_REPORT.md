# Graph Report - project-lore  (2026-12-31)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 969 nodes · 5990 edges · 39 communities (31 shown, 8 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 850 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b3c97b72`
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
- Community 25
- Community 26
- Community 28
- Community 29
- Community 30
- Community 31
- Community 34
- Community 35
- Community 36
- Community 37
- Community 38
- Community 39
- Community 40
- Community 41
- Community 42
- Community 43

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 112 edges
2. `Session` - 73 edges
3. `available()` - 34 edges
4. `Source` - 33 edges
5. `Fields` - 32 edges
6. `run()` - 27 edges
7. `Live()` - 21 edges
8. `Lesson` - 20 edges
9. `Entry` - 20 edges
10. `Condition` - 20 edges

## Surprising Connections (you probably didn't know these)
- `run()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go
- `Demo()` --calls--> `demoDrafts()`  [INFERRED]
  internal/webui/demo.go → internal/webui/demo_review.go
- `run()` --calls--> `displayComparison()`  [INFERRED]
  internal/cli/run.go → internal/cli/effectiveness.go

## Import Cycles
- None detected.

## Communities (39 total, 8 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.12
Nodes (18): Entry, Event, Scope, ingest(), Decode(), appendObservation(), args(), readEntries() (+10 more)

### Community 2 - "Community 2"
Cohesion: 0.08
Nodes (38): call, dispatch, finding, identity, result, review, reviewState, side (+30 more)

### Community 3 - "Community 3"
Cohesion: 0.11
Nodes (13): sample(), Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), trim(), visibleReview() (+5 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 5 - "Community 5"
Cohesion: 0.10
Nodes (20): host, Launch, LayoutChannel, Root, Route, command(), runWriter(), runWriter() (+12 more)

### Community 6 - "Community 6"
Cohesion: 0.14
Nodes (35): evidenceArgs, captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand(), printCheck(), printDrafts() (+27 more)

### Community 7 - "Community 7"
Cohesion: 0.10
Nodes (20): hook, decodeHook(), readHook(), failure(), only(), protocolString(), requestID(), success() (+12 more)

### Community 8 - "Community 8"
Cohesion: 0.10
Nodes (17): exchangeRecord, export, Monitor, Provider, Report, Service, source, incidents() (+9 more)

### Community 9 - "Community 9"
Cohesion: 0.17
Nodes (15): failureRule(), ArtifactPath(), Head(), DesktopMarker(), ExpectedWorkspace(), sample(), Workspace(), workspace() (+7 more)

### Community 10 - "Community 10"
Cohesion: 0.13
Nodes (15): Live(), available(), cleanHandoffFacts(), handoffClient(), matches(), checkpoint, Handoff, HandoffSource (+7 more)

### Community 11 - "Community 11"
Cohesion: 0.14
Nodes (14): comparisonReport, Batch, Count, Metrics, Pair, Report, displayComparison(), rate() (+6 more)

### Community 12 - "Community 12"
Cohesion: 0.08
Nodes (21): DesktopHook(), Hook(), operation(), toolError(), digest(), awaitCallback(), desktopSource(), retire() (+13 more)

### Community 13 - "Community 13"
Cohesion: 0.16
Nodes (9): Source, ClaudeCode(), CodexCLI(), Fixture(), fingerprint(), writeBinding(), Imported(), CheckLink (+1 more)

### Community 14 - "Community 14"
Cohesion: 0.19
Nodes (14): Assignment, Audit, BlindScore, Comparison, Frozen, Inventory, Pilot, Protocol (+6 more)

### Community 15 - "Community 15"
Cohesion: 0.11
Nodes (18): codexPatch, phase, session, stage, turn, respond(), sendEvents(), clientFrame() (+10 more)

### Community 16 - "Community 16"
Cohesion: 0.16
Nodes (17): report, sessionOutput, display(), printReturnIssues(), printTrace(), attemptLabel(), label(), recent() (+9 more)

### Community 17 - "Community 17"
Cohesion: 0.15
Nodes (6): suspendEnrollment(), addCase(), alias(), authorized(), applicationPlan, FirstRequest

### Community 18 - "Community 18"
Cohesion: 0.21
Nodes (6): readLine(), Watch(), Adapter, Notify, Source, watcher

### Community 19 - "Community 19"
Cohesion: 0.18
Nodes (6): nativeOutput, newPatch(), token(), delegated(), snapshot(), Result

### Community 21 - "Community 21"
Cohesion: 0.18
Nodes (11): Adapter, details, Value, model(), reply(), operation(), Conversation(), Filter() (+3 more)

### Community 22 - "Community 22"
Cohesion: 0.18
Nodes (10): localClient, sampleRepo, findClient(), Run(), Learn(), matched(), pending(), demoDrafts() (+2 more)

### Community 23 - "Community 23"
Cohesion: 0.30
Nodes (6): loadPermission(), Inspect(), key(), Enrollment, Options, Registry

### Community 25 - "Community 25"
Cohesion: 0.45
Nodes (6): Adapter, use, blocks(), gap(), Mark(), Projection

### Community 26 - "Community 26"
Cohesion: 0.24
Nodes (7): ComparisonInput, Mark, StudyReport, Witness, Write, decode(), Observation

### Community 28 - "Community 28"
Cohesion: 0.18
Nodes (5): shortWait(), waitForLock(), registryConn, registryTx, registryWrite

### Community 30 - "Community 30"
Cohesion: 0.30
Nodes (8): InspectAnchor(), gitCommand(), physical(), inventory(), readInventory(), Production, Verification, workspaceInventory

### Community 31 - "Community 31"
Cohesion: 0.31
Nodes (7): exercise(), Open(), openJournal(), private(), privateFile(), OpenRegistry(), Journal

### Community 34 - "Community 34"
Cohesion: 0.33
Nodes (3): objectID(), permission, Anchor

### Community 35 - "Community 35"
Cohesion: 0.73
Nodes (4): projection, turn, command(), mark()

### Community 36 - "Community 36"
Cohesion: 0.50
Nodes (4): explainRepair(), Application, Case, RepairDetail

### Community 39 - "Community 39"
Cohesion: 0.67
Nodes (3): printUsageReport(), LessonStatus, Usage

## Knowledge Gaps
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 6`, `Community 8`, `Community 9`, `Community 10`, `Community 12`, `Community 13`, `Community 15`, `Community 16`, `Community 17`, `Community 19`, `Community 23`, `Community 30`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.11875843454790823 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 11` to `Community 6`, `Community 9`, `Community 14`, `Community 26`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 12` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 9`, `Community 10`, `Community 13`, `Community 17`, `Community 36`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.10588972431077694 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.09302325581395349 - nodes in this community are weakly interconnected._