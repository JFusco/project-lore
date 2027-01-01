# Graph Report - project-lore  (2027-01-01)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 991 nodes · 6130 edges · 38 communities (29 shown, 9 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 880 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2d107428`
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
- `run()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `DesktopHook()` --calls--> `readHook()`  [INFERRED]
  internal/capture/desktop.go → internal/capture/hook.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `snapshot()` --calls--> `condition()`  [INFERRED]
  internal/connection/worker.go → internal/connection/sample.go

## Import Cycles
- None detected.

## Communities (38 total, 9 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.07
Nodes (23): Entry, Event, Decode(), Fixture(), digest(), awaitCallback(), cleanHandoffFacts(), appendObservation() (+15 more)

### Community 2 - "Community 2"
Cohesion: 0.09
Nodes (25): Run(), LearnDesktop(), matched(), sample(), loadPermission(), suspendEnrollment(), scanLesson(), addCase() (+17 more)

### Community 3 - "Community 3"
Cohesion: 0.06
Nodes (40): exchangeRecord, export, sessionOutput, Monitor, Provider, Report, Service, source (+32 more)

### Community 4 - "Community 4"
Cohesion: 0.08
Nodes (42): call, dispatch, finding, identity, result, review, reviewState, side (+34 more)

### Community 5 - "Community 5"
Cohesion: 0.19
Nodes (10): ClaudeCode(), failureRule(), Head(), objectID(), gitCommand(), inventory(), baseline, Condition (+2 more)

### Community 6 - "Community 6"
Cohesion: 0.19
Nodes (9): available(), handoffClient(), Handoff, HandoffSource, Launch, Sender, Settlement, terminalProof (+1 more)

### Community 7 - "Community 7"
Cohesion: 0.10
Nodes (25): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+17 more)

### Community 8 - "Community 8"
Cohesion: 0.13
Nodes (35): evidenceArgs, captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand(), printCheck(), printDrafts() (+27 more)

### Community 9 - "Community 9"
Cohesion: 0.14
Nodes (13): LayoutChannel, Route, original(), match(), native(), phrase(), Start(), renderEnvelope() (+5 more)

### Community 10 - "Community 10"
Cohesion: 0.60
Nodes (3): readFrames(), Serve(), frame

### Community 11 - "Community 11"
Cohesion: 0.09
Nodes (16): Source, DesktopHook(), Hook(), operation(), toolError(), CodexCLI(), Live(), desktopSource() (+8 more)

### Community 12 - "Community 12"
Cohesion: 0.18
Nodes (9): phase, session, stage, turn, clientFrame(), codexEnvironment(), observe(), condition() (+1 more)

### Community 13 - "Community 13"
Cohesion: 0.05
Nodes (44): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+36 more)

### Community 14 - "Community 14"
Cohesion: 0.14
Nodes (8): DesktopRunner, host, localClient, Root, findClient(), Learn(), FirstRequest, pendingCall

### Community 15 - "Community 15"
Cohesion: 0.15
Nodes (11): InspectAnchor(), physical(), applicationPlan, DesktopTurn, Edit, NativeEdit, Production, repairCheck (+3 more)

### Community 16 - "Community 16"
Cohesion: 0.14
Nodes (13): comparisonReport, Batch, Count, Metrics, Pair, Report, displayComparison(), rate() (+5 more)

### Community 17 - "Community 17"
Cohesion: 0.21
Nodes (8): localDesktopRequest(), respond(), sendEvents(), countRequest(), toolReply(), readDecision(), writeReview(), Decision

### Community 18 - "Community 18"
Cohesion: 0.25
Nodes (7): Assignment, Audit, BlindScore, Comparison, Pilot, Protocol, Register()

### Community 19 - "Community 19"
Cohesion: 0.33
Nodes (4): Launch, command(), runWriter(), runWriter()

### Community 20 - "Community 20"
Cohesion: 0.15
Nodes (11): Scope, exercise(), ingest(), shortWait(), waitForLock(), Open(), openJournal(), private() (+3 more)

### Community 21 - "Community 21"
Cohesion: 0.13
Nodes (10): codexPatch, nativeOutput, desktopLookup(), newPatch(), validCodexPatchTools(), token(), delegated(), snapshot() (+2 more)

### Community 22 - "Community 22"
Cohesion: 0.23
Nodes (12): ComparisonInput, Frozen, Inventory, Schedule, Slot, Study, StudyReport, Witness (+4 more)

### Community 23 - "Community 23"
Cohesion: 0.13
Nodes (3): registryConn, registryTx, sqliteConn

### Community 24 - "Community 24"
Cohesion: 0.23
Nodes (11): HistoryScope(), ArtifactPath(), DesktopMarker(), readInventory(), ExpectedWorkspace(), sample(), Workspace(), workspace() (+3 more)

### Community 25 - "Community 25"
Cohesion: 0.48
Nodes (4): Mark, Write, decode(), Observation

### Community 26 - "Community 26"
Cohesion: 0.70
Nodes (4): report, display(), printReturnIssues(), printTrace()

### Community 29 - "Community 29"
Cohesion: 0.43
Nodes (5): Eligible(), explainRepair(), Application, Case, Draft

### Community 31 - "Community 31"
Cohesion: 0.52
Nodes (4): matches(), checkpoint, Progress, Receiver

### Community 37 - "Community 37"
Cohesion: 1.00
Nodes (3): hook, decodeHook(), readHook()

## Knowledge Gaps
- **9 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 2` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 12`, `Community 15`, `Community 21`, `Community 24`, `Community 29`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.07478991596638655 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 22` to `Community 2`, `Community 8`, `Community 25`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.09104938271604938 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 1` to `Community 0`, `Community 2`, `Community 4`, `Community 6`, `Community 9`, `Community 11`, `Community 13`, `Community 15`, `Community 31`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.056107539450613676 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.07616892911010557 - nodes in this community are weakly interconnected._