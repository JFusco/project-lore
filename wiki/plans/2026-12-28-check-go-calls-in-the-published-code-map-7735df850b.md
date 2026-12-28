---
status: "implemented"
executed: true
evidence: ["scripts/graphify/refresh.cjs and scripts/knowledge/knowledge.test.cjs"]
source_tool: "codex"
source: "Milestone 14"
topics: ["independent-checks"]
digest: "7735df850b00e45fe7186e08be9518802b7209c4bf87827c1abb2bf35de80935"
---

# Check Go calls in the published code map

Reproduce the missing UI to checkout calls on a clean extraction. Compare
the pinned extractor with an upgrade and test same-named methods, a promoted
field and dynamic dispatch. Supplement only statically resolved field calls
before clustering. Check the committed result against an independent Go
inventory and the retained and removed UI paths. Verify that the four
artifacts agree and that deleting a call drops its old edge on regeneration.
Keep generated maps in the separate GitHub publication workflow.
