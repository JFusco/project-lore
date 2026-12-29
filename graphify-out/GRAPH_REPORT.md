# Graph Report - project-lore  (2026-12-29)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 609 nodes · 3261 edges · 20 communities (15 shown, 5 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 532 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `bc2edbf2`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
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
- Community 14
- Community 15
- Community 16
- Community 17
- Community 18
- Community 19
- Community 20

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 82 edges
2. `Session` - 54 edges
3. `Source` - 31 edges
4. `Fields` - 27 edges
5. `available()` - 27 edges
6. `run()` - 23 edges
7. `Entry` - 18 edges
8. `Value` - 17 edges
9. `Projection` - 17 edges
10. `Inspect()` - 17 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `run()` --calls--> `healthCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/health.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `addCase()` --calls--> `alias()`  [INFERRED]
  internal/journal/proposal.go → internal/journal/registry.go

## Import Cycles
- None detected.

## Communities (20 total, 5 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.09
Nodes (43): evidenceArgs, report, main(), Scope, captureCommand(), desktopCommand(), printCheck(), printDrafts() (+35 more)

### Community 2 - "Community 2"
Cohesion: 0.09
Nodes (28): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+20 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+20 more)

### Community 4 - "Community 4"
Cohesion: 0.13
Nodes (19): loadPermission(), suspendEnrollment(), objectID(), InspectAnchor(), gitCommand(), Inspect(), key(), physical() (+11 more)

### Community 5 - "Community 5"
Cohesion: 0.10
Nodes (21): hook, SearchTerms(), searchWords(), failure(), only(), protocolString(), requestID(), success() (+13 more)

### Community 6 - "Community 6"
Cohesion: 0.19
Nodes (9): ClaudeCode(), failureRule(), ArtifactPath(), Head(), baseline, Checkout, Condition, Receipt (+1 more)

### Community 7 - "Community 7"
Cohesion: 0.16
Nodes (9): scanLesson(), addCase(), ValidProposalText(), retire(), trim(), Case, Draft, Lesson (+1 more)

### Community 8 - "Community 8"
Cohesion: 0.13
Nodes (20): call, dispatch, finding, identity, result, review, reviewState, side (+12 more)

### Community 9 - "Community 9"
Cohesion: 0.16
Nodes (11): Hook(), operation(), hookSettings(), Live(), available(), handoffClient(), Callback, Handoff (+3 more)

### Community 10 - "Community 10"
Cohesion: 0.20
Nodes (6): Source, Fixture(), alias(), validKey(), reservation, Session

### Community 11 - "Community 11"
Cohesion: 0.11
Nodes (14): Monitor, Provider, Report, Service, source, healthCommand(), printHealth(), incidents() (+6 more)

### Community 12 - "Community 12"
Cohesion: 0.18
Nodes (10): Event, Decode(), appendObservation(), permitted(), authorized(), fingerprint(), writeBinding(), LiveRef (+2 more)

### Community 14 - "Community 14"
Cohesion: 0.35
Nodes (3): args(), readEntries(), querier

### Community 15 - "Community 15"
Cohesion: 0.36
Nodes (3): desktopSource(), DesktopMarker(), Attempt

### Community 18 - "Community 18"
Cohesion: 0.11
Nodes (27): sessionOutput, Entry, CodexCLI(), digest(), cleanHandoffFacts(), Imported(), Build(), command() (+19 more)

## Knowledge Gaps
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 6` to `Community 0`, `Community 1`, `Community 2`, `Community 4`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 15`, `Community 18`?**
  _High betweenness centrality (0.053) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.08521303258145363 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 10` to `Community 0`, `Community 2`, `Community 6`, `Community 7`, `Community 8`, `Community 9`, `Community 12`, `Community 14`, `Community 15`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08683853459972862 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 5` to `Community 7`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.08879492600422834 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.12550607287449392 - nodes in this community are weakly interconnected._