# BE_S20_08 Take on and remove a template on a saved character

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** a contract command `character_template` (`take`, `remove`) with its Python reference (`run_character_template`) and Go core (`backend/internal/charactertemplate`), and 10 vectors in `character_template.json`. The agent CLI, HTTP, WebAssembly, and its generated MCP tool run it. [V 2026-12-11, `go test ./...`, `run_tests.py`]
- **Decision:** in a session it is a step: the session fills `templates` from the stored actor and writes the result back, so a take replays and the character file keeps it (sync, export, import, as the rest of the actor). [V 2026-12-11, MCP test: take `revenant` as the GM, the sheet changes, remove it, the sheet is the one before, the session replays]
- **Decision:** `by` (`gm` or `player`) is required for `take`, so an agent that leaves it out does not grant a template by accident. A player's take is refused unless `outside_rules`; the GM's is `granted`, or `outside_rules` when the GM ticks it. One per slot holds either way. Refusals come in a fixed order: not a template, already held, no `by`, a player by the rules, the slot taken. [A]
- **Differences from the issue:**
  - **The lich** (GD_S20_06) is not in the data yet, so the MCP test takes `revenant`, the undeath example row.
  - **Change form** (a werebeast) waits for the werebeast rows (GD_S20_07); no form field is added yet.
  - **Other commands:** only `derived` reads a held template, as GD_S20_05 made it. The `combat` and `casting` session steps do not add a template's attributes, modifiers, and perks yet; folding them into the actor's modifiers would count them twice in `derived`, which applies templates itself. A follow-up should pass `derived.WithTemplates`'s actor and modifiers to those fills [U].
  - **The prerequisite** a template row may carry is not checked on take (GD_S20_05 left it as data no command reads) [U].
  - The issue's file list named `progression.json`, `derived.go`, and `data.go`; none needed a change. `docs/core/templates.md` and the vector checklist are beyond it.
- **Open:** does a template cost XP or a perk pick (GD_S20_05) [U]?
