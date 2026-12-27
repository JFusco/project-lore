---
status: "implemented"
executed: true
evidence: ["cmd/lore/watch_test.go and internal/cli/session_test.go"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["codex-cli"]
digest: "7c0a00de52d740474e335b1e956c1e9081745b309bf488d8019549e778012398"
---

# 03 Codex CLI capture

- Require current checkout approval and explicit stdin before reading.
- Project bounded Codex exec JSON into local receipts, with separate shell,
  wrapper, process and turn evidence. Discard payloads and native identifiers.
- Show committed starts immediately. Read a session after interruption.
  Recover from a partial last line by replaying the same stream from its
  header. Preserve disagreement and missing evidence.
- Use synthetic fixtures and a real operating-system interrupt. Check replay,
  privacy, deletion and the independent result of the command.
