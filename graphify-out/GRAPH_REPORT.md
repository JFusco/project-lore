# Graph Report - project-lore  (2027-01-01)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 987 nodes · 6117 edges · 34 communities (27 shown, 7 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 878 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `7c715354`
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
- Community 22
- Community 23
- Community 24
- Community 25
- Community 26
- Community 27
- Community 28
- Community 29
- Community 30
- Community 31
- Community 32
- Community 33

## God Nodes (most connected - your core abstractions)
1. `Checkout` - 116 edges
2. `Session` - 73 edges
3. `Fields` - 34 edges
4. `available()` - 34 edges
5. `Source` - 33 edges
6. `run()` - 27 edges
7. `Condition` - 22 edges
8. `Live()` - 21 edges
9. `Lesson` - 20 edges
10. `Entry` - 20 edges

## Surprising Connections (you probably didn't know these)
- `run()` --calls--> `Run()`  [EXTRACTED]
  cmd/lore/main.go → internal/cli/run.go
- `comparisonReport` --references--> `Report`  [EXTRACTED]
  internal/cli/effectiveness.go → internal/evaluation/compare.go
- `awaitCallback()` --calls--> `lookup`  [INFERRED]
  internal/journal/callback_ingress.go → internal/mcp/tools.go
- `run()` --calls--> `exercise()`  [INFERRED]
  internal/cli/run.go → internal/cli/replay.go
- `Run()` --calls--> `sample()`  [INFERRED]
  internal/connection/host.go → internal/connection/sample.go

## Import Cycles
- None detected.

## Communities (34 total, 7 thin omitted)

### Community 1 - "Community 1"
Cohesion: 0.07
Nodes (37): DesktopRunner, localClient, sampleRepo, exercise(), newPatch(), findClient(), Run(), token() (+29 more)

### Community 2 - "Community 2"
Cohesion: 0.12
Nodes (12): Source, DesktopHook(), Hook(), operation(), toolError(), ClaudeCode(), CodexCLI(), Live() (+4 more)

### Community 3 - "Community 3"
Cohesion: 0.08
Nodes (19): sample(), Eligible(), scanLesson(), failureRule(), addCase(), ValidProposalText(), SearchTerms(), searchWords() (+11 more)

### Community 4 - "Community 4"
Cohesion: 0.19
Nodes (11): host, Launch, LayoutChannel, Root, renderEnvelope(), Delivery, EnvelopePolicy, Intent (+3 more)

### Community 5 - "Community 5"
Cohesion: 0.06
Nodes (47): call, dispatch, exchangeRecord, export, finding, identity, result, review (+39 more)

### Community 6 - "Community 6"
Cohesion: 0.09
Nodes (29): checkExample, checkReport, Change, Check, Effect, Layout, Outcome, Record (+21 more)

### Community 7 - "Community 7"
Cohesion: 0.08
Nodes (24): Entry, Event, Scope, ingest(), Decode(), Fixture(), digest(), awaitCallback() (+16 more)

### Community 8 - "Community 8"
Cohesion: 0.10
Nodes (21): hook, decodeHook(), readHook(), failure(), only(), protocolString(), requestID(), success() (+13 more)

### Community 9 - "Community 9"
Cohesion: 0.15
Nodes (33): evidenceArgs, captureCommand(), hookSettings(), writeHookSettings(), connectCommand(), desktopCommand(), printCheck(), printDrafts() (+25 more)

### Community 10 - "Community 10"
Cohesion: 0.08
Nodes (29): Adapter, use, Adapter, details, projection, turn, Value, blocks() (+21 more)

### Community 11 - "Community 11"
Cohesion: 0.18
Nodes (11): comparisonReport, Batch, ComparisonInput, Pair, StudyReport, Witness, displayComparison(), rate() (+3 more)

### Community 12 - "Community 12"
Cohesion: 0.10
Nodes (12): codexPatch, nativeOutput, stage, turn, command(), condition(), delegated(), snapshot() (+4 more)

### Community 13 - "Community 13"
Cohesion: 0.23
Nodes (7): Count, Metrics, Report, flag(), observation, execute(), Compare()

### Community 14 - "Community 14"
Cohesion: 0.06
Nodes (40): report, sessionOutput, Monitor, Provider, Report, Service, source, healthCommand() (+32 more)

### Community 15 - "Community 15"
Cohesion: 0.27
Nodes (7): Assignment, Audit, BlindScore, Comparison, Pilot, Protocol, Register()

### Community 16 - "Community 16"
Cohesion: 0.32
Nodes (5): respond(), sendEvents(), toolReply(), readDecision(), writeReview()

### Community 17 - "Community 17"
Cohesion: 0.24
Nodes (4): cleanHandoffFacts(), handoffClient(), HandoffSource, Launch

### Community 18 - "Community 18"
Cohesion: 0.18
Nodes (10): matches(), checkpoint, envelope, Handoff, Progress, promptAdvice, Sender, Settlement (+2 more)

### Community 19 - "Community 19"
Cohesion: 0.13
Nodes (3): registryConn, registryTx, sqliteConn

### Community 20 - "Community 20"
Cohesion: 0.23
Nodes (6): available(), objectID(), applicationPlan, Production, Verification, Commit

### Community 21 - "Community 21"
Cohesion: 0.48
Nodes (4): Mark, Write, decode(), Observation

### Community 22 - "Community 22"
Cohesion: 0.21
Nodes (7): phase, session, clientFrame(), codexEnvironment(), countRequest(), observe(), FirstRequest

### Community 23 - "Community 23"
Cohesion: 0.16
Nodes (9): explainRepair(), Application, Attempt, Case, CheckLink, PromptStatus, PromptVersion, RepairDetail (+1 more)

### Community 24 - "Community 24"
Cohesion: 0.39
Nodes (8): ArtifactPath(), DesktopMarker(), ExpectedWorkspace(), sample(), Workspace(), workspace(), FileChange, Identity

### Community 25 - "Community 25"
Cohesion: 0.27
Nodes (7): Route, returned(), original(), match(), native(), phrase(), Start()

### Community 28 - "Community 28"
Cohesion: 0.67
Nodes (3): printUsageReport(), LessonStatus, Usage

### Community 32 - "Community 32"
Cohesion: 0.40
Nodes (7): Frozen, Inventory, Schedule, Slot, Study, digest(), Freeze()

## Knowledge Gaps
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Checkout` connect `Community 3` to `Community 0`, `Community 1`, `Community 2`, `Community 5`, `Community 6`, `Community 7`, `Community 9`, `Community 14`, `Community 17`, `Community 18`, `Community 20`, `Community 22`, `Community 23`, `Community 24`, `Community 25`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.06811263318112633 - nodes in this community are weakly interconnected._
- **Why does `pilotCommand()` connect `Community 11` to `Community 1`, `Community 9`, `Community 21`, `Community 32`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.11931818181818182 - nodes in this community are weakly interconnected._
- **Why does `Session` connect `Community 7` to `Community 0`, `Community 1`, `Community 2`, `Community 3`, `Community 4`, `Community 5`, `Community 10`, `Community 17`, `Community 18`, `Community 20`, `Community 23`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Community 3` be split into smaller, more focused modules?**
  _Cohesion score 0.08259493670886076 - nodes in this community are weakly interconnected._
- **Should `Community 5` be split into smaller, more focused modules?**
  _Cohesion score 0.0647307924984876 - nodes in this community are weakly interconnected._