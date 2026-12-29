# BE_S24_17_crud-op-names CRUD names for the contract's read operations, starting with `held`

Date: 2026-12-10
Modified: 2026-12-13

- **Decision (owner, 2026-12-10):** a read is named by CRUD (`list` for many rows, `get` for one; `create`, `update`, `delete` for writes), with the noun added when the operation shares its command with others (`list_perks`, `get_skill`); a rule keeps its verb (`level_up`, `take_perk`, `spend`, `cast`, `rest`, `craft`, `learn`, `trade`, `start`, `step`, `replay`, `check`). What a character has is "a character's perks", never `held`; `owned` is for items only. "Held" in its plain sense stays: a concentration spell held, an item or a weapon held, AP held (`actions` `held`, `held_spent`), the conditions' `held` durations (`conditions`, `rest`), and `held_template`.
- **Decision:** the `held` names of BE_S08_25 (#597) and BE_S07_05 (#596) are renamed here, in a new branch from `development`, because both were merged before this issue started. Their decision and changelog files stay as written; this file replaces their names:
  - `progression` `operation: held` → `list_perks`; result key `held` → `perks`; each item keeps `perk`, `label`, `type`, `rank`, `modifiers`. (breaking)
  - `ruleset/tests/vectors/held_perks.json` → `list_perks.json`; each vector's `operation` and `name` follow; the expectations are unchanged. [V 2026-12-10, `go test ./...` runs the three vectors over the core, HTTP, MCP, and WebAssembly, and `run_tests.py` in Python]
  - Go `operationHeld` → `operationListPerks`, `heldPerks` → `listPerks`, `heldPerk` → `perkItem`, `heldPerkAt` → `perkItemAt`, `heldResult` → `listPerksResult`, `heldModifiers` → `perkModifiers` (its callers' local `held` → `modifiers`).
  - Python `held_perks` → `list_perks`, `build_held_modifiers` → `build_perk_modifiers` (the local `held` in `_replay_level` → `perk_modifiers`), and the operation is the module constant `PROGRESSION_LIST_PERKS`.
  - The section "The perks a character holds" in `docs/core/progression.md` → "A character's perks" (anchor `#a-characters-perks`); "held features" in `docs/backend/builds.md` → "the character's perks".
- **Decision:** `progression`'s result is one flat object, and `perks` was already `level_up`'s integer (the perks a level-up gives). The result schema's `perks` is now `oneOf` an integer (with `level_up`) and the list (with `list_perks`), so the owner's name is kept and `level_up` is unchanged; `openapi.d.ts` reads it as `number | {...}[]`. [V 2026-12-10, `test_contract.py` validates every result against the contract] The other way, a new name for `level_up`'s count (`perks_gained`), would change `level_up`'s vectors and is left to the owner. [A]
- **Open (phase 2, the audit):** the operations on `development` (2026-12-10), with the proposed rename for each read. A command with no `operation` is one rule and is not listed. Proposed, not applied, until the owner confirms the list: [A]

  | Command | Operations | Proposed |
  | --- | --- | --- |
  | `ammunition` | `recover` | keep (rule) |
  | `author` | `check`, `load`, `effects` | `check` keep; `load` → `get_spell` (one spell by key); `effects` → `list_effects` |
  | `bestiary` | `reveal`, `view` | `reveal` keep (rule, writes knowledge); `view` → `list` (the bestiary's rows as a GM or a player sees them) |
  | `build` | `list`, `apply` | `list` keep (as `catalog`); `apply` keep (rule: replays level-ups) or `create` (owner) |
  | `catalog` | `collections`, `list`, `get` | `collections` → `list_collections`; `list`, `get` keep |
  | `creation` | `rules`, `check`, `finish` | `rules` → `get_rules`; `check` keep; `finish` keep (rule) or `create` (owner) |
  | `dev` | `resource`, `xp`, `level`, `attribute`, `skill`, `condition`, `effect`, `item`, `turns`, `rest`, `perk`, `learn`, `gold` | writes on a session's actor named by noun; `update_<noun>` (`update_resource`, `update_xp`, …) or keep as dev-only (owner); `rest`, `learn` keep |
  | `economy` | `convert`, `trade` | keep (rules) |
  | `encounter` | `start`, `turn_end` | keep (rules) |
  | `hazard` | `detect`, `disarm`, `trigger`, `spell` | keep (rules); `spell` → `cast_on` is clearer (owner) |
  | `progression` | `xp`, `level`, `level_up`, `spend`, `read_skill`, `take_perk`, `point_buy`, `options`, `list_perks` | `read_skill` → `get_skill`; `options` → `list_options`; `xp`, `level` are table reads (`get_xp`, `get_level`) or rules (owner); `level_up`, `spend`, `take_perk`, `point_buy` keep |
  | `session` | `start`, `step`, `replay`, `log` | `start`, `step`, `replay` keep; `log` → `list_entries` (the game log's entries) |
  | `spellcraft` | `craft`, `learn`, `research` | keep (rules) |

  Selectors that are not `operation` (`print` `kind`, `author` `kind`, `attack_sequence` `action`, the session step's `command`) name things, not reads, and are out of the audit.
- **Open:** other uses of "held" for a character's perks, outside the two merged issues: `progression` `take_perk`'s Go parameter `held` and its comments; "held features" in `backend/internal/creation/creation.go` and the stored draft's `_stored.held` in `ruleset/scripts/creation_reference.py`; `combat.json`'s "the attacker's held perks"; and the shared schema definition `heldPerk` (`ruleset/schemas/schema.json`, M3-15, for monster, template, and feature perks; `ruleset_heldPerk` in `openapi.d.ts`) with Python `held_perk_modifiers` and `held_refs`. They are left for phase 2, so this pull request stays the two merged issues' names. [A]
- **Risk:** a client that calls `progression` `operation: held` is refused after this; the only one is the API's own generated types, regenerated here. The frontend does not call it. [V 2026-12-10, `rg` over `frontend/src/app`]
