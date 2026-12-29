# Graph Report - project-lore  (2026-12-29)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 770 nodes · 4430 edges · 20 communities (15 shown, 5 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 663 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `0c614750`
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
- Community 19
- Community 20

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 99 edges
2. `Session` - 61 edges
3. `Source` - 32 edges
4. `available()` - 32 edges
5. `Fields` - 28 edges
6. `run()` - 24 edges
7. `Entry` - 20 edges
8. `Condition` - 19 edges
9. `Outcome` - 19 edges
10. `Value` - 18 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `Assess()` --calls--> `Eligible()`  [INFERRED]
  internal/evidence/trial.go → internal/evidence/support.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `run()` --calls--> `healthCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/health.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go

## Import Cycles
- None detected.

## Communities (20 total, 5 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.05
Nodes (53): sessionOutput, Entry, Event, Scope, ingest(), Decode(), Fixture(), digest() (+45 more)

### Community 2 - "Community 2"
Cohesion: 0.06
Nodes (48): hook, Adapter, use, Adapter, details, projection, turn, Value (+40 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (44): report, main(), captureCommand(), desktopCommand(), printCheck(), printDrafts(), displayComparison(), enrollmentCommand() (+36 more)

### Community 4 - "Community 4"
Cohesion: 0.11
Nodes (15): Eligible(), scanLesson(), ValidProposalText(), SearchTerms(), searchWords(), authorized(), explainRepair(), trim() (+7 more)

### Community 5 - "Community 5"
Cohesion: 0.18
Nodes (9): loadPermission(), suspendEnrollment(), retire(), Checkout, Enrollment, Options, permission, Registry (+1 more)

### Community 6 - "Community 6"
Cohesion: 0.11
Nodes (31): call, dispatch, finding, identity, result, review, reviewState, side (+23 more)

### Community 7 - "Community 7"
Cohesion: 0.09
Nodes (30): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+22 more)

### Community 8 - "Community 8"
Cohesion: 0.08
Nodes (20): exchangeRecord, export, Monitor, Provider, Report, Service, source, healthCommand() (+12 more)

### Community 9 - "Community 9"
Cohesion: 0.14
Nodes (15): evidenceArgs, failureRule(), HistoryScope(), ArtifactPath(), Head(), DesktopMarker(), gitCommand(), inventory() (+7 more)

### Community 10 - "Community 10"
Cohesion: 0.10
Nodes (18): comparisonReport, Assignment, Audit, Batch, BlindScore, Comparison, Count, Metrics (+10 more)

### Community 11 - "Community 11"
Cohesion: 0.16
Nodes (10): Launch, Root, Route, match(), phrase(), Start(), Delivery, FirstRequest (+2 more)

### Community 12 - "Community 12"
Cohesion: 0.16
Nodes (12): Live(), renderEnvelope(), cleanHandoffFacts(), handoffClient(), matches(), checkpoint, EnvelopePolicy, Handoff (+4 more)

### Community 13 - "Community 13"
Cohesion: 0.14
Nodes (9): Source, Hook(), hookSettings(), ClaudeCode(), CodexCLI(), desktopSource(), validKey(), baseline (+1 more)

### Community 14 - "Community 14"
Cohesion: 0.23
Nodes (9): available(), objectID(), InspectAnchor(), Inspect(), key(), physical(), Production, Verification (+1 more)

### Community 15 - "Community 15"
Cohesion: 0.25
Nodes (3): addCase(), alias(), applicationPlan

## Knowledge Gaps
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 5` to `Community 0`, `Community 1`, `Community 3`, `Community 4`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.050) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.050101010101010104 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 1` to `Community 0`, `Community 2`, `Community 4`, `Community 5`, `Community 6`, `Community 11`, `Community 12`, `Community 13`, `Community 15`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.055043859649122805 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 2` to `Community 4`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.08874912648497554 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.10651629072681704 - nodes in this community are weakly interconnected._