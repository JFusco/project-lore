# Graph Report - project-lore  (2026-12-28)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 476 nodes · 1985 edges · 15 communities (12 shown, 3 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 235 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ce04f2fb`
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

## God Nodes (most connected - your core abstractions)
1. `Fields` - 27 edges
2. `run()` - 20 edges
3. `Source` - 18 edges
4. `Checkout` - 17 edges
5. `Projection` - 17 edges
6. `Entry` - 16 edges
7. `Session` - 16 edges
8. `ClaudeCode()` - 16 edges
9. `Inspect()` - 16 edges
10. `readEntries()` - 15 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `InspectAnchor()` --calls--> `gitCommand()`  [INFERRED]
  internal/project/enrollment.go → internal/project/identity.go
- `run()` --calls--> `displayChecks()`  [INFERRED]
  internal/cli/run.go → internal/cli/check_demo.go
- `run()` --calls--> `healthCommand()`  [INFERRED]
  internal/cli/run.go → internal/cli/health.go
- `Serve()` --calls--> `success()`  [INFERRED]
  internal/mcp/server.go → internal/mcp/protocol.go

## Import Cycles
- None detected.

## Communities (15 total, 3 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.09
Nodes (25): Adapter, use, Adapter, details, projection, turn, blocks(), gap() (+17 more)

### Community 2 - "Community 2"
Cohesion: 0.09
Nodes (15): Draft, scanLesson(), addCase(), ValidProposalText(), SearchTerms(), searchWords(), alias(), authorized() (+7 more)

### Community 3 - "Community 3"
Cohesion: 0.09
Nodes (28): checkExample, checkReport, comparisonReport, Batch, Metrics, observation, Pair, Change (+20 more)

### Community 4 - "Community 4"
Cohesion: 0.09
Nodes (30): sessionOutput, Entry, Event, ClaudeCode(), CodexCLI(), Fixture(), Source, Reference (+22 more)

### Community 5 - "Community 5"
Cohesion: 0.09
Nodes (17): Monitor, Provider, Service, source, healthCommand(), printHealth(), incidents(), summary() (+9 more)

### Community 6 - "Community 6"
Cohesion: 0.14
Nodes (29): evidenceArgs, report, main(), printCheck(), printDrafts(), displayComparison(), enrollmentCommand(), evidenceCommand() (+21 more)

### Community 7 - "Community 7"
Cohesion: 0.12
Nodes (17): failure(), only(), protocolString(), requestID(), success(), readFrames(), listTools(), parseLookup() (+9 more)

### Community 8 - "Community 8"
Cohesion: 0.19
Nodes (9): ingest(), Decode(), Scope, digest(), appendObservation(), args(), readEntries(), Session (+1 more)

### Community 9 - "Community 9"
Cohesion: 0.23
Nodes (10): available(), loadPermission(), suspendEnrollment(), InspectAnchor(), Identity, Inspect(), key(), physical() (+2 more)

### Community 10 - "Community 10"
Cohesion: 0.19
Nodes (8): Journal, Open(), openJournal(), private(), privateFile(), Checkout, Registry, OpenRegistry()

### Community 11 - "Community 11"
Cohesion: 0.25
Nodes (6): Condition, Receipt, Commit, Head(), objectID(), gitCommand()

### Community 12 - "Community 12"
Cohesion: 0.33
Nodes (4): Anchor, Enrollment, Options, permission

## Knowledge Gaps
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Fields` connect `Community 1` to `Community 6`, `Community 7`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.0903954802259887 - nodes in this community are weakly interconnected._
- **Why does `server` connect `Community 7` to `Community 2`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.08686868686868687 - nodes in this community are weakly interconnected._
- **Why does `Projection` connect `Community 1` to `Community 0`, `Community 4`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.08562367864693446 - nodes in this community are weakly interconnected._
- **Should `Community 4` be split into smaller, more focused modules?**
  _Cohesion score 0.0931174089068826 - nodes in this community are weakly interconnected._