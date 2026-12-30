---
status: "implemented"
executed: true
evidence: ["web/src/memory/MemoryGraph.tsx and web/tests/memory.test.mjs"]
source_tool: "codex"
source: "JFusco/project-lore#112"
topics: ["independent-checks"]
digest: "d341e89512815c4743e8f600429a43fd2cc243e7ed99c8f318c633484a30ef98"
---

# Trace a memory back to its evidence

Build a read-only Memory graph in Lore. Use the existing authorized review detail and recent sessions. Draw one evidence path per case and one path per observed tool call in the activity view. Keep the review decision, latest version, current support and version membership distinct. A missing result must stop the animation at the gap. Never infer a tool call, ownership, approval or lesson credit.

Provide an accessible alternative to motion through selectable records, links, status labels, pause and reduced motion. Keep the layout usable in both themes on phone and desktop. Provide synthetic examples of a reviewed lesson and an unresolved repair. Exercise revocation, missing results, disputed evidence, late data, selection changes and large groups. No new storage, global configuration, history access or automatic action.
