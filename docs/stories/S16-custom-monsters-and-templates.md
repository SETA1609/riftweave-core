# S16 Custom monsters and character templates

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S16 Custom monsters and character templates

**Goal:** A GM builds their own monster the way a player builds a character: the same attributes, skills, perks, and derived stats from the same formulas, with none of a player's limits (no point-buy, no attribute cap, no perk prerequisites, any level). And a character can take on a template later in play, such as a lich, a vampire, or a werebeast (wolf, bear, and others), which adds attributes, skills, pools (HP, MP, SP, AP), and perks on top of what the character already is, and can be taken off again.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `monster_sheet` and `character_template` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave monster_sheet` builds a custom monster past a player's caps; `riftweave character_template` puts on and takes off the lich.
3. **Page:** `./scripts/app.sh`, then the custom monster editor saves that monster; the sheet takes on a werewolf template and drops it.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "monster|template"}`; `execute` the same build, and the stat block matches step 2.

**Checked:** not yet

**Delivery:** Core. Apply one template using `character_template`, inspect the character sheet and remove it again. Compare `derived` before, during and after the change. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S20_01_file-custom-monster-and-template-issues` | PO | File the custom monster and character template issues | — | — |
| `PO_S20_10_template-grant-answer` | PO | Record who may take a character template | — | — |
| `GD_S20_02_custom-monster-rules` | GD | A custom monster computes like a character, without a player's limits | — | — |
| `BE_S20_03_custom-monster-editor-cli` | BE | Build and save a custom monster in the CLI and the TUI (backend) | — | GD_S20_02_custom-monster-rules, BE_S09_07_custom-monster-print |
| `FE_S16_09_custom-monster-editor-page` | FE | Build and save a custom monster in the app (frontend) | FE_S20_04_custom-monster-editor-page | BE_S20_03_custom-monster-editor-cli, BE_S20_12_custom-monster-template-choice, FE_S16_08_custom-monster-page, GD_S20_11_monster-balance-guideline |
| `GD_S20_05_character-template-model` | GD | Character templates: a reusable change that adds attributes, skills, pools, and perks | — | — |
| `GD_S20_06_undead-templates` | GD | Undead templates: lich and vampire | — | GD_S20_05_character-template-model |
| `GD_S16_10_werebeast-templates` | GD | Werebeast templates: werewolf, werebear, and others | GD_S20_07_werebeast-templates | GD_S20_05_character-template-model, GD_S20_13_template-slot-naming, DE_S11_09_base-perk-schema |
| `BE_S20_08_templates-on-a-character-cli` | BE | Take on and remove a template on a saved character (backend) | — | GD_S20_05_character-template-model |
| `FE_S20_09_templates-on-the-sheet-page` | FE | A character's templates on the sheet in the app (frontend) | — | BE_S20_08_templates-on-a-character-cli |
| `GD_S20_11_monster-balance-guideline` | GD | A guideline that says whether a custom monster is balanced, never a limit | — | GD_S20_02_custom-monster-rules |
| `BE_S20_12_custom-monster-template-choice` | BE | A custom monster picks its templates and its base, and lists the options (backend) | — | BE_S20_14_template-slot-naming-backend |
| `GD_S20_13_template-slot-naming` | GD | One name for templates: a template is named by its slot (ruleset) | — | — |
| `BE_S20_14_template-slot-naming-backend` | BE | One name for templates in the core, the contract, and the MCP tools (backend) | — | GD_S20_13_template-slot-naming |
| `PO_S20_15_file-template-naming-issues` | PO | File the template naming issues and update the issues that use the old words | — | — |
| `GD_S20_16_template-only-perks` | GD | A perk only a template grants cannot be taken at a level up (ruleset) | — | — |
| `BE_S20_17_take-perk-refuses-template-only-perks` | BE | The Go take_perk refuses a perk only a template grants (backend) | — | GD_S20_16_template-only-perks |
| `FE_S16_08_custom-monster-page` | FE | Custom NPCs and monsters, printed (frontend) | FE_S09_08_custom-monster-page, APP-41 | BE_S09_07_custom-monster-print, FE_S08_06_bestiary-page, FE_S09_04_print-character-page |
| `FE_S16_11_bestiary-design` | FE | The bestiary and its stat block in the design guide's layout | FE_S22_08_bestiary-design | FE_S08_06_bestiary-page, FE_S22_03_color-and-phase-badges, FE_S22_04_roll-target-and-meters, FE_S16_09_custom-monster-editor-page |

**Done when:** every issue above is done; a GM saves a custom monster built past a player's caps and its stat block matches `monster_sheet`; a character takes on the lich and a werewolf template and drops one again, and its sheet matches the `derived` vectors each time.

**Closed issues:**

- [x] `PO_S20_01_file-custom-monster-and-template-issues` File the custom monster and character template issues (#412, 2026-11-20)
- [x] `PO_S20_10_template-grant-answer` Record who may take a character template (#414, 2026-11-20; closed by PO_S00_10)
- [x] `GD_S20_02_custom-monster-rules` A custom monster computes like a character, without a player's limits (#438, 2026-11-23)
- [x] `GD_S20_05_character-template-model` Character templates: a reusable change that adds attributes, skills, pools, and perks (#482, 2026-11-27)
- [x] `BE_S20_03_custom-monster-editor-cli` Build and save a custom monster in the CLI and the TUI (backend) (#620, 2026-12-11)
- [x] `BE_S20_08_templates-on-a-character-cli` Take on and remove a template on a saved character (backend) (#619, 2026-12-12)
- [x] `BE_S20_12_custom-monster-template-choice` A custom monster picks its templates and its base, and lists the options (backend) (#628, 2026-12-12)
- [x] `BE_S20_14_template-slot-naming-backend` One name for templates in the core, the contract, and the MCP tools (backend) (#628, 2026-12-12)
- [x] `GD_S20_13_template-slot-naming` One name for templates: a template is named by its slot (ruleset) (#628, 2026-12-12)
- [x] `PO_S20_15_file-template-naming-issues` File the template naming issues and update the issues that use the old words (#628, 2026-12-12)
- [x] `GD_S20_06_undead-templates` Undead templates: lich and vampire (#637, 2026-12-13)
- [x] `FE_S20_09_templates-on-the-sheet-page` A character's templates on the sheet in the app (frontend) (#646, 2026-12-13)
- [x] `GD_S20_16_template-only-perks` A perk only a template grants cannot be taken at a level up (ruleset) (#688, 2026-12-17)
- [x] `GD_S20_11_monster-balance-guideline` A guideline that says whether a custom monster is balanced, never a limit (#691, 2026-12-17)
- [x] `BE_S20_17_take-perk-refuses-template-only-perks` The Go take_perk refuses a perk only a template grants (backend) (#693, 2026-12-18)
