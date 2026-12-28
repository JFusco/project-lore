# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 444 nodes · 1747 edges · 14 communities (11 shown, 3 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 196 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3a9f6b1e`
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

## God Nodes (most connected - your core abstractions)
1. `Fields` - 27 edges
2. `run()` - 19 edges
3. `Source` - 18 edges
4. `Projection` - 17 edges
5. `Entry` - 16 edges
6. `Session` - 16 edges
7. `ClaudeCode()` - 15 edges
8. `readEntries()` - 15 edges
9. `Value` - 14 edges
10. `Checkout` - 14 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `Imported()` --calls--> `Build()`  [INFERRED]
  internal/trace/coverage.go → internal/trace/trace.go
- `Demo()` --calls--> `demoDrafts()`  [INFERRED]
  internal/webui/demo.go → internal/webui/demo_review.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `lessonCommand()` --calls--> `printLessons()`  [INFERRED]
  internal/cli/lesson.go → internal/cli/lesson_output.go

## Import Cycles
- None detected.

## Communities (14 total, 3 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.08
Nodes (29): sessionOutput, Decode(), Entry, Event, Scope, ClaudeCode(), CodexCLI(), Fixture() (+21 more)

### Community 2 - "Community 2"
Cohesion: 0.08
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Metrics, observation, Pair, Change (+20 more)

### Community 3 - "Community 3"
Cohesion: 0.13
Nodes (20): Adapter, use, Adapter, details, projection, turn, blocks(), gap() (+12 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (16): Monitor, Provider, Service, source, incidents(), summary(), Report, New() (+8 more)

### Community 5 - "Community 5"
Cohesion: 0.13
Nodes (33): evidenceArgs, report, main(), printCheck(), printDrafts(), displayComparison(), evidenceCommand(), identifier() (+25 more)

### Community 6 - "Community 6"
Cohesion: 0.14
Nodes (9): Draft, addCase(), alias(), retire(), trim(), writeBinding(), Call, Case (+1 more)

### Community 7 - "Community 7"
Cohesion: 0.12
Nodes (16): failure(), only(), protocolString(), requestID(), success(), listTools(), parseLookup(), unavailable() (+8 more)

### Community 8 - "Community 8"
Cohesion: 0.10
Nodes (12): printLessons(), printUsageReport(), available(), LessonStatus, scanLesson(), ValidProposalText(), SearchTerms(), searchWords() (+4 more)

### Community 9 - "Community 9"
Cohesion: 0.16
Nodes (11): Condition, Receipt, ArtifactPath(), Commit, Head(), objectID(), gitCommand(), Identity (+3 more)

### Community 10 - "Community 10"
Cohesion: 0.20
Nodes (8): Journal, Open(), openJournal(), private(), privateFile(), Checkout, Registry, OpenRegistry()

### Community 11 - "Community 11"
Cohesion: 0.33
Nodes (5): readLine(), Watch(), Adapter, Notify, watcher

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Fields` connect `Community 3` to `Community 0`, `Community 5`, `Community 7`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.08116883116883117 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 7` to `Community 6`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08233117483811286 - nodes in this community are weakly interconnected._
- **Why does `Projection` connect `Community 3` to `Community 0`, `Community 1`, `Community 11`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.12956810631229235 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.08708708708708708 - nodes in this community are weakly interconnected._