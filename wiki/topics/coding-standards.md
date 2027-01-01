# Coding standards

The root working agreement (`AGENTS.md`, "Where changes belong") owns the
package map. Keep policy where every caller can see it. A directory with a
separate workflow may need a short local addition. Link it from the root so
a session started there knows when to read it.

Repository checks in `internal/repocheck/architecture_test.go` compare the
table with the top-level Go areas and check direct production imports.
They include platform-specific files. Review still needs to catch duplicated
business rules or indirect access through helpers.

See the [coding standards journal entry](../journal/2027-01-01-coding-standards.md).
