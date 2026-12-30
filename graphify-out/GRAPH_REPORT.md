# Graph Report - project-lore  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 802 nodes · 4751 edges · 20 communities (15 shown, 5 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 714 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `56082bc7`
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
- Community 16
- Community 17
- Community 18
- Community 19
- Community 20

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
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `InspectAnchor()` --calls--> `gitCommand()`  [INFERRED]
  internal/project/enrollment.go → internal/project/identity.go
- `sample()` --calls--> `InspectAnchor()`  [INFERRED]
  internal/project/worktree.go → internal/project/enrollment.go
- `run()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go

## Import Cycles
- None detected.

## Communities (20 total, 5 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (47): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+39 more)

### Community 2 - "Community 2"
Cohesion: 0.08
Nodes (16): Source, CodexCLI(), Fixture(), desktopSource(), addCase(), alias(), authorized(), validKey() (+8 more)

### Community 3 - "Community 3"
Cohesion: 0.06
Nodes (59): hook, evidenceArgs, report, main(), run(), Scope, DesktopHook(), decodeHook() (+51 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 5 - "Community 5"
Cohesion: 0.06
Nodes (41): sessionOutput, Entry, Monitor, Provider, Report, Service, source, incidents() (+33 more)

### Community 6 - "Community 6"
Cohesion: 0.10
Nodes (31): call, dispatch, finding, identity, result, review, reviewState, side (+23 more)

### Community 7 - "Community 7"
Cohesion: 0.11
Nodes (15): lockWait(), loadPermission(), suspendEnrollment(), retire(), InspectAnchor(), physical(), applicationPlan, Enrollment (+7 more)

### Community 8 - "Community 8"
Cohesion: 0.13
Nodes (12): Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), explainRepair(), trim(), Case (+4 more)

### Community 9 - "Community 9"
Cohesion: 0.10
Nodes (19): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, Count, Metrics (+11 more)

### Community 10 - "Community 10"
Cohesion: 0.15
Nodes (17): ClaudeCode(), failureRule(), ArtifactPath(), Head(), objectID(), DesktopMarker(), gitCommand(), Inspect() (+9 more)

### Community 11 - "Community 11"
Cohesion: 0.27
Nodes (4): exchangeRecord, export, SeedScope, stdout

### Community 12 - "Community 12"
Cohesion: 0.11
Nodes (17): Launch, Root, Route, match(), phrase(), Start(), renderEnvelope(), matches() (+9 more)

### Community 13 - "Community 13"
Cohesion: 0.11
Nodes (13): Live(), available(), cleanHandoffFacts(), handoffClient(), HistoryScope(), Checkout, Handoff, HandoffSource (+5 more)

### Community 14 - "Community 14"
Cohesion: 0.15
Nodes (12): Event, Decode(), digest(), args(), readEntries(), permitted(), fingerprint(), writeBinding() (+4 more)

### Community 16 - "Community 16"
Cohesion: 0.36
Nodes (7): differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), Exchange, Imported, Message

## Knowledge Gaps
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 13` to `Community 0`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 10`, `Community 12`, `Community 14`?**
  _High betweenness centrality (0.054) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05463544641157434 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 2` to `Community 0`, `Community 1`, `Community 6`, `Community 7`, `Community 8`, `Community 12`, `Community 13`, `Community 14`, `Community 16`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08269394714407502 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 1` to `Community 8`, `Community 10`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.06316590563165905 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08985507246376812 - nodes in this community are weakly interconnected._