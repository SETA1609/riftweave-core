# S25 Saved characters, the profile, and a step-by-step creation flow

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S25 Saved characters, the profile, and a step-by-step creation flow

**Goal:** A player makes a character through a flow of pages, one step or a group of steps at a time, in the order the core gives (who: name and sex; race; background; traits; attributes; tag skills; perks; review). The character is saved to a roster that tracks every saved character, as the bestiary tracks monsters, and a single player selects one as the profile: the current character every play page starts from.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `creation` and `stored_actor` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave creation` leads a draft step by step to a finished character.
3. **Page:** `./scripts/app.sh`, then make a character at `/play/character_creation`, find it at `/characters`, play as it, change its inventory and coins, and switch to another, all offline.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "creation|profile"}`; `execute` makes the same character, and its sheet matches step 2.

**Checked:** not yet

**Delivery:** Core. Start with one stored actor, select it on the profile page and compare the saved revision after a session step. S41 adds complete armor sets to the inventory panel. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S25_01_file-character-roster-issues` | PO | File the character roster, profile, and creation flow issues | — | — |
| `GD_S25_02_sex-and-starting-perks` | GD | Sex and the starting perk as creation rules | — | — |
| `BE_S25_03_creation-flow-steps` | BE | The creation command leads a draft step by step (backend) | — | GD_S25_02_sex-and-starting-perks |
| `BE_S25_04_current-character-profile` | BE | The profile: the current character of a single player (backend) | — | — |
| `FE_S25_05_creation-flow-page` | FE | Character creation as a step-by-step flow (frontend) | — | BE_S25_03_creation-flow-steps, FE_S08_12_back-on-every-screen, FE_S27_04_character-summary-store |
| `FE_S25_06_character-roster-page` | FE | The character roster: saved characters tracked like the bestiary (frontend) | — | BE_S25_04_current-character-profile, FE_S27_04_character-summary-store, FE_S08_20_expandable-entity-card, BE_S25_14_race-and-background-on-the-stored-actor, FE_S25_15_profile-store-write |
| `FE_S25_07_current-character-profile-page` | FE | Play as the current character (frontend) | — | BE_S25_04_current-character-profile, FE_S25_06_character-roster-page, FE_S25_15_profile-store-write, GD_S25_17_play-as-the-profile-rules |
| `FE_S25_08_inventory-and-coins` | FE | Inventory, equipment, and coins on the sheet (frontend) | — | FE_S25_07_current-character-profile-page |
| `FE_S25_09_adopt-creator-components` | FE | Use the creator's shared components in the bestiary, the sheet, and the roster (frontend) | — | FE_S25_05_creation-flow-page |
| `BE_S25_10_session-derived-with-creation-perks` | BE | A session's `derived` counts a creation perk's modifiers, like the check and the stored resources (backend) | — | BE_S25_03_creation-flow-steps |
| `FE_S25_11_turns-only-in-the-web-app` | FE | The web app shows turns, never seconds (frontend) | — | FE_S25_05_creation-flow-page |
| `FE_S25_12_drop-stamina-from-the-web-app` | FE | The web app has no stamina pool, as a table plays turns (frontend) | — | FE_S25_05_creation-flow-page |
| `FE_S25_13_drop-the-quick-sheet` | FE | Drop the Quick sheet: the creation flow makes, exports, and prints the character (frontend) | — | FE_S25_05_creation-flow-page, FE_S25_06_character-roster-page |
| `BE_S25_14_race-and-background-on-the-stored-actor` | BE | A stored actor keeps its race and its background (backend) | — | — |
| `FE_S25_15_profile-store-write` | FE | Select and clear the current character in the web app (frontend) | — | BE_S25_04_current-character-profile |
| `PO_S25_16_file-roster-prerequisites` | PO | File what the roster needs: race and background on the actor, and a profile write | — | — |
| `GD_S25_17_play-as-the-profile-rules` | GD | How play starts from the profile and writes back to the character (rules) | — | BE_S25_04_current-character-profile, FE_S25_15_profile-store-write |
| `FE_S25_18_play-pages-start-from-the-profile` | FE | The sheet, the attack form, the playthrough, and a new session start from the profile (frontend) | — | FE_S25_07_current-character-profile-page, GD_S25_17_play-as-the-profile-rules |
| `FE_S25_19_session-saves-write-back-to-the-character` | FE | A session's changes are written back to the profile's character (frontend) | — | FE_S25_18_play-pages-start-from-the-profile |
| `QA_S25_20_green-frontend-ci` | QA | The frontend check passes again (frontend) | — | — |

**GitHub:** story [#492](https://github.com/SETA1609/riftweave-core/issues/492); tasks [`PO_S25_01_file-character-roster-issues` #485](https://github.com/SETA1609/riftweave-core/issues/485), [`GD_S25_02_sex-and-starting-perks` #486](https://github.com/SETA1609/riftweave-core/issues/486), [`BE_S25_03_creation-flow-steps` #487](https://github.com/SETA1609/riftweave-core/issues/487), [`BE_S25_04_current-character-profile` #488](https://github.com/SETA1609/riftweave-core/issues/488), [`FE_S25_05_creation-flow-page` #489](https://github.com/SETA1609/riftweave-core/issues/489), [`FE_S25_06_character-roster-page` #490](https://github.com/SETA1609/riftweave-core/issues/490), [`FE_S25_07_current-character-profile-page` #491](https://github.com/SETA1609/riftweave-core/issues/491).

**Done when:** every issue above is done, and in the web app a player makes a character step by step, finds it in the roster, plays as it, and switches to another character from the header, all offline.

**Closed issues:**

- [x] `PO_S25_01_file-character-roster-issues` File the character roster, profile, and creation flow issues (#493, 2026-11-25)
- [x] `GD_S25_02_sex-and-starting-perks` Sex and the starting perk as creation rules (#509, 2026-11-29)
- [x] `BE_S25_04_current-character-profile` The profile: the current character of a single player (backend) (#510, 2026-12-01)
- [x] `BE_S25_03_creation-flow-steps` The creation command leads a draft step by step (backend) (#527, 2026-12-04)
- [x] `FE_S25_05_creation-flow-page` Character creation as a step-by-step flow (frontend) (#541, 2026-12-07)
- [x] `FE_S25_11_turns-only-in-the-web-app` The web app shows turns, never seconds (frontend) (#568, 2026-12-09)
- [x] `FE_S25_12_drop-stamina-from-the-web-app` The web app has no stamina pool, as a table plays turns (frontend) (#569, 2026-12-09)
- [x] `FE_S25_09_adopt-creator-components` Use the creator's shared components in the bestiary, the sheet, and the roster (frontend) (#570, 2026-12-09)
- [x] `BE_S25_10_session-derived-with-creation-perks` A session's `derived` counts a creation perk's modifiers, like the check and the stored resources (backend) (#571, 2026-12-09)
- [x] `PO_S25_16_file-roster-prerequisites` File what the roster needs: race and background on the actor, and a profile write (#632, 2026-12-12)
- [x] `BE_S25_14_race-and-background-on-the-stored-actor` A stored actor keeps its race and its background (backend) (#634, 2026-12-13)
- [x] `FE_S25_15_profile-store-write` Select and clear the current character in the web app (frontend) (#635, 2026-12-13)
- [x] `FE_S25_06_character-roster-page` The character roster: saved characters tracked like the bestiary (frontend) (#644, 2026-12-13)
- [x] `GD_S25_17_play-as-the-profile-rules` How play starts from the profile and writes back to the character (rules) (#722, 2026-12-27)
