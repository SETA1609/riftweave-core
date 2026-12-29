# BE_S08_24_player-level-up-options What a character can take at a level up

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** a `progression` operation `options` (inputs `actor`, `perks`, `points`, `tags`, `keys`) answering `skill_points`, `tag_skills`, and `options`, one `take_perk` answer per perk. Python reference and Go core agree; vectors pin a met and an unmet perk, a level gate, and an unknown key; a Python test pins the full listing against the data and each entry against `take_perk`. [V 2026-12-09, `run_tests.py` 44 files, `go test ./...`, complexity and literal gates, `validate.py`]
  - **It reuses `take_perk`'s words** rather than a second shape, so a page reads one `unmet` vocabulary.
  - **`points` and `tags` are inputs echoed back:** the core holds no character state and the actor schema has no skill-point or tag field. The session fills them. [A]
  - **A creation draft is the same call** at level 1 (every starting perk is a `perk` row with a level gate), so no `kind` input. [A]
  - **MCP:** tools are generated from the contract, so the operation is a tool with no code. [V 2026-12-09, `backend/mcp/mcp.go`]
  - **Gate housekeeping:** the `xp` case moved to `experienceFor`, which put `Run` under its complexity limit; its allow entry is gone, and `takePerk`'s literal entry too (a named `featurePerk`).
- **Open:** the frontend creation page still tries every perk; switching it to `options` is a frontend issue. [U]
