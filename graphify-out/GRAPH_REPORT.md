# Graph Report - project-lore  (2027-01-01)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 995 nodes · 6146 edges · 37 communities (31 shown, 6 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 883 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `7014b238`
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
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go
- `newPatch()` --calls--> `token()`  [INFERRED]
  internal/connection/codex_patch.go → internal/connection/host.go
- `Run()` --calls--> `sample()`  [INFERRED]
  internal/connection/host.go → internal/connection/sample.go
- `SearchTerms()` --calls--> `ValidProposalText()`  [INFERRED]
  internal/journal/recall.go → internal/journal/proposal.go

## Import Cycles
- None detected.

## Communities (37 total, 6 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.08
Nodes (25): Entry, Event, Decode(), digest(), cleanHandoffFacts(), appendObservation(), args(), readEntries() (+17 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (34): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+26 more)

### Community 3 - "Community 3"
Cohesion: 0.10
Nodes (13): sample(), scanLesson(), ValidProposalText(), trim(), visibleReview(), Checkout, Draft, Lesson (+5 more)

### Community 4 - "Community 4"
Cohesion: 0.11
Nodes (25): loadPermission(), suspendEnrollment(), retire(), ArtifactPath(), DesktopMarker(), InspectAnchor(), gitCommand(), Inspect() (+17 more)

### Community 5 - "Community 5"
Cohesion: 0.08
Nodes (39): call, dispatch, finding, identity, result, review, reviewState, side (+31 more)

### Community 6 - "Community 6"
Cohesion: 0.09
Nodes (30): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+22 more)

### Community 7 - "Community 7"
Cohesion: 0.05
Nodes (29): DesktopRunner, localClient, sampleRepo, Scope, exercise(), ingest(), findClient(), Run() (+21 more)

### Community 8 - "Community 8"
Cohesion: 0.13
Nodes (17): host, LayoutChannel, Root, Route, match(), phrase(), Start(), renderEnvelope() (+9 more)

### Community 9 - "Community 9"
Cohesion: 0.15
Nodes (9): Hook(), awaitCallback(), validKey(), Callback, DesktopSignal, Sender, Settlement, terminalProof (+1 more)

### Community 10 - "Community 10"
Cohesion: 0.13
Nodes (10): codexPatch, nativeOutput, stage, turn, desktopLookup(), newPatch(), validCodexPatchTools(), respond() (+2 more)

### Community 11 - "Community 11"
Cohesion: 0.10
Nodes (17): phase, session, Launch, desktopFields(), desktopThread(), SignedDesktopStart(), command(), condition() (+9 more)

### Community 12 - "Community 12"
Cohesion: 0.20
Nodes (13): Adapter, use, blocks(), gap(), reply(), operation(), SearchTerms(), searchWords() (+5 more)

### Community 13 - "Community 13"
Cohesion: 0.12
Nodes (17): failure(), only(), protocolString(), requestID(), success(), readFrames(), listTools(), structured() (+9 more)

### Community 14 - "Community 14"
Cohesion: 0.15
Nodes (8): DesktopHook(), operation(), toolError(), Live(), handoffClient(), Handoff, HandoffSource, Launch

### Community 15 - "Community 15"
Cohesion: 0.17
Nodes (30): captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand(), enrollmentCommand(), evidenceCommand(), identifier() (+22 more)

### Community 16 - "Community 16"
Cohesion: 0.27
Nodes (7): Adapter, details, Value, model(), Conversation(), Filter(), hasLongValue()

### Community 17 - "Community 17"
Cohesion: 0.17
Nodes (9): Source, ClaudeCode(), CodexCLI(), Fixture(), desktopSource(), fingerprint(), Imported(), History (+1 more)

### Community 18 - "Community 18"
Cohesion: 0.22
Nodes (7): readLine(), Watch(), Adapter, Notify, Recorder, Source, watcher

### Community 19 - "Community 19"
Cohesion: 0.12
Nodes (13): uiCommand(), localDesktopRequest(), attemptLabel(), label(), recent(), Local(), readDecision(), writeReview() (+5 more)

### Community 20 - "Community 20"
Cohesion: 0.22
Nodes (10): Monitor, Provider, Report, Service, source, healthCommand(), printHealth(), incidents() (+2 more)

### Community 21 - "Community 21"
Cohesion: 0.20
Nodes (13): report, sessionOutput, display(), printReturnIssues(), printTrace(), DesktopRecovery, DesktopReport, Call (+5 more)

### Community 22 - "Community 22"
Cohesion: 0.21
Nodes (9): available(), failureRule(), Head(), objectID(), baseline, Condition, Production, Verification (+1 more)

### Community 23 - "Community 23"
Cohesion: 0.29
Nodes (3): addCase(), alias(), applicationPlan

### Community 24 - "Community 24"
Cohesion: 0.40
Nodes (4): exchangeRecord, export, HistoryScope(), SeedScope

### Community 25 - "Community 25"
Cohesion: 0.73
Nodes (4): projection, turn, command(), mark()

### Community 26 - "Community 26"
Cohesion: 0.40
Nodes (4): evidenceArgs, printCheck(), printDrafts(), Receipt

### Community 27 - "Community 27"
Cohesion: 0.15
Nodes (6): clientFrame(), codexEnvironment(), countRequest(), observe(), DesktopTurn, FirstRequest

### Community 28 - "Community 28"
Cohesion: 1.00
Nodes (3): hook, decodeHook(), readHook()

### Community 31 - "Community 31"
Cohesion: 0.67
Nodes (3): printUsageReport(), LessonStatus, Usage

### Community 32 - "Community 32"
Cohesion: 0.67
Nodes (3): main(), run(), Run()

### Community 36 - "Community 36"
Cohesion: 0.50
Nodes (4): explainRepair(), Application, Case, RepairDetail

## Knowledge Gaps
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 3` to `Community 0`, `Community 1`, `Community 4`, `Community 5`, `Community 6`, `Community 8`, `Community 9`, `Community 11`, `Community 14`, `Community 15`, `Community 17`, `Community 19`, `Community 22`, `Community 23`, `Community 27`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.08088531187122737 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 15` to `Community 2`, `Community 4`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.06885245901639345 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 1` to `Community 0`, `Community 3`, `Community 4`, `Community 5`, `Community 8`, `Community 9`, `Community 14`, `Community 17`, `Community 18`, `Community 23`, `Community 36`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.1038961038961039 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.10629251700680271 - nodes in this community are weakly interconnected._