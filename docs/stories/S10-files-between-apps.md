# S10 Files and characters between apps

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S10 Files and characters between apps

**Goal:** A file, a character, or a build made in one app opens in the other, and a character is created in either app through one form that the core checks step by step. The form became a step-by-step flow in S00 (FE_S07_09 dropped for FE_S25_05, 2026-11-24).

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `build`, `creation`, and `characters` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave build` makes a character from a suggested build; `riftweave file` exports it.
3. **Page:** `./scripts/app.sh`, then `/characters`: a new character from a build, exported, then imported back at `/import`.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "build|file"}`; `execute` builds and exports a character, and the file opens in the app.

**Checked:** not yet

**Delivery:** Core. Use one suggested build with `build` and `file`, FE_S07_06 and the agent tools. Compare the exported actor after opening it in both clients. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `APP-30` | BE, FE | A file made in one app opens in the other | — | APP-16, APP-26 |
| `BE_S07_03_character-list-cli` | BE | A character list, and characters travel between players and the GM as files (backend) | APP-33 | APP-30 |
| `FE_S07_04_character-list-page` | FE | A character list, and characters travel between players and the GM as files (frontend) | APP-33 | BE_S07_03_character-list-cli, APP-30 |
| `BE_S07_05_character-from-build-cli` | BE | A new character from a suggested build, in both apps (backend) | APP-38 | M5-47, BE_S08_24_player-level-up-options, BE_S07_03_character-list-cli, BE_S07_08_character-creation-command |
| `FE_S10_07_character-from-build-page` | FE | A new character from a suggested build, in both apps (frontend) | FE_S07_06_character-from-build-page, APP-38 | BE_S07_05_character-from-build-cli, M5-47, FE_S10_08_player-session-page, FE_S07_04_character-list-page, FE_S25_05_creation-flow-page |
| `GD_S07_07_creation-rules-as-data` | GD | The character creation numbers as data | — | — |
| `BE_S07_08_character-creation-command` | BE | Character creation as one command that checks a draft step by step (backend) | — | GD_S07_07_creation-rules-as-data |
| `FE_S07_09_character-creation-cv-form` | FE | Character creation as a form laid out like a CV (frontend) | — | BE_S07_08_character-creation-command, FE_S08_12_back-on-every-screen |
| `FE_S07_10_import-checks-the-character-block` | FE | Importing a character file checks its sync block before anything is stored (frontend) | — | — |
| `FE_S10_08_player-session-page` | FE | Advance the saved character in the player session | FE_S08_02_player-session-page, APP-31 | BE_S08_24_player-level-up-options, BE_S08_25_player-perk-list, BE_S08_26_player-spell-list, APP-27, APP-30 |

**GitHub:** story [#264](https://github.com/SETA1609/riftweave-core/issues/264); tasks [`BE_S07_03_character-list-cli` #295](https://github.com/SETA1609/riftweave-core/issues/295), [`FE_S07_04_character-list-page` #296](https://github.com/SETA1609/riftweave-core/issues/296), [`BE_S07_05_character-from-build-cli` #297](https://github.com/SETA1609/riftweave-core/issues/297), [`FE_S10_07_character-from-build-page` #298](https://github.com/SETA1609/riftweave-core/issues/298), [`GD_S07_07_creation-rules-as-data` #299](https://github.com/SETA1609/riftweave-core/issues/299), [`BE_S07_08_character-creation-command` #300](https://github.com/SETA1609/riftweave-core/issues/300), [`FE_S07_09_character-creation-cv-form` #301](https://github.com/SETA1609/riftweave-core/issues/301).

**Done when:** every issue above is done, and a character made from a build in the frontend opens in the agent CLI and back, as files (the human CLI is retired, PO_S23_02).

**Closed issues:**

- [x] `GD_S07_07_creation-rules-as-data` The character creation numbers as data (#393, 2026-11-20)
- [x] `BE_S07_03_character-list-cli` A character list, and characters travel between players and the GM as files (backend) (#396, 2026-11-20)
- [x] `FE_S07_04_character-list-page` A character list, and characters travel between players and the GM as files (frontend) (#425, 2026-11-21)
- [x] `BE_S07_08_character-creation-command` Character creation as one command that checks a draft step by step (backend) (#426, 2026-11-21)
- [x] `FE_S07_09_character-creation-cv-form` Character creation as a form laid out like a CV (frontend) (dropped, 2026-11-24)
- [x] `BE_S07_05_character-from-build-cli` A new character from a suggested build, in both apps (backend) (#596, 2026-12-10)
- [x] `FE_S07_10_import-checks-the-character-block` Importing a character file checks its sync block before anything is stored (frontend) (#684, 2026-12-17)
