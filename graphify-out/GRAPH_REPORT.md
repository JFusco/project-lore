# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 506 nodes · 2399 edges · 11 communities (8 shown, 3 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 399 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5c1708c0`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Community 0
- Community 2
- Community 3
- Community 4
- Community 5
- Community 6
- Community 7
- Community 8
- Community 9
- Community 10

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 58 edges
2. `Session` - 38 edges
3. `Fields` - 27 edges
4. `Source` - 23 edges
5. `run()` - 20 edges
6. `available()` - 19 edges
7. `Entry` - 17 edges
8. `Projection` - 17 edges
9. `Value` - 16 edges
10. `Registry` - 16 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `Demo()` --calls--> `demoDrafts()`  [INFERRED]
  internal/webui/demo.go → internal/webui/demo_review.go
- `Local()` --calls--> `recent()`  [INFERRED]
  internal/webui/review.go → internal/webui/page.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `run()` --calls--> `healthCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/health.go

## Import Cycles
- None detected.

## Communities (11 total, 3 thin omitted)

### Community 0 - "Community 0"
Cohesion: 0.07
Nodes (40): available(), loadPermission(), suspendEnrollment(), scanLesson(), failureRule(), addCase(), ValidProposalText(), SearchTerms() (+32 more)

### Community 2 - "Community 2"
Cohesion: 0.07
Nodes (40): sessionOutput, Entry, Event, Source, Decode(), ClaudeCode(), CodexCLI(), Fixture() (+32 more)

### Community 3 - "Community 3"
Cohesion: 0.10
Nodes (26): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+18 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+20 more)

### Community 5 - "Community 5"
Cohesion: 0.08
Nodes (20): Monitor, Provider, Report, Service, source, healthCommand(), printHealth(), incidents() (+12 more)

### Community 6 - "Community 6"
Cohesion: 0.14
Nodes (28): evidenceArgs, report, main(), printCheck(), printDrafts(), displayComparison(), enrollmentCommand(), evidenceCommand() (+20 more)

### Community 7 - "Community 7"
Cohesion: 0.13
Nodes (17): failure(), only(), protocolString(), requestID(), success(), readFrames(), listTools(), parseLookup() (+9 more)

### Community 8 - "Community 8"
Cohesion: 0.21
Nodes (10): Scope, exercise(), ingest(), appendObservation(), Open(), openJournal(), private(), privateFile() (+2 more)

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 0` to `Community 1`, `Community 2`, `Community 3`, `Community 5`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.06652892561983471 - nodes in this community are weakly interconnected._
- **Why does `lessonCommand()` connect `Community 6` to `Community 0`, `Community 1`, `Community 3`, `Community 5`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.06919945725915876 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 0` to `Community 1`, `Community 2`, `Community 3`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.09726775956284153 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08787878787878788 - nodes in this community are weakly interconnected._