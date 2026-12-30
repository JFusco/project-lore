# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 859 nodes · 5121 edges · 23 communities (16 shown, 7 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 769 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `001fd0ea`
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
- Community 16
- Community 17
- Community 18
- Community 21
- Community 22
- Community 23
- Community 24
- Community 25
- Community 26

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
- `parseLookup()` --calls--> `only()`  [INFERRED]
  internal/mcp/tools.go → internal/mcp/protocol.go

## Import Cycles
- None detected.

## Communities (23 total, 7 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.06
Nodes (54): Adapter, use, sessionOutput, Adapter, details, projection, turn, Value (+46 more)

### Community 2 - "Community 2"
Cohesion: 0.09
Nodes (16): Source, Hook(), Fixture(), digest(), appendObservation(), args(), readEntries(), authorized() (+8 more)

### Community 3 - "Community 3"
Cohesion: 0.07
Nodes (33): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+25 more)

### Community 4 - "Community 4"
Cohesion: 0.08
Nodes (41): call, dispatch, finding, identity, result, review, reviewState, side (+33 more)

### Community 5 - "Community 5"
Cohesion: 0.12
Nodes (11): ClaudeCode(), failureRule(), addCase(), alias(), Head(), baseline, Checkout, Condition (+3 more)

### Community 6 - "Community 6"
Cohesion: 0.06
Nodes (32): exchangeRecord, export, Monitor, Provider, Report, Service, source, healthCommand() (+24 more)

### Community 7 - "Community 7"
Cohesion: 0.09
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 8 - "Community 8"
Cohesion: 0.09
Nodes (23): Launch, LayoutChannel, Root, Route, match(), phrase(), Start(), renderEnvelope() (+15 more)

### Community 9 - "Community 9"
Cohesion: 0.12
Nodes (13): Eligible(), scanLesson(), ValidProposalText(), explainRepair(), visibleReview(), writeBinding(), inventory(), applicationPlan (+5 more)

### Community 10 - "Community 10"
Cohesion: 0.13
Nodes (16): loadPermission(), suspendEnrollment(), retire(), objectID(), InspectAnchor(), gitCommand(), Inspect(), key() (+8 more)

### Community 11 - "Community 11"
Cohesion: 0.07
Nodes (54): evidenceArgs, report, main(), run(), Scope, captureCommand(), hookSettings(), writeHookSettings() (+46 more)

### Community 12 - "Community 12"
Cohesion: 0.12
Nodes (19): hook, decodeHook(), readHook(), failure(), only(), protocolString(), requestID(), success() (+11 more)

### Community 13 - "Community 13"
Cohesion: 0.22
Nodes (7): Live(), available(), cleanHandoffFacts(), handoffClient(), Handoff, HandoffSource, Launch

### Community 16 - "Community 16"
Cohesion: 0.20
Nodes (5): DesktopHook(), operation(), toolError(), awaitCallback(), DesktopSignal

### Community 17 - "Community 17"
Cohesion: 0.26
Nodes (9): ArtifactPath(), DesktopMarker(), ExpectedWorkspace(), sample(), workingFile(), Workspace(), workspace(), FileChange (+1 more)

### Community 18 - "Community 18"
Cohesion: 0.31
Nodes (4): desktopSource(), Attempt, PromptStatus, PromptVersion

## Knowledge Gaps
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 5` to `Community 0`, `Community 2`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 13`, `Community 16`, `Community 17`, `Community 18`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05797979797979798 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 11` to `Community 3`, `Community 9`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.09115805946791862 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 2` to `Community 0`, `Community 1`, `Community 4`, `Community 5`, `Community 8`, `Community 9`, `Community 13`, `Community 16`, `Community 18`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.07062146892655367 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08 - nodes in this community are weakly interconnected._