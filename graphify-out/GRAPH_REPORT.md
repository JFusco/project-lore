# Graph Report - project-lore  (2026-12-29)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 687 nodes · 3897 edges · 18 communities (14 shown, 4 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 595 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `96da2c3b`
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

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 93 edges
2. `Session` - 55 edges
3. `Source` - 31 edges
4. `available()` - 30 edges
5. `Fields` - 27 edges
6. `run()` - 24 edges
7. `Entry` - 18 edges
8. `Inspect()` - 18 edges
9. `Value` - 17 edges
10. `Projection` - 17 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `DesktopMarker()` --calls--> `Head()`  [INFERRED]
  internal/project/desktop.go → internal/project/artifact.go
- `Head()` --calls--> `gitCommand()`  [INFERRED]
  internal/project/artifact.go → internal/project/identity.go
- `Assess()` --calls--> `Eligible()`  [INFERRED]
  internal/evidence/trial.go → internal/evidence/support.go
- `SearchTerms()` --calls--> `ValidProposalText()`  [INFERRED]
  internal/journal/recall.go → internal/journal/proposal.go

## Import Cycles
- None detected.

## Communities (18 total, 4 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.06
Nodes (45): report, sessionOutput, Entry, Event, Scope, Source, Decode(), ClaudeCode() (+37 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (42): hook, Adapter, use, Adapter, details, projection, turn, Value (+34 more)

### Community 3 - "Community 3"
Cohesion: 0.07
Nodes (50): evidenceArgs, main(), captureCommand(), hookSettings(), desktopCommand(), printCheck(), printDrafts(), displayComparison() (+42 more)

### Community 4 - "Community 4"
Cohesion: 0.08
Nodes (33): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+25 more)

### Community 5 - "Community 5"
Cohesion: 0.11
Nodes (30): call, dispatch, finding, identity, result, review, reviewState, side (+22 more)

### Community 6 - "Community 6"
Cohesion: 0.07
Nodes (27): exchangeRecord, export, Monitor, Provider, Report, Service, source, incidents() (+19 more)

### Community 7 - "Community 7"
Cohesion: 0.14
Nodes (19): loadPermission(), suspendEnrollment(), retire(), DesktopMarker(), InspectAnchor(), gitCommand(), Inspect(), key() (+11 more)

### Community 8 - "Community 8"
Cohesion: 0.23
Nodes (8): operation(), Live(), cleanHandoffFacts(), handoffClient(), Handoff, HandoffSource, Launch, Progress

### Community 9 - "Community 9"
Cohesion: 0.21
Nodes (4): SearchTerms(), searchWords(), Lesson, Reader

### Community 10 - "Community 10"
Cohesion: 0.18
Nodes (8): Hook(), desktopSource(), HistoryScope(), validKey(), Checkout, SeedBatch, SeedReader, SeedSelection

### Community 11 - "Community 11"
Cohesion: 0.20
Nodes (9): failureRule(), ArtifactPath(), Head(), objectID(), baseline, Condition, Receipt, reservation (+1 more)

### Community 12 - "Community 12"
Cohesion: 0.18
Nodes (9): Eligible(), scanLesson(), ValidProposalText(), explainRepair(), trim(), Case, Decision, Draft (+1 more)

### Community 13 - "Community 13"
Cohesion: 0.23
Nodes (5): available(), Edit, Production, Repair, Verification

### Community 14 - "Community 14"
Cohesion: 0.25
Nodes (6): addCase(), alias(), Run(), RepairPlan, Commit, Launch

## Knowledge Gaps
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 10` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 11`, `Community 12`, `Community 13`, `Community 14`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.05801980198019802 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 1` to `Community 0`, `Community 2`, `Community 5`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 14`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.06740506329113924 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 2` to `Community 3`, `Community 7`, `Community 9`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.07350608143839238 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.07619738751814223 - nodes in this community are weakly interconnected._