#### BE_S40_08_threat-rating-command Compute the threat rating (backend)
- Priority: medium
- Needs: GD_S40_07_threat-rating-rules
- Modified: 2026-12-29
- Was: BE_S33_12_threat-rating-command
- Do: The Go core computes the rating and the catalog returns it, so the CLI, HTTP, and `search`/`execute` show it.
- Done when: the Go core passes the vectors.
