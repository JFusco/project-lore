# Tooling health

Run `lore health` explicitly to check the coding services listed on
public status pages. Use `--watch` for one-minute refreshes and
`--json` for machine-readable results. No approval or journal is needed.

The CLI keeps recent responses in process memory. A failed refresh
can leave a stale response. A failed check with no prior observation
leaves the provider unavailable.
An xAI incident can concern a different service. A status page cannot
prove why any individual call failed.

[Implementation record](../journal/2026-12-28-tooling-health.md) · [Project overview](overview.md)

The Health tab refreshes the same public feeds while visible. Expanding a row shows service status, check times and the official source. Older results stay labeled stale on a failed refresh.
