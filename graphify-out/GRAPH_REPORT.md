# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 814 nodes · 4906 edges · 29 communities (21 shown, 8 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 730 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1b93fe63`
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

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 108 edges
2. `Session` - 69 edges
3. `Source` - 33 edges
4. `available()` - 33 edges
5. `Fields` - 29 edges
6. `run()` - 24 edges
7. `Entry` - 20 edges
8. `Condition` - 19 edges
9. `Outcome` - 19 edges
10. `Live()` - 19 edges

## Surprising Connections (you probably didn't know these)
- `awaitStartup()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `original()` --calls--> `identifier()`  [INFERRED]
  internal/delivery/layout.go → internal/cli/evidence.go
- `Start()` --calls--> `original()`  [INFERRED]
  internal/delivery/root.go → internal/delivery/layout.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `DesktopMarker()` --calls--> `Head()`  [INFERRED]
  internal/project/desktop.go → internal/project/artifact.go

## Import Cycles
- None detected.

## Communities (29 total, 8 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.07
Nodes (42): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+34 more)

### Community 2 - "Community 2"
Cohesion: 0.06
Nodes (59): hook, evidenceArgs, report, main(), run(), Scope, decodeHook(), readHook() (+51 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 4 - "Community 4"
Cohesion: 0.08
Nodes (21): exchangeRecord, export, Monitor, Provider, Report, Service, source, incidents() (+13 more)

### Community 5 - "Community 5"
Cohesion: 0.10
Nodes (14): Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), explainRepair(), visibleReview(), writeBinding() (+6 more)

### Community 6 - "Community 6"
Cohesion: 0.10
Nodes (31): call, dispatch, finding, identity, result, review, reviewState, side (+23 more)

### Community 7 - "Community 7"
Cohesion: 0.11
Nodes (19): Launch, LayoutChannel, Root, Route, match(), phrase(), Start(), renderEnvelope() (+11 more)

### Community 8 - "Community 8"
Cohesion: 0.10
Nodes (19): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, Count, Metrics (+11 more)

### Community 9 - "Community 9"
Cohesion: 0.12
Nodes (7): suspendEnrollment(), addCase(), alias(), trim(), validKey(), applicationPlan, reservation

### Community 10 - "Community 10"
Cohesion: 0.13
Nodes (15): HistoryScope(), objectID(), DesktopMarker(), InspectAnchor(), gitCommand(), Inspect(), key(), physical() (+7 more)

### Community 11 - "Community 11"
Cohesion: 0.17
Nodes (7): Hook(), awaitStartup(), authorized(), SeedBatch, SeedReader, SeedSelection, stdout

### Community 12 - "Community 12"
Cohesion: 0.20
Nodes (8): ClaudeCode(), failureRule(), ArtifactPath(), Head(), baseline, Condition, Receipt, Commit

### Community 13 - "Community 13"
Cohesion: 0.19
Nodes (4): digest(), Callback, Dispatch, Session

### Community 14 - "Community 14"
Cohesion: 0.24
Nodes (7): Live(), available(), cleanHandoffFacts(), handoffClient(), Handoff, HandoffSource, Launch

### Community 15 - "Community 15"
Cohesion: 0.21
Nodes (8): loadPermission(), retire(), Checkout, Enrollment, Options, permission, Registry, registryWrite

### Community 16 - "Community 16"
Cohesion: 0.25
Nodes (10): Entry, Event, Decode(), permitted(), command(), Demo(), summarize(), LiveRef (+2 more)

### Community 17 - "Community 17"
Cohesion: 0.18
Nodes (10): desktopSource(), Application, Attempt, CheckLink, History, PromptStatus, PromptVersion, RepairDetail (+2 more)

### Community 18 - "Community 18"
Cohesion: 0.22
Nodes (11): sessionOutput, attemptLabel(), label(), recent(), DesktopRecovery, DesktopReport, Call, Coverage (+3 more)

### Community 19 - "Community 19"
Cohesion: 0.33
Nodes (4): args(), readEntries(), Build(), querier

### Community 20 - "Community 20"
Cohesion: 0.29
Nodes (6): Source, operation(), toolError(), CodexCLI(), Fixture(), Imported()

### Community 22 - "Community 22"
Cohesion: 0.29
Nodes (8): differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), Exchange, Imported, Message, SeedHistory

## Knowledge Gaps
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 15` to `Community 0`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 17`, `Community 18`, `Community 19`, `Community 21`, `Community 22`?**
  _High betweenness centrality (0.053) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.06835443037974684 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 13` to `Community 0`, `Community 5`, `Community 6`, `Community 7`, `Community 9`, `Community 11`, `Community 14`, `Community 15`, `Community 16`, `Community 17`, `Community 19`, `Community 20`, `Community 21`, `Community 22`, `Community 23`, `Community 26`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.060718252499074414 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 1` to `Community 2`, `Community 5`, `Community 11`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.09292929292929293 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08048780487804878 - nodes in this community are weakly interconnected._