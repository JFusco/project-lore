# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 882 nodes · 5155 edges · 21 communities (15 shown, 6 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 772 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `387aac49`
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

## Communities (21 total, 6 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (51): hook, Adapter, use, Adapter, details, projection, turn, Value (+43 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (26): Entry, Event, Decode(), digest(), awaitCallback(), desktopSource(), appendObservation(), args() (+18 more)

### Community 3 - "Community 3"
Cohesion: 0.06
Nodes (67): evidenceArgs, report, sessionOutput, main(), run(), Scope, captureCommand(), hookSettings() (+59 more)

### Community 4 - "Community 4"
Cohesion: 0.07
Nodes (33): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+25 more)

### Community 5 - "Community 5"
Cohesion: 0.07
Nodes (34): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+26 more)

### Community 6 - "Community 6"
Cohesion: 0.12
Nodes (12): DesktopHook(), Hook(), operation(), toolError(), Live(), available(), handoffClient(), validKey() (+4 more)

### Community 7 - "Community 7"
Cohesion: 0.08
Nodes (41): call, dispatch, finding, identity, result, review, reviewState, side (+33 more)

### Community 8 - "Community 8"
Cohesion: 0.07
Nodes (26): exchangeRecord, export, Monitor, Provider, Report, Service, source, healthCommand() (+18 more)

### Community 9 - "Community 9"
Cohesion: 0.12
Nodes (18): ClaudeCode(), failureRule(), ArtifactPath(), Head(), DesktopMarker(), gitCommand(), ExpectedWorkspace(), inventory() (+10 more)

### Community 10 - "Community 10"
Cohesion: 0.10
Nodes (15): Eligible(), scanLesson(), ValidProposalText(), explainRepair(), visibleReview(), summarize(), Application, Case (+7 more)

### Community 11 - "Community 11"
Cohesion: 0.16
Nodes (15): loadPermission(), suspendEnrollment(), addCase(), alias(), retire(), trim(), InspectAnchor(), Inspect() (+7 more)

### Community 12 - "Community 12"
Cohesion: 0.12
Nodes (16): Launch, LayoutChannel, Root, Route, match(), phrase(), Start(), renderEnvelope() (+8 more)

### Community 13 - "Community 13"
Cohesion: 0.10
Nodes (6): shortWait(), waitForLock(), registryConn, registryConnector, registryTx, sqliteConn

### Community 14 - "Community 14"
Cohesion: 0.22
Nodes (7): matches(), Handoff, Progress, Sender, Settlement, terminalProof, writePlan

### Community 15 - "Community 15"
Cohesion: 0.32
Nodes (4): Source, CodexCLI(), Fixture(), Imported()

## Knowledge Gaps
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 6` to `Community 0`, `Community 2`, `Community 3`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.053958177744585514 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 3` to `Community 4`, `Community 11`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.07497741644083107 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 2` to `Community 0`, `Community 1`, `Community 6`, `Community 7`, `Community 10`, `Community 11`, `Community 12`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.07062146892655367 - nodes in this community are weakly interconnected._