# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 801 nodes · 4698 edges · 26 communities (20 shown, 6 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 714 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `52c54d53`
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
1. `Checkout` - 108 edges
2. `Session` - 69 edges
3. `Source` - 33 edges
4. `available()` - 33 edges
5. `Fields` - 28 edges
6. `run()` - 24 edges
7. `Entry` - 20 edges
8. `Condition` - 19 edges
9. `Outcome` - 19 edges
10. `Live()` - 19 edges

## Surprising Connections (you probably didn't know these)
- `awaitStartup()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `run()` --calls--> `displayComparison()`  [INFERRED]
  internal/cli/run.go → internal/cli/effectiveness.go
- `Assess()` --calls--> `Contributors()`  [INFERRED]
  internal/evidence/trial.go → internal/evidence/support.go
- `Assess()` --calls--> `Eligible()`  [INFERRED]
  internal/evidence/trial.go → internal/evidence/support.go

## Import Cycles
- None detected.

## Communities (26 total, 6 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.15
Nodes (12): comparisonReport, Batch, Count, Metrics, observation, Pair, Report, displayComparison() (+4 more)

### Community 2 - "Community 2"
Cohesion: 0.09
Nodes (29): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+21 more)

### Community 3 - "Community 3"
Cohesion: 0.07
Nodes (52): evidenceArgs, report, main(), run(), Scope, captureCommand(), hookSettings(), writeHookSettings() (+44 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (17): digest(), awaitStartup(), desktopSource(), appendObservation(), args(), readEntries(), authorized(), validKey() (+9 more)

### Community 5 - "Community 5"
Cohesion: 0.06
Nodes (25): exchangeRecord, export, Monitor, Provider, Report, Service, source, incidents() (+17 more)

### Community 6 - "Community 6"
Cohesion: 0.11
Nodes (31): call, dispatch, finding, identity, result, review, reviewState, side (+23 more)

### Community 7 - "Community 7"
Cohesion: 0.12
Nodes (11): Eligible(), scanLesson(), ValidProposalText(), explainRepair(), trim(), Application, Case, Draft (+3 more)

### Community 8 - "Community 8"
Cohesion: 0.12
Nodes (21): loadPermission(), suspendEnrollment(), retire(), DesktopMarker(), InspectAnchor(), gitCommand(), Inspect(), key() (+13 more)

### Community 9 - "Community 9"
Cohesion: 0.15
Nodes (13): Entry, Event, Source, Decode(), ClaudeCode(), CodexCLI(), Fixture(), permitted() (+5 more)

### Community 10 - "Community 10"
Cohesion: 0.22
Nodes (8): failureRule(), ArtifactPath(), Head(), objectID(), baseline, Condition, Receipt, Commit

### Community 11 - "Community 11"
Cohesion: 0.11
Nodes (22): hook, decodeHook(), readHook(), SearchTerms(), searchWords(), failure(), only(), protocolString() (+14 more)

### Community 12 - "Community 12"
Cohesion: 0.12
Nodes (16): Launch, Root, Route, match(), phrase(), Start(), renderEnvelope(), matches() (+8 more)

### Community 13 - "Community 13"
Cohesion: 0.12
Nodes (24): sessionOutput, differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), Imported(), Build(), attemptLabel() (+16 more)

### Community 14 - "Community 14"
Cohesion: 0.10
Nodes (16): DesktopHook(), Hook(), operation(), toolError(), Live(), available(), cleanHandoffFacts(), handoffClient() (+8 more)

### Community 15 - "Community 15"
Cohesion: 0.25
Nodes (3): addCase(), alias(), applicationPlan

### Community 16 - "Community 16"
Cohesion: 0.22
Nodes (9): Run(), RunPrepared(), Edit, NativeEdit, Repair, repairCheck, RepairPlan, Commit (+1 more)

### Community 21 - "Community 21"
Cohesion: 0.29
Nodes (11): checkExample, checkReport, Change, Check, Effect, Rule, Support, Trial (+3 more)

### Community 22 - "Community 22"
Cohesion: 0.29
Nodes (8): Assignment, Audit, BlindScore, Comparison, Pilot, Protocol, flag(), Register()

### Community 23 - "Community 23"
Cohesion: 0.43
Nodes (6): Outcome, Record, Repair, compare(), Independent(), Contributors()

### Community 24 - "Community 24"
Cohesion: 0.67
Nodes (3): Layout, compact(), FailedLayout()

## Knowledge Gaps
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 14` to `Community 0`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 12`, `Community 13`, `Community 15`, `Community 16`?**
  _High betweenness centrality (0.054) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.14624505928853754 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 4` to `Community 0`, `Community 2`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 12`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.0852359208523592 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 11` to `Community 7`, `Community 8`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.07259615384615385 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08990384615384615 - nodes in this community are weakly interconnected._