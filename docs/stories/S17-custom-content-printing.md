# S17 Custom content and printing

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S17 Custom content and printing

**Goal:** Players and GMs author spells and monsters and print characters, spell cards, and stat blocks from the web app, over commands an agent also calls (PO_S23_02).

**Type:** core

**Check it:**

1. **Rules:** `cd backend && go test ./...` passes; the print tests check the numbers' `data-` attributes.
2. **Backend:** `riftweave print` prints a character, a spell card sheet, and a custom monster.
3. **Page:** `./scripts/app.sh`, then `/play/spell_creation` authors a spell; the print pages show the same numbers as step 2.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "print|author"}`; `execute` prints the same character, and the numbers match.

**Checked:** not yet

**Delivery:** Core. Author a spell or monster and compare the `print` output to the page and the agent result for the same saved row. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S09_01_spell-author-wasm` | BE | A spell editor page over the author command (backend) | APP-22 | APP-10, APP-14 |
| `FE_S09_02_spell-editor-page` | FE | A spell editor page over the author command (frontend) | APP-22 | BE_S09_01_spell-author-wasm, APP-10, APP-14 |
| `BE_S09_03_print-character-cli` | BE | Print the current character from both apps (backend) | APP-39 | BE_S07_03_character-list-cli |
| `FE_S09_04_print-character-page` | FE | Print the current character from both apps (frontend) | APP-39 | BE_S09_03_print-character-cli, FE_S07_04_character-list-page |
| `BE_S09_05_spell-cards-print` | BE | Spell cards, and custom spells printed as cards (backend) | APP-40 | APP-10, BE_S09_01_spell-author-wasm, BE_S09_03_print-character-cli |
| `FE_S17_17_spell-cards-page` | FE | Spell cards, and custom spells printed as cards (frontend) | FE_S09_06_spell-cards-page, APP-40 | BE_S09_05_spell-cards-print, APP-10, FE_S09_02_spell-editor-page, FE_S09_04_print-character-page |
| `BE_S09_07_custom-monster-print` | BE | Custom NPCs and monsters, printed (backend) | APP-41 | BE_S08_05_bestiary-knowledge-cli, BE_S09_03_print-character-cli |
| `FE_S17_18_print-layouts-design` | FE | Ink-light A4 print for the sheet and the stat block | FE_S22_09_print-layouts-design | FE_S09_04_print-character-page, FE_S16_08_custom-monster-page, FE_S22_02_design-tokens-and-fonts |

**GitHub:** story [#266](https://github.com/SETA1609/riftweave-core/issues/266); tasks [`BE_S09_01_spell-author-wasm` #314](https://github.com/SETA1609/riftweave-core/issues/314), [`FE_S09_02_spell-editor-page` #315](https://github.com/SETA1609/riftweave-core/issues/315), [`BE_S09_03_print-character-cli` #316](https://github.com/SETA1609/riftweave-core/issues/316), [`FE_S09_04_print-character-page` #317](https://github.com/SETA1609/riftweave-core/issues/317), [`BE_S09_05_spell-cards-print` #318](https://github.com/SETA1609/riftweave-core/issues/318), [`FE_S17_17_spell-cards-page` #319](https://github.com/SETA1609/riftweave-core/issues/319), [`BE_S09_07_custom-monster-print` #320](https://github.com/SETA1609/riftweave-core/issues/320), [`FE_S16_08_custom-monster-page` #321](https://github.com/SETA1609/riftweave-core/issues/321).

**Done when:** every issue above is done, and the web app and the commands author a spell, print a character, a spell card sheet, and a custom monster, and the printed numbers equal the commands'.

**Closed issues:**

- [x] `BE_S09_01_spell-author-wasm` A spell editor page over the author command (backend) (#436, 2026-11-22)
- [x] `BE_S09_03_print-character-cli` Print the current character from both apps (backend) (#437, 2026-11-22)
- [x] `FE_S09_04_print-character-page` Print the current character from both apps (frontend) (#446, 2026-11-23)
- [x] `FE_S09_02_spell-editor-page` A spell editor page over the author command (frontend) (#447, 2026-11-23)
- [x] `BE_S09_05_spell-cards-print` Spell cards, and custom spells printed as cards (backend) (#544, 2026-12-07)
- [x] `BE_S09_07_custom-monster-print` Custom NPCs and monsters, printed (backend) (#545, 2026-12-09)
