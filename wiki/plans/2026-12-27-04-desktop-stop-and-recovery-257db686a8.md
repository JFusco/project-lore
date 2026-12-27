---
status: "partial"
executed: true
evidence: ["internal/cli/replay_test.go, internal/trace/trace.go and the disposable waiter interruption exercise"]
source_tool: "codex"
source: "docs/roadmap.md"
topics: ["recovery"]
digest: "257db686a849c3c495d1785dbeb7a7ef93d1c47130cd53a9ee60f7841e61c0c8"
---

# 04 Desktop Stop and recovery

- Separate the modeled Desktop client from arbitrary replay input.
- Display the interrupted wait, the original process, a later read-only
  check and a late exit in order. Keep missing process evidence unresolved.
- Use a disposable write and interrupt only the waiter. Check liveness
  passively and verify the marker count after replay.
- Qualify unattended Desktop reconnection separately before enabling it.
