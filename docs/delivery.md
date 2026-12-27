# Repository delivery

Lore is a public Go repository. Keep runtime data, real sessions, operator
settings, research and review artifacts off GitHub. Repository automation
runs without Office enrollment or access to agent sessions.

## Set up a checkout

Use the Go toolchain pinned in go.mod, Git and Node 24.14. Node runs the
shared repository scripts. The Go executable has no Node runtime dependency.

```sh
./scripts/install-hooks
./scripts/verify
./scripts/go test -race -count=1 ./...
```

The installer sets the repository-local hooks path and refuses to replace
an existing custom hook path. Pre-commit runs code checks, then the advisory
wiki lifecycle check. Commit-msg checks the conventional subject and line
lengths. Pre-push verifies destination refs and runs the full checks. Only
creation of main on the empty canonical origin is allowed directly.
The local hooks cannot enforce branch protection on another machine.

## Pull requests

Use the existing issue, a scoped topic branch and the checked-in PR template.
Keep all six sections in order, link the issue, fill the risk and rollback
entries and complete the checklist. The following commands validate local
message or body drafts before submission.

```sh
node scripts/check-commit.cjs --edit /path/to/message
node scripts/validate_pr_body.cjs < /path/to/body
```

Check the exact head. Quality runs the local checks and race detector.
Commit message lint checks the PR title, non-merge commit range and PR
description. Wiki integrity checks the managed relationships and archived
plans. Reviewable wiki and map PRs use their own narrowly scoped templates.
Hosted PR checks do not receive the bot token. Only trusted maintenance
workflows use the BOT_TOKEN repository secret. Never print the token.

## Automated updates

- Sync context wiki reconciles merged changes. Sync wiki issue state refreshes
  references weekly. Merge wiki PRs checks canonical authorship, scope and
  current checks before merging generated wiki changes.
- Refresh Lore Graphify map runs on main. It reads Go source from cmd and
  internal, excludes fixtures and tests, and extracts code without a model.
  GitHub is the only publisher. Only graph.json, graph.html, GRAPH_REPORT.md
  and .graphify_analysis.json under graphify-out are published. The bot
  proposes a separate map PR and waits for all three checks on that head.
  No local refresh hook, semantic extraction or label cache is needed.
- On a failed run, inspect the failing job and actual branch and PR state.
  Use workflow dispatch to retry a safe check. Never replay an uncertain
  merge or push blindly. Disable a failing writer before reverting its code.

The shared wiki installer supplies the scripts and workflow logic. This
repository pins checkout and setup-node to reviewed action commits like the
other managed projects. Preserve those pins during installer upgrades and
inspect the workflow diff before accepting a template change. Keep local
caches, experimental state and generated manifests untracked.
