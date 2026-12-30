# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 828 nodes · 5014 edges · 20 communities (15 shown, 5 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 748 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `66b82fc2`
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

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 109 edges
2. `Session` - 72 edges
3. `available()` - 34 edges
4. `Source` - 33 edges
5. `Fields` - 29 edges
6. `run()` - 24 edges
7. `Entry` - 20 edges
8. `Condition` - 19 edges
9. `Outcome` - 19 edges
10. `Live()` - 19 edges

## Surprising Connections (you probably didn't know these)
- `awaitStartup()` --calls--> `lookup`  [INFERRED]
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

## Communities (20 total, 5 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (49): hook, Adapter, use, Adapter, details, projection, turn, Value (+41 more)

### Community 2 - "Community 2"
Cohesion: 0.06
Nodes (64): evidenceArgs, report, sessionOutput, main(), run(), Scope, captureCommand(), hookSettings() (+56 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (25): Entry, Event, Decode(), digest(), appendObservation(), args(), readEntries(), permitted() (+17 more)

### Community 4 - "Community 4"
Cohesion: 0.10
Nodes (27): Compare(), loadPermission(), suspendEnrollment(), addCase(), retire(), ArtifactPath(), InspectAnchor(), gitCommand() (+19 more)

### Community 5 - "Community 5"
Cohesion: 0.10
Nodes (14): Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), trim(), visibleReview(), Checkout (+6 more)

### Community 6 - "Community 6"
Cohesion: 0.08
Nodes (25): Launch, LayoutChannel, Root, Route, match(), phrase(), Start(), renderEnvelope() (+17 more)

### Community 7 - "Community 7"
Cohesion: 0.08
Nodes (39): call, dispatch, finding, identity, result, review, reviewState, side (+31 more)

### Community 8 - "Community 8"
Cohesion: 0.09
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 9 - "Community 9"
Cohesion: 0.08
Nodes (23): exchangeRecord, export, Monitor, Provider, Report, Service, source, healthCommand() (+15 more)

### Community 10 - "Community 10"
Cohesion: 0.10
Nodes (18): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, Count, Metrics (+10 more)

### Community 11 - "Community 11"
Cohesion: 0.15
Nodes (9): Live(), available(), cleanHandoffFacts(), handoffClient(), alias(), HistoryScope(), HandoffSource, Launch (+1 more)

### Community 12 - "Community 12"
Cohesion: 0.15
Nodes (11): Source, Hook(), operation(), toolError(), ClaudeCode(), CodexCLI(), Fixture(), desktopSource() (+3 more)

### Community 13 - "Community 13"
Cohesion: 0.14
Nodes (7): DesktopHook(), awaitStartup(), DesktopMarker(), Attempt, DesktopSignal, PromptStatus, PromptVersion

### Community 14 - "Community 14"
Cohesion: 0.23
Nodes (7): failureRule(), Head(), objectID(), baseline, Condition, Receipt, Commit

### Community 15 - "Community 15"
Cohesion: 0.50
Nodes (4): explainRepair(), Application, Case, RepairDetail

## Knowledge Gaps
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 5` to `Community 0`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 14`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05302464525765497 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 3` to `Community 0`, `Community 1`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 11`, `Community 12`, `Community 13`, `Community 15`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.05582603050957481 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 1` to `Community 4`, `Community 5`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.0880281690140845 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.09800362976406533 - nodes in this community are weakly interconnected._