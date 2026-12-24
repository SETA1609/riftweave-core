# S29 Campaigns and homebrew as modules, and the GM's prep

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S29 Campaigns and homebrew as modules, and the GM's prep

**Goal:** A campaign is a module: its acts and chapters, each with read-aloud text, cues, NPCs, encounters, loot, hazards, maps, and exits to the chapters that may follow, load and validate like any module. The GM's campaign page shows where the table is, the cues and help for this session, and moves the table on, through an exit or by a jump, with every change a session step. Encounters are built, rated for the party, saved, and run in the tracker. Players see what the GM reveals once rooms carry it (S10). Homebrew of every kind (items, perks, races, backgrounds, beside spells) is checked by the core as a core row is, kept in a collection, and shared as a module file another table imports and enables.

**Delivery:** Core authoring and play. Open a single chapter before branching. Check `campaign` with FE_S29_04, `encounter` with FE_S29_06 and `author` with FE_S29_08 and FE_S29_10. Test override conflicts separately from adding a new row. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S29_01_file-dndbeyond-parity-issues` | PO | File the D&D Beyond gaps and the campaign manager as stories | — | — |
| `GD_S29_02_campaign-module-format` | GD | A campaign as a module: chapters, cues, and exits | — | — |
| `BE_S29_03_campaign-command` | BE | The campaign command: where the table is, as session steps (backend) | — | GD_S29_02_campaign-module-format |
| `FE_S29_04_campaign-page` | FE | The GM's campaign page: the chapter, its cues, and the way on (frontend) | — | BE_S29_03_campaign-command |
| `BE_S29_05_saved-encounters` | BE | Saved encounters with a difficulty from the encounter budgets (backend) | — | GD_S14_04_gm-encounter-travel-tools |
| `FE_S29_06_encounter-builder-page` | FE | The encounter builder: pick monsters, see the difficulty, save, and run (frontend) | — | BE_S29_05_saved-encounters |
| `BE_S29_07_homebrew-author-and-module-files` | BE | Homebrew items, perks, races, and backgrounds, checked and packed as a module file (backend) | — | — |
| `FE_S29_08_homebrew-editors-and-collection` | FE | Homebrew editors and the collection (frontend) | — | BE_S29_07_homebrew-author-and-module-files |
| `BE_S29_09_templates-and-overrides-authored` | BE | Character templates and overrides of core rows, made, checked, saved, and exported (backend) | — | BE_S29_07_homebrew-author-and-module-files, GD_S20_05_character-template-model, BE_S20_14_template-slot-naming-backend |
| `FE_S29_10_templates-and-overrides-editors` | FE | Make character templates and overrides of core rows in the app (frontend) | — | BE_S29_09_templates-and-overrides-authored, FE_S29_08_homebrew-editors-and-collection, FE_S20_04_custom-monster-editor-page |

**GitHub:** story [#554](https://github.com/SETA1609/riftweave-core/issues/554); tasks [`PO_S29_01_file-dndbeyond-parity-issues` #546](https://github.com/SETA1609/riftweave-core/issues/546), [`GD_S29_02_campaign-module-format` #547](https://github.com/SETA1609/riftweave-core/issues/547), [`BE_S29_03_campaign-command` #548](https://github.com/SETA1609/riftweave-core/issues/548), [`FE_S29_04_campaign-page` #549](https://github.com/SETA1609/riftweave-core/issues/549), [`BE_S29_05_saved-encounters` #550](https://github.com/SETA1609/riftweave-core/issues/550), [`FE_S29_06_encounter-builder-page` #551](https://github.com/SETA1609/riftweave-core/issues/551), [`BE_S29_07_homebrew-author-and-module-files` #552](https://github.com/SETA1609/riftweave-core/issues/552), [`FE_S29_08_homebrew-editors-and-collection` #553](https://github.com/SETA1609/riftweave-core/issues/553).

**Done when:** every issue above is done, and a GM runs the example campaign from its first chapter through a branch, with its encounters started from the chapter, in the web app, offline, and a homebrew module made in one browser loads in another.

**Closed issues:**

- [x] `PO_S29_01_file-dndbeyond-parity-issues` File the D&D Beyond gaps and the campaign manager as stories (#564, 2026-12-06)
- [x] `GD_S29_02_campaign-module-format` A campaign as a module: chapters, cues, and exits (#698, 2026-12-20)
