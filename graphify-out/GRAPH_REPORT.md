# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 856 nodes · 5105 edges · 22 communities (16 shown, 6 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 765 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `19fa2da2`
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

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 109 edges
2. `Session` - 72 edges
3. `available()` - 34 edges
4. `Source` - 33 edges
5. `Fields` - 29 edges
6. `run()` - 25 edges
7. `Entry` - 20 edges
8. `Condition` - 19 edges
9. `Outcome` - 19 edges
10. `validKey()` - 19 edges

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

## Communities (22 total, 6 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.06
Nodes (49): hook, Adapter, use, Adapter, details, projection, turn, Value (+41 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (52): evidenceArgs, report, main(), run(), Scope, captureCommand(), hookSettings(), writeHookSettings() (+44 more)

### Community 3 - "Community 3"
Cohesion: 0.06
Nodes (42): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+34 more)

### Community 4 - "Community 4"
Cohesion: 0.08
Nodes (24): Entry, Event, Decode(), digest(), appendObservation(), args(), readEntries(), permitted() (+16 more)

### Community 5 - "Community 5"
Cohesion: 0.07
Nodes (33): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, ComparisonInput, Count (+25 more)

### Community 6 - "Community 6"
Cohesion: 0.17
Nodes (9): Live(), available(), cleanHandoffFacts(), handoffClient(), alias(), HistoryScope(), Handoff, HandoffSource (+1 more)

### Community 7 - "Community 7"
Cohesion: 0.09
Nodes (36): call, dispatch, exchangeRecord, export, finding, identity, result, review (+28 more)

### Community 8 - "Community 8"
Cohesion: 0.10
Nodes (17): suspendEnrollment(), scanLesson(), failureRule(), addCase(), ValidProposalText(), SearchTerms(), searchWords(), trim() (+9 more)

### Community 9 - "Community 9"
Cohesion: 0.06
Nodes (33): sessionOutput, Monitor, Provider, Report, Service, source, healthCommand(), printHealth() (+25 more)

### Community 10 - "Community 10"
Cohesion: 0.12
Nodes (18): Launch, LayoutChannel, Root, Route, match(), phrase(), Start(), renderEnvelope() (+10 more)

### Community 11 - "Community 11"
Cohesion: 0.18
Nodes (9): Source, Hook(), operation(), toolError(), ClaudeCode(), CodexCLI(), Fixture(), Imported() (+1 more)

### Community 12 - "Community 12"
Cohesion: 0.12
Nodes (10): DesktopHook(), awaitStartup(), desktopSource(), DesktopMarker(), Attempt, DesktopSignal, PromptStatus, PromptVersion (+2 more)

### Community 13 - "Community 13"
Cohesion: 0.21
Nodes (9): Eligible(), explainRepair(), writeBinding(), Application, Case, CheckLink, Draft, RepairDetail (+1 more)

### Community 14 - "Community 14"
Cohesion: 0.31
Nodes (9): differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), Exchange, Imported, Message, SeedHistory (+1 more)

### Community 15 - "Community 15"
Cohesion: 0.47
Nodes (4): Sender, Settlement, terminalProof, writePlan

### Community 16 - "Community 16"
Cohesion: 0.19
Nodes (11): ArtifactPath(), objectID(), gitCommand(), ExpectedWorkspace(), inventory(), sample(), Workspace(), workspace() (+3 more)

## Knowledge Gaps
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 8` to `Community 0`, `Community 2`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 16`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05616161616161616 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 2` to `Community 5`, `Community 12`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.07355769230769231 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 4` to `Community 0`, `Community 1`, `Community 6`, `Community 7`, `Community 8`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 15`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.05775803144224197 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08175438596491227 - nodes in this community are weakly interconnected._