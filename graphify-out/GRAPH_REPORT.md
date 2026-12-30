# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 887 nodes · 5185 edges · 24 communities (17 shown, 7 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 774 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e052b7f6`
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

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 109 edges
2. `Session` - 73 edges
3. `available()` - 34 edges
4. `Source` - 33 edges
5. `Fields` - 29 edges
6. `run()` - 25 edges
7. `Entry` - 20 edges
8. `Live()` - 20 edges
9. `Condition` - 19 edges
10. `Outcome` - 19 edges

## Surprising Connections (you probably didn't know these)
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `DesktopHook()` --calls--> `readHook()`  [INFERRED]
  internal/capture/desktop.go → internal/capture/hook.go
- `original()` --calls--> `identifier()`  [INFERRED]
  internal/delivery/layout.go → internal/cli/evidence.go
- `Start()` --calls--> `original()`  [INFERRED]
  internal/delivery/root.go → internal/delivery/layout.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go

## Import Cycles
- None detected.

## Communities (24 total, 7 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (51): hook, Adapter, use, Adapter, details, projection, turn, Value (+43 more)

### Community 2 - "Community 2"
Cohesion: 0.06
Nodes (38): Scope, exercise(), ingest(), shortWait(), waitForLock(), loadPermission(), suspendEnrollment(), Open() (+30 more)

### Community 3 - "Community 3"
Cohesion: 0.10
Nodes (19): Entry, Event, Decode(), digest(), appendObservation(), args(), readEntries(), permitted() (+11 more)

### Community 4 - "Community 4"
Cohesion: 0.07
Nodes (33): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+25 more)

### Community 5 - "Community 5"
Cohesion: 0.08
Nodes (52): report, sessionOutput, main(), run(), captureCommand(), hookSettings(), writeHookSettings(), desktopCommand() (+44 more)

### Community 6 - "Community 6"
Cohesion: 0.08
Nodes (39): call, dispatch, finding, identity, result, review, reviewState, side (+31 more)

### Community 7 - "Community 7"
Cohesion: 0.08
Nodes (23): exchangeRecord, export, Monitor, Provider, Report, Service, source, healthCommand() (+15 more)

### Community 8 - "Community 8"
Cohesion: 0.09
Nodes (30): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+22 more)

### Community 9 - "Community 9"
Cohesion: 0.14
Nodes (11): DesktopHook(), Hook(), operation(), toolError(), Live(), awaitCallback(), handoffClient(), alias() (+3 more)

### Community 10 - "Community 10"
Cohesion: 0.13
Nodes (12): available(), cleanHandoffFacts(), matches(), checkpoint, Handoff, HandoffSource, Launch, Progress (+4 more)

### Community 11 - "Community 11"
Cohesion: 0.12
Nodes (14): Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), visibleReview(), writeBinding(), Checkout (+6 more)

### Community 12 - "Community 12"
Cohesion: 0.16
Nodes (8): Source, ClaudeCode(), CodexCLI(), Fixture(), Imported(), recent(), Local(), History

### Community 13 - "Community 13"
Cohesion: 0.13
Nodes (15): Launch, LayoutChannel, Root, Route, match(), phrase(), Start(), renderEnvelope() (+7 more)

### Community 14 - "Community 14"
Cohesion: 0.17
Nodes (9): evidenceArgs, failureRule(), addCase(), Head(), applicationPlan, baseline, Condition, Receipt (+1 more)

### Community 15 - "Community 15"
Cohesion: 0.11
Nodes (4): registryConn, registryConnector, registryTx, sqliteConn

### Community 22 - "Community 22"
Cohesion: 0.20
Nodes (7): desktopSource(), authorized(), retire(), DesktopMarker(), Attempt, PromptStatus, PromptVersion

### Community 23 - "Community 23"
Cohesion: 0.22
Nodes (8): explainRepair(), Application, Case, CheckLink, RepairDetail, SeedHistory, Page, session

## Knowledge Gaps
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 11` to `Community 0`, `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 12`, `Community 13`, `Community 14`, `Community 22`, `Community 23`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05313131313131313 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 5` to `Community 4`, `Community 22`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.0590990990990991 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 3` to `Community 0`, `Community 1`, `Community 6`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 22`, `Community 23`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.10112994350282486 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.07062146892655367 - nodes in this community are weakly interconnected._