# Graph Report - project-lore  (2026-12-31)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 916 nodes · 5599 edges · 34 communities (23 shown, 11 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 797 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `117f8935`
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
- Community 29
- Community 30
- Community 31
- Community 32
- Community 33
- Community 34

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 111 edges
2. `Session` - 73 edges
3. `available()` - 34 edges
4. `Source` - 33 edges
5. `Fields` - 29 edges
6. `run()` - 26 edges
7. `Live()` - 21 edges
8. `Entry` - 20 edges
9. `Condition` - 20 edges
10. `Registry` - 19 edges

## Surprising Connections (you probably didn't know these)
- `run()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `comparisonReport` --references--> `Report`  [EXTRACTED]
  internal/cli/effectiveness.go → internal/evaluation/compare.go
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `original()` --calls--> `identifier()`  [INFERRED]
  internal/delivery/layout.go → internal/cli/evidence.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go

## Import Cycles
- None detected.

## Communities (34 total, 11 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (52): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+44 more)

### Community 2 - "Community 2"
Cohesion: 0.08
Nodes (19): Source, Hook(), ClaudeCode(), Fixture(), awaitCallback(), desktopSource(), authorized(), trim() (+11 more)

### Community 3 - "Community 3"
Cohesion: 0.10
Nodes (28): shortWait(), waitForLock(), loadPermission(), suspendEnrollment(), retire(), ArtifactPath(), DesktopMarker(), InspectAnchor() (+20 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (26): Entry, Event, Decode(), CodexCLI(), digest(), appendObservation(), args(), readEntries() (+18 more)

### Community 5 - "Community 5"
Cohesion: 0.12
Nodes (15): phase, session, sample(), Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords() (+7 more)

### Community 6 - "Community 6"
Cohesion: 0.08
Nodes (23): host, Launch, LayoutChannel, Root, Route, match(), phrase(), renderEnvelope() (+15 more)

### Community 7 - "Community 7"
Cohesion: 0.09
Nodes (30): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+22 more)

### Community 8 - "Community 8"
Cohesion: 0.10
Nodes (31): call, dispatch, finding, identity, result, review, reviewState, side (+23 more)

### Community 9 - "Community 9"
Cohesion: 0.12
Nodes (38): evidenceArgs, report, captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand(), printCheck() (+30 more)

### Community 10 - "Community 10"
Cohesion: 0.07
Nodes (28): exchangeRecord, sessionOutput, Monitor, Provider, Report, Service, source, incidents() (+20 more)

### Community 11 - "Community 11"
Cohesion: 0.15
Nodes (10): DesktopHook(), operation(), toolError(), Live(), available(), cleanHandoffFacts(), handoffClient(), Handoff (+2 more)

### Community 12 - "Community 12"
Cohesion: 0.17
Nodes (14): Assignment, Audit, BlindScore, Comparison, Frozen, Inventory, Pilot, Protocol (+6 more)

### Community 13 - "Community 13"
Cohesion: 0.18
Nodes (11): comparisonReport, Batch, ComparisonInput, Pair, StudyReport, Witness, displayComparison(), rate() (+3 more)

### Community 14 - "Community 14"
Cohesion: 0.23
Nodes (8): condition(), failureRule(), Head(), objectID(), baseline, Condition, Receipt, Commit

### Community 15 - "Community 15"
Cohesion: 0.17
Nodes (12): Scope, exercise(), ingest(), Run(), token(), command(), Open(), openJournal() (+4 more)

### Community 16 - "Community 16"
Cohesion: 0.18
Nodes (8): addCase(), alias(), HistoryScope(), applicationPlan, SeedBatch, SeedReader, SeedScope, SeedSelection

### Community 17 - "Community 17"
Cohesion: 0.26
Nodes (6): Count, Metrics, Report, flag(), observation, execute()

### Community 18 - "Community 18"
Cohesion: 0.13
Nodes (3): registryConn, registryTx, sqliteConn

### Community 19 - "Community 19"
Cohesion: 0.48
Nodes (4): Mark, Write, decode(), Observation

### Community 20 - "Community 20"
Cohesion: 0.47
Nodes (6): differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), Imported, Message

### Community 21 - "Community 21"
Cohesion: 0.60
Nodes (3): readFrames(), Serve(), frame

### Community 23 - "Community 23"
Cohesion: 1.00
Nodes (3): hook, decodeHook(), readHook()

### Community 26 - "Community 26"
Cohesion: 0.30
Nodes (5): main(), run(), printUsageReport(), LessonStatus, Usage

## Knowledge Gaps
- **11 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 5` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 14`, `Community 16`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.0514018691588785 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 13` to `Community 3`, `Community 9`, `Community 12`, `Community 19`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.084472049689441 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 2` to `Community 0`, `Community 1`, `Community 4`, `Community 5`, `Community 6`, `Community 8`, `Community 11`, `Community 16`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.09739866908650938 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08734693877551021 - nodes in this community are weakly interconnected._