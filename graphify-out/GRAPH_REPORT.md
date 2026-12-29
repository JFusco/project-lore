# Graph Report - project-lore  (2026-12-29)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 652 nodes · 3629 edges · 19 communities (14 shown, 5 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 569 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2166ce9a`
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
- Community 13
- Community 14
- Community 20
- Community 21
- Community 22
- Community 23

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 90 edges
2. `Session` - 54 edges
3. `Source` - 31 edges
4. `available()` - 28 edges
5. `Fields` - 27 edges
6. `run()` - 24 edges
7. `Entry` - 18 edges
8. `Inspect()` - 18 edges
9. `Value` - 17 edges
10. `Projection` - 17 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go
- `DesktopMarker()` --calls--> `Head()`  [INFERRED]
  internal/project/desktop.go → internal/project/artifact.go
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go
- `Demo()` --calls--> `summarize()`  [INFERRED]
  internal/webui/demo.go → internal/webui/page.go

## Import Cycles
- None detected.

## Communities (19 total, 5 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.07
Nodes (41): hook, Adapter, use, Adapter, details, projection, turn, Value (+33 more)

### Community 2 - "Community 2"
Cohesion: 0.08
Nodes (25): exercise(), loadPermission(), Open(), openJournal(), private(), privateFile(), OpenRegistry(), ArtifactPath() (+17 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (44): evidenceArgs, report, main(), captureCommand(), desktopCommand(), printCheck(), printDrafts(), displayComparison() (+36 more)

### Community 4 - "Community 4"
Cohesion: 0.14
Nodes (14): Hook(), hookSettings(), scanLesson(), ValidProposalText(), trim(), writeBinding(), Case, Checkout (+6 more)

### Community 5 - "Community 5"
Cohesion: 0.12
Nodes (17): Entry, Event, Scope, ingest(), Decode(), digest(), appendObservation(), args() (+9 more)

### Community 6 - "Community 6"
Cohesion: 0.09
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Count, Metrics, observation, Pair (+20 more)

### Community 7 - "Community 7"
Cohesion: 0.11
Nodes (30): call, dispatch, finding, identity, result, review, reviewState, side (+22 more)

### Community 8 - "Community 8"
Cohesion: 0.14
Nodes (9): desktopSource(), suspendEnrollment(), addCase(), alias(), authorized(), retire(), Attempt, CheckLink (+1 more)

### Community 9 - "Community 9"
Cohesion: 0.24
Nodes (7): Live(), available(), handoffClient(), Handoff, HandoffSource, Launch, Progress

### Community 10 - "Community 10"
Cohesion: 0.15
Nodes (8): operation(), HistoryScope(), validKey(), DesktopMarker(), Workspace(), Callback, reservation, Identity

### Community 11 - "Community 11"
Cohesion: 0.22
Nodes (8): Source, ClaudeCode(), CodexCLI(), Fixture(), permitted(), fingerprint(), Imported(), Reference

### Community 12 - "Community 12"
Cohesion: 0.07
Nodes (23): exchangeRecord, export, Monitor, Provider, Report, Service, source, incidents() (+15 more)

### Community 13 - "Community 13"
Cohesion: 0.36
Nodes (5): failureRule(), Head(), baseline, Condition, Receipt

### Community 14 - "Community 14"
Cohesion: 0.12
Nodes (20): sessionOutput, cleanHandoffFacts(), differentLiveMessage(), differentMessage(), displayRank(), groupCopies(), attemptLabel(), label() (+12 more)

## Knowledge Gaps
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 4` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 5`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`, `Community 12`, `Community 13`, `Community 14`?**
  _High betweenness centrality (0.054) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.06926406926406926 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 5` to `Community 0`, `Community 1`, `Community 4`, `Community 7`, `Community 8`, `Community 9`, `Community 10`, `Community 11`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08200290275761973 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 1` to `Community 3`, `Community 4`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.09200603318250378 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.1419607843137255 - nodes in this community are weakly interconnected._