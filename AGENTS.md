# Project Lore

Keep this checkout local. Use synthetic inputs only. Never add raw sessions, prompts, commands, credentials, customer identities, native IDs, operator configuration or databases to Git. Keep experimental capture opt-in. No global hooks, automated enrollment or external publishing.

Use Go packages under internal and a thin cmd/lore entry point. Run ./scripts/verify before handoff. Document changes to event semantics in the versioned contract and the wiki. Place regression tests next to the corresponding package. Start from a concrete user-visible failure. Prefer arguments, input streams, output and exit codes. Keep lower-level tests for risks such as transactional failure, privacy leaks or data loss. Avoid tests tied to private helper structure.

Bind every read and write to a trusted project, checkout, client and session. An external caller must never select another project's data. Keep process, tool, turn and effect evidence independent. Never restart, kill or retry user work in response to a missing event. Retain uncertainty and deny lesson credit on ambiguous evidence.

Maintain wiki/INDEX.md and reciprocal links by hand. Graphify is a derived code map only. Exclude logs, fixtures and personal data. Do not publish maps or configure a reader automatically. See docs/roadmap.md for review boundaries.
