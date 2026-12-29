# Graph Report - project-lore  (2026-12-29)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 737 nodes · 4303 edges · 26 communities (22 shown, 4 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 640 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3198c471`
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

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 99 edges
2. `Session` - 59 edges
3. `available()` - 32 edges
4. `Source` - 31 edges
5. `Fields` - 28 edges
6. `run()` - 24 edges
7. `Condition` - 19 edges
8. `Entry` - 18 edges
9. `Inspect()` - 18 edges
10. `Value` - 17 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `parseLookup()` --calls--> `only()`  [INFERRED]
  internal/mcp/tools.go → internal/mcp/protocol.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `Run()` --calls--> `witness()`  [INFERRED]
  internal/repair/controller.go → internal/repair/witness.go
- `witness()` --calls--> `matches()`  [INFERRED]
  internal/repair/witness.go → internal/journal/receiver.go

## Import Cycles
- None detected.

## Communities (26 total, 4 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.07
Nodes (32): Adapter, use, Adapter, details, projection, turn, Value, Root (+24 more)

### Community 2 - "Community 2"
Cohesion: 0.08
Nodes (49): evidenceArgs, report, main(), captureCommand(), hookSettings(), desktopCommand(), printCheck(), printDrafts() (+41 more)

### Community 3 - "Community 3"
Cohesion: 0.08
Nodes (33): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+25 more)

### Community 4 - "Community 4"
Cohesion: 0.17
Nodes (11): loadPermission(), retire(), InspectAnchor(), Inspect(), key(), physical(), Enrollment, Options (+3 more)

### Community 5 - "Community 5"
Cohesion: 0.11
Nodes (30): call, dispatch, finding, identity, result, review, reviewState, side (+22 more)

### Community 6 - "Community 6"
Cohesion: 0.17
Nodes (11): export, Hook(), HistoryScope(), DesktopMarker(), Checkout, SeedBatch, SeedHistory, SeedReader (+3 more)

### Community 7 - "Community 7"
Cohesion: 0.11
Nodes (21): Launch, Route, match(), phrase(), Start(), available(), renderEnvelope(), handoffClient() (+13 more)

### Community 8 - "Community 8"
Cohesion: 0.13
Nodes (11): exchangeRecord, Monitor, Provider, Report, Service, source, incidents(), summary() (+3 more)

### Community 9 - "Community 9"
Cohesion: 0.26
Nodes (4): Source, Fixture(), reservation, Session

### Community 10 - "Community 10"
Cohesion: 0.36
Nodes (5): Local(), readDecision(), writeReview(), ReviewDetail, App

### Community 11 - "Community 11"
Cohesion: 0.16
Nodes (12): failureRule(), ArtifactPath(), Head(), objectID(), gitCommand(), inventory(), sample(), workingFile() (+4 more)

### Community 12 - "Community 12"
Cohesion: 0.10
Nodes (25): sessionOutput, Entry, ClaudeCode(), CodexCLI(), explainRepair(), Imported(), Build(), command() (+17 more)

### Community 13 - "Community 13"
Cohesion: 0.14
Nodes (10): suspendEnrollment(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), trim(), Decision, Draft (+2 more)

### Community 14 - "Community 14"
Cohesion: 0.26
Nodes (8): Event, permitted(), fingerprint(), validKey(), Callback, LiveRef, Reference, streamKeys

### Community 15 - "Community 15"
Cohesion: 0.23
Nodes (7): Scope, Decode(), digest(), appendObservation(), args(), readEntries(), querier

### Community 16 - "Community 16"
Cohesion: 0.40
Nodes (3): operation(), Live(), cleanHandoffFacts()

### Community 17 - "Community 17"
Cohesion: 0.50
Nodes (3): Edit, Production, Verification

### Community 18 - "Community 18"
Cohesion: 0.16
Nodes (7): desktopSource(), Attempt, DesktopRecovery, Dispatch, Exchange, PromptStatus, PromptVersion

### Community 19 - "Community 19"
Cohesion: 0.23
Nodes (3): Eligible(), authorized(), writeBinding()

### Community 20 - "Community 20"
Cohesion: 0.20
Nodes (7): addCase(), alias(), Run(), Repair, RepairPlan, Commit, Launch

### Community 21 - "Community 21"
Cohesion: 0.47
Nodes (6): differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), Imported, Message

### Community 25 - "Community 25"
Cohesion: 0.13
Nodes (18): hook, failure(), only(), protocolString(), requestID(), success(), readFrames(), listTools() (+10 more)

## Knowledge Gaps
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 6` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 5`, `Community 7`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 16`, `Community 17`, `Community 18`, `Community 19`, `Community 20`?**
  _High betweenness centrality (0.054) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.07205452775073028 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 9` to `Community 0`, `Community 1`, `Community 5`, `Community 6`, `Community 7`, `Community 12`, `Community 13`, `Community 14`, `Community 15`, `Community 18`, `Community 19`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.0822746521476104 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 25` to `Community 13`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.07541478129713423 - nodes in this community are weakly interconnected._
- **Should `Community 5` be split into smaller, more focused modules?**
  _Cohesion score 0.10668563300142248 - nodes in this community are weakly interconnected._