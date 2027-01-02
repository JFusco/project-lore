---
status: "implemented"
executed: true
evidence: ["Issue #177. TestSignedDesktopSuggestions covers source attribution, conflicting observations and refusal."]
source_tool: "codex"
source: "desktop-suggestions.md"
topics: ["independent-checks"]
digest: "e294ba99a480dfa43abb70333b718b936d1cc534be1c08bca6d17683bc548cc2"
---

# Identify automatic Desktop suggestions before Send

Distinguish an automatic suggestion from a submitted task without
turning startup diagnostics into permission to use a lesson.

1. Separate launch, project opening, native thread configuration,
   turn start and prompt callback. Require an independent thread source.
2. Compare the initial root, project and turn across the two sources.
   Give a specific refusal for a matching suggestion before inference.
   Refuse missing or inconsistent evidence without attributing a cause.
3. Test the refusal and the existing quiet startup path. Document
   the limits of the comparison and keep ordinary routes disabled.
