# Local PR roadmap

These numbers identify review units independently of GitHub PR numbers. Start locally. Publish approved code using [repository delivery](delivery.md). Keep data and client configuration private. Work on a later unit starts only when its prerequisites hold.

| PR | Scope | Evidence to merge locally |
|---|---|---|
| 01 · Go foundation | One module, offline CLI, private SQLite, event contract, restart and recovery model, local verification and wiki | Restart partway through an interrupted write. Replay twice. Preserve the unknown exit, the verified effect and the original interrupt. Reject sensitive fields and scope collisions. |
| 02 · Project identity and lifecycle | Bind a checkout and revision to an approved project, issue private aliases, define client and source capabilities, retention, purge and backup behavior | An unknown checkout and a copied worktree fail closed. Expire at 30 days or 256 MiB. Verify deletion in indexes, exports and restored backups. |
| 03 · Codex CLI capture | First opt-in adapter, streaming field projection, bounded inputs, receipt timing, loss counters and watch/session commands | Show a slow start before its result. Count shell commands once under wrappers. Reconcile incomplete lines and replay without duplicate credit. |
| 04 · Desktop stop and recovery | Distinguish Desktop origin, turns, original process, wait calls, late exit and checks. Test unattended reconnection separately | Interrupt a wait after a disposable write. Observe process liveness passively. Continue in a new turn, never retry the write. Compare missing and late results. |
| UI · Sessions and Events | Bring read-only session browsing forward after 04. Keep live CLI receipts separate from the synthetic Desktop demo. | Filter by client, open a late result, navigate by keyboard and clear the page when the grant is revoked. |
| 05 · Claude Code and tool coverage | Add Read pairs, hooks as separate evidence, refusals, parallel tools, tool errors, MCP calls and nested agents | Match each tool result to one call. Reproduce wrong target, expected search miss and comparison controls. Refusal, transport error and returned tool error remain distinct. |
| 06 · Independent checks and drafts | Verify artifact, expected target, condition and revision. Model explicit decisions and corrections, supporting evidence, contradictions and reviewable drafts | Two eligible independent cases or an explicit correction can produce one draft. A replay, denied operation or uncertain write cannot. No automatic approval. |
| 07 · Review and recall | Human approval of exact versions, scoped FTS5 search, suspension, supersession and forgetting with CLI parity | Return up to three eligible lessons. Contradiction suspends advice. Purge dependent evidence and caches. Prove no cross-project retrieval. |
| 08 · Read-only MCP | Stdio search, get and context backed by the same scope and eligibility checks | Compare CLI and MCP answers. Reject caller scope overrides and unrelated direct IDs. Test malformed messages, denial and tool errors. |
| 09 · Standalone local app | Extend Sessions and Events with Inspect and Review after the draft and recall work. Offline client marks, explicit coding surface and safe details | Show active, interrupted and unresolved work separately. Verify local access controls, keyboard use, stale review protection and offline operation. |
| 10 · Knowledge and personal v1 | Qualify local Graphify map and separate sparse Obsidian reader. Optional Brain standards lookups and shortcut. Evaluate held-out tasks | Check known and removed graph edges, reader backlinks and repeatability. Compare memory on/off across clients. Disable ineffective guidance. Verify operation with every integration offline. |

## Decisions to preserve

- Keep raw agent traffic out of storage. Local permissions and project selection precede live input.
- A completed wrapper, closed turn or successful client process cannot prove the underlying action succeeded. Check the original process and the intended effect independently.
- Start with SQLite transactions and a single event schema. Reconsider DBOS for resumable multi-step evaluations. Consider Ajv only for independent browser validation. No separate Zod model.
- Later onboarding or public distribution requires a separate decision. Neither is part of personal v1.
