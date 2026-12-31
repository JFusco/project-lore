# Graph Report - project-lore  (2026-12-31)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 957 nodes · 5944 edges · 38 communities (30 shown, 8 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 836 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `bd702598`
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
- Community 25
- Community 26
- Community 27
- Community 28
- Community 29
- Community 30
- Community 31
- Community 32
- Community 33
- Community 34
- Community 35
- Community 36
- Community 37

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

## Communities (38 total, 8 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.18
Nodes (15): Adapter, Adapter, details, Value, blocks(), gap(), model(), reply() (+7 more)

### Community 2 - "Community 2"
Cohesion: 0.15
Nodes (33): evidenceArgs, captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand(), printCheck(), printDrafts() (+25 more)

### Community 3 - "Community 3"
Cohesion: 0.10
Nodes (13): awaitCallback(), desktopSource(), authorized(), validKey(), DesktopMarker(), Attempt, Callback, DesktopSignal (+5 more)

### Community 4 - "Community 4"
Cohesion: 0.06
Nodes (49): call, dispatch, exchangeRecord, export, finding, identity, result, review (+41 more)

### Community 5 - "Community 5"
Cohesion: 0.07
Nodes (33): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+25 more)

### Community 6 - "Community 6"
Cohesion: 0.23
Nodes (9): exercise(), Run(), token(), Open(), openJournal(), private(), privateFile(), OpenRegistry() (+1 more)

### Community 7 - "Community 7"
Cohesion: 0.10
Nodes (19): DesktopHook(), Hook(), operation(), toolError(), Live(), available(), handoffClient(), failureRule() (+11 more)

### Community 8 - "Community 8"
Cohesion: 0.09
Nodes (30): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+22 more)

### Community 9 - "Community 9"
Cohesion: 0.12
Nodes (17): host, Launch, LayoutChannel, Root, Route, match(), phrase(), Start() (+9 more)

### Community 10 - "Community 10"
Cohesion: 0.13
Nodes (16): failure(), only(), protocolString(), requestID(), success(), listTools(), parseLookup(), structured() (+8 more)

### Community 11 - "Community 11"
Cohesion: 0.08
Nodes (23): phase, session, sample(), loadPermission(), suspendEnrollment(), retire(), objectID(), InspectAnchor() (+15 more)

### Community 12 - "Community 12"
Cohesion: 0.13
Nodes (18): Entry, Event, Source, Decode(), ClaudeCode(), CodexCLI(), Fixture(), permitted() (+10 more)

### Community 13 - "Community 13"
Cohesion: 0.13
Nodes (13): Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), explainRepair(), visibleReview(), Application (+5 more)

### Community 14 - "Community 14"
Cohesion: 0.15
Nodes (14): cleanHandoffFacts(), ArtifactPath(), ExpectedWorkspace(), sample(), Workspace(), workspace(), Handoff, Progress (+6 more)

### Community 16 - "Community 16"
Cohesion: 0.14
Nodes (11): nativeOutput, stage, turn, respond(), sendEvents(), returned(), toolReply(), original() (+3 more)

### Community 17 - "Community 17"
Cohesion: 0.14
Nodes (11): Monitor, Provider, Report, Service, source, healthCommand(), printHealth(), incidents() (+3 more)

### Community 22 - "Community 22"
Cohesion: 0.21
Nodes (8): Scope, ingest(), digest(), appendObservation(), args(), readEntries(), Build(), querier

### Community 23 - "Community 23"
Cohesion: 0.21
Nodes (6): readLine(), Watch(), Adapter, Notify, Recorder, watcher

### Community 24 - "Community 24"
Cohesion: 0.25
Nodes (7): use, projection, turn, command(), mark(), Object(), Source

### Community 25 - "Community 25"
Cohesion: 0.27
Nodes (11): report, sessionOutput, display(), printReturnIssues(), printTrace(), Call, Coverage, key (+3 more)

### Community 26 - "Community 26"
Cohesion: 0.21
Nodes (10): uiCommand(), attemptLabel(), label(), recent(), Local(), Serve(), DesktopRecovery, DesktopReport (+2 more)

### Community 27 - "Community 27"
Cohesion: 0.29
Nodes (7): sampleRepo, Learn(), matched(), pending(), demoDrafts(), layoutExample(), ReviewDetail

### Community 28 - "Community 28"
Cohesion: 0.39
Nodes (6): exercise(), condition(), delegated(), snapshot(), workFile(), Result

### Community 29 - "Community 29"
Cohesion: 0.33
Nodes (4): command(), runWriter(), runWriter(), gitCommand()

### Community 31 - "Community 31"
Cohesion: 0.40
Nodes (3): shortWait(), waitForLock(), registryWrite

### Community 32 - "Community 32"
Cohesion: 0.60
Nodes (3): readFrames(), Serve(), frame

### Community 33 - "Community 33"
Cohesion: 0.50
Nodes (4): clientFrame(), codexEnvironment(), countRequest(), observe()

### Community 34 - "Community 34"
Cohesion: 1.00
Nodes (3): hook, decodeHook(), readHook()

### Community 35 - "Community 35"
Cohesion: 0.67
Nodes (3): main(), run(), Run()

### Community 36 - "Community 36"
Cohesion: 0.67
Nodes (3): printUsageReport(), LessonStatus, Usage

## Knowledge Gaps
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 7` to `Community 0`, `Community 2`, `Community 3`, `Community 4`, `Community 8`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 22`, `Community 26`, `Community 28`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.14714714714714713 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 2` to `Community 5`, `Community 11`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.09643483343074226 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 3` to `Community 0`, `Community 4`, `Community 7`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 22`, `Community 23`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.05952380952380952 - nodes in this community are weakly interconnected._
- **Should `Community 5` be split into smaller, more focused modules?**
  _Cohesion score 0.07062146892655367 - nodes in this community are weakly interconnected._