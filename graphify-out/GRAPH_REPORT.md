# Graph Report - project-lore  (2027-01-02)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 997 nodes · 6153 edges · 37 communities (29 shown, 8 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 883 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1c4512d6`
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

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 116 edges
2. `Session` - 73 edges
3. `Fields` - 34 edges
4. `available()` - 34 edges
5. `Source` - 33 edges
6. `run()` - 27 edges
7. `Condition` - 22 edges
8. `Live()` - 21 edges
9. `Lesson` - 20 edges
10. `Entry` - 20 edges

## Surprising Connections (you probably didn't know these)
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `run()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `DesktopHook()` --calls--> `readHook()`  [INFERRED]
  internal/capture/desktop.go → internal/capture/hook.go
- `desktopCommand()` --calls--> `printReturnIssues()`  [INFERRED]
  internal/cli/desktop.go → internal/cli/output.go
- `original()` --calls--> `identifier()`  [INFERRED]
  internal/delivery/layout.go → internal/cli/evidence.go

## Import Cycles
- None detected.

## Communities (37 total, 8 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.13
Nodes (35): evidenceArgs, main(), run(), captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand() (+27 more)

### Community 2 - "Community 2"
Cohesion: 0.10
Nodes (19): DesktopHook(), operation(), toolError(), Live(), cleanHandoffFacts(), handoffClient(), matches(), checkpoint (+11 more)

### Community 3 - "Community 3"
Cohesion: 0.13
Nodes (15): comparisonReport, Batch, Count, Metrics, Pair, Report, displayComparison(), rate() (+7 more)

### Community 4 - "Community 4"
Cohesion: 0.10
Nodes (13): awaitCallback(), desktopSource(), authorized(), validKey(), DesktopMarker(), Attempt, Callback, CheckLink (+5 more)

### Community 5 - "Community 5"
Cohesion: 0.09
Nodes (34): call, dispatch, finding, identity, result, review, reviewState, side (+26 more)

### Community 6 - "Community 6"
Cohesion: 0.09
Nodes (20): Hook(), scanLesson(), addCase(), ValidProposalText(), SearchTerms(), searchWords(), explainRepair(), trim() (+12 more)

### Community 7 - "Community 7"
Cohesion: 0.09
Nodes (23): Value, Entry, Event, Scope, ingest(), Conversation(), Decode(), digest() (+15 more)

### Community 8 - "Community 8"
Cohesion: 0.15
Nodes (21): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+13 more)

### Community 9 - "Community 9"
Cohesion: 0.13
Nodes (19): phase, session, Launch, LayoutChannel, Root, Route, desktopFields(), original() (+11 more)

### Community 10 - "Community 10"
Cohesion: 0.13
Nodes (13): exchangeRecord, Monitor, Provider, Report, Service, source, healthCommand(), printHealth() (+5 more)

### Community 11 - "Community 11"
Cohesion: 0.18
Nodes (13): Adapter, Adapter, details, blocks(), gap(), model(), reply(), Filter() (+5 more)

### Community 12 - "Community 12"
Cohesion: 0.15
Nodes (10): stage, turn, operation(), clientFrame(), codexEnvironment(), observe(), returned(), delegated() (+2 more)

### Community 13 - "Community 13"
Cohesion: 0.15
Nodes (4): host, runWriter(), runWriter(), pendingCall

### Community 14 - "Community 14"
Cohesion: 0.17
Nodes (10): available(), failureRule(), Head(), objectID(), baseline, Condition, Production, Receipt (+2 more)

### Community 15 - "Community 15"
Cohesion: 0.17
Nodes (10): codexPatch, desktopLookup(), validCodexPatchTools(), localDesktopRequest(), respond(), sendEvents(), countRequest(), toolReply() (+2 more)

### Community 16 - "Community 16"
Cohesion: 0.17
Nodes (14): failure(), only(), protocolString(), requestID(), success(), listTools(), parseLookup(), structured() (+6 more)

### Community 18 - "Community 18"
Cohesion: 0.09
Nodes (23): exercise(), shortWait(), waitForLock(), loadPermission(), suspendEnrollment(), Open(), openJournal(), private() (+15 more)

### Community 20 - "Community 20"
Cohesion: 0.13
Nodes (17): Source, matched(), pending(), ClaudeCode(), CodexCLI(), Fixture(), Imported(), demoDrafts() (+9 more)

### Community 21 - "Community 21"
Cohesion: 0.18
Nodes (15): report, sessionOutput, display(), printReturnIssues(), printTrace(), attemptLabel(), label(), DesktopRecovery (+7 more)

### Community 22 - "Community 22"
Cohesion: 0.26
Nodes (6): readLine(), Watch(), Adapter, Notify, Source, watcher

### Community 23 - "Community 23"
Cohesion: 0.25
Nodes (11): Assignment, Frozen, Inventory, Pilot, Protocol, Schedule, Slot, Study (+3 more)

### Community 24 - "Community 24"
Cohesion: 0.17
Nodes (10): Audit, BlindScore, Comparison, ComparisonInput, Mark, StudyReport, Witness, Write (+2 more)

### Community 25 - "Community 25"
Cohesion: 0.33
Nodes (9): ArtifactPath(), readInventory(), ExpectedWorkspace(), sample(), Workspace(), workspace(), FileChange, Identity (+1 more)

### Community 26 - "Community 26"
Cohesion: 0.09
Nodes (23): DesktopRunner, localClient, sampleRepo, newPatch(), findClient(), Run(), token(), Learn() (+15 more)

### Community 27 - "Community 27"
Cohesion: 0.11
Nodes (4): registryConn, registryConnector, registryTx, sqliteConn

### Community 28 - "Community 28"
Cohesion: 0.73
Nodes (4): projection, turn, command(), mark()

### Community 31 - "Community 31"
Cohesion: 0.18
Nodes (12): export, decodeSeed(), inWindow(), readExport(), readSeedReview(), SeedReader(), alias(), HistoryScope() (+4 more)

### Community 32 - "Community 32"
Cohesion: 0.32
Nodes (6): hook, decodeHook(), readHook(), readFrames(), Serve(), frame

### Community 35 - "Community 35"
Cohesion: 0.80
Nodes (4): desktopID(), desktopThread(), SignedDesktopStart(), suggestionBeforeSend()

## Knowledge Gaps
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 6` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 14`, `Community 18`, `Community 19`, `Community 20`, `Community 25`, `Community 26`, `Community 31`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.13360323886639677 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 3` to `Community 1`, `Community 6`, `Community 23`, `Community 24`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.10365853658536585 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 4` to `Community 0`, `Community 2`, `Community 5`, `Community 6`, `Community 7`, `Community 9`, `Community 14`, `Community 20`, `Community 26`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.13105413105413105 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.09679370840895342 - nodes in this community are weakly interconnected._