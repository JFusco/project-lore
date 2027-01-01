# Graph Report - project-lore  (2027-01-01)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 972 nodes · 6004 edges · 35 communities (29 shown, 6 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 857 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1c0333c2`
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
- Community 28
- Community 30
- Community 31
- Community 34
- Community 35
- Community 36
- Community 37
- Community 38

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 112 edges
2. `Session` - 73 edges
3. `available()` - 34 edges
4. `Source` - 33 edges
5. `Fields` - 33 edges
6. `run()` - 27 edges
7. `Live()` - 21 edges
8. `Lesson` - 20 edges
9. `Entry` - 20 edges
10. `Condition` - 20 edges

## Surprising Connections (you probably didn't know these)
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `Demo()` --calls--> `summarize()`  [INFERRED]
  internal/webui/demo.go → internal/webui/page.go
- `run()` --calls--> `exercise()`  [INFERRED]
  internal/cli/run.go → internal/cli/replay.go
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go
- `parseLookup()` --calls--> `only()`  [INFERRED]
  internal/mcp/tools.go → internal/mcp/protocol.go

## Import Cycles
- None detected.

## Communities (35 total, 6 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.08
Nodes (17): Hook(), awaitCallback(), desktopSource(), authorized(), fingerprint(), validKey(), Attempt, Callback (+9 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (34): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+26 more)

### Community 3 - "Community 3"
Cohesion: 0.12
Nodes (16): shortWait(), waitForLock(), loadPermission(), suspendEnrollment(), retire(), InspectAnchor(), Inspect(), key() (+8 more)

### Community 4 - "Community 4"
Cohesion: 0.16
Nodes (9): DesktopHook(), operation(), toolError(), Live(), available(), cleanHandoffFacts(), handoffClient(), HandoffSource (+1 more)

### Community 5 - "Community 5"
Cohesion: 0.08
Nodes (25): host, Launch, LayoutChannel, Route, match(), phrase(), renderEnvelope(), matches() (+17 more)

### Community 6 - "Community 6"
Cohesion: 0.09
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 7 - "Community 7"
Cohesion: 0.09
Nodes (17): codexPatch, localClient, nativeOutput, stage, turn, newPatch(), findClient(), Run() (+9 more)

### Community 8 - "Community 8"
Cohesion: 0.10
Nodes (31): call, dispatch, finding, identity, result, review, reviewState, side (+23 more)

### Community 9 - "Community 9"
Cohesion: 0.16
Nodes (29): evidenceArgs, main(), run(), captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand() (+21 more)

### Community 10 - "Community 10"
Cohesion: 0.12
Nodes (15): sample(), scanLesson(), addCase(), ValidProposalText(), SearchTerms(), searchWords(), alias(), trim() (+7 more)

### Community 11 - "Community 11"
Cohesion: 0.09
Nodes (24): Entry, Event, Scope, exercise(), ingest(), Decode(), digest(), appendObservation() (+16 more)

### Community 12 - "Community 12"
Cohesion: 0.13
Nodes (17): hook, decodeHook(), readHook(), failure(), only(), protocolString(), requestID(), success() (+9 more)

### Community 13 - "Community 13"
Cohesion: 0.16
Nodes (10): use, Adapter, details, Value, model(), reply(), Conversation(), Filter() (+2 more)

### Community 14 - "Community 14"
Cohesion: 0.18
Nodes (10): Source, ClaudeCode(), CodexCLI(), Fixture(), explainRepair(), Imported(), Application, Case (+2 more)

### Community 15 - "Community 15"
Cohesion: 0.14
Nodes (20): failureRule(), ArtifactPath(), Head(), objectID(), DesktopMarker(), gitCommand(), inventory(), readInventory() (+12 more)

### Community 16 - "Community 16"
Cohesion: 0.18
Nodes (6): readLine(), Watch(), Adapter, Notify, Source, watcher

### Community 17 - "Community 17"
Cohesion: 0.29
Nodes (8): Adapter, blocks(), gap(), operation(), parseLookup(), Mark(), Fields, Projection

### Community 18 - "Community 18"
Cohesion: 0.15
Nodes (18): report, sessionOutput, display(), printReturnIssues(), printTrace(), attemptLabel(), label(), recent() (+10 more)

### Community 19 - "Community 19"
Cohesion: 0.16
Nodes (10): exchangeRecord, Monitor, Provider, Report, healthCommand(), printHealth(), uiCommand(), New() (+2 more)

### Community 20 - "Community 20"
Cohesion: 0.48
Nodes (4): Service, source, incidents(), summary()

### Community 21 - "Community 21"
Cohesion: 0.25
Nodes (9): evidenceCommand(), identifier(), readPayload(), lessonCommand(), printLessonAction(), printLessons(), printUsageReport(), LessonStatus (+1 more)

### Community 22 - "Community 22"
Cohesion: 0.11
Nodes (4): registryConn, registryConnector, registryTx, sqliteConn

### Community 23 - "Community 23"
Cohesion: 0.14
Nodes (12): phase, session, Root, clientFrame(), codexEnvironment(), countRequest(), observe(), returned() (+4 more)

### Community 24 - "Community 24"
Cohesion: 0.47
Nodes (6): differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), Imported, Message

### Community 25 - "Community 25"
Cohesion: 0.28
Nodes (6): respond(), sendEvents(), toolReply(), readDecision(), writeReview(), App

### Community 28 - "Community 28"
Cohesion: 0.73
Nodes (4): projection, turn, command(), mark()

### Community 30 - "Community 30"
Cohesion: 0.23
Nodes (9): sampleRepo, Learn(), matched(), pending(), command(), Demo(), demoDrafts(), layoutExample() (+1 more)

### Community 31 - "Community 31"
Cohesion: 0.60
Nodes (3): readFrames(), Serve(), frame

### Community 36 - "Community 36"
Cohesion: 0.16
Nodes (8): export, HistoryScope(), SeedBatch, SeedHistory, SeedReader, SeedScope, SeedSelection, Page

## Knowledge Gaps
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 10` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 14`, `Community 15`, `Community 18`, `Community 23`, `Community 25`, `Community 36`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.08344988344988345 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 9` to `Community 2`, `Community 15`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.06885245901639345 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 1` to `Community 0`, `Community 4`, `Community 5`, `Community 8`, `Community 10`, `Community 11`, `Community 14`, `Community 16`, `Community 26`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.11948790896159317 - nodes in this community are weakly interconnected._
- **Should `Community 5` be split into smaller, more focused modules?**
  _Cohesion score 0.07862679955703211 - nodes in this community are weakly interconnected._