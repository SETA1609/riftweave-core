# S08 Play sessions in both apps

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S08 Play sessions in both apps

**Goal:** A player and a GM run their part of a session in either app: the player's character, items and crafting, the bestiary, encounters with a menu of what a character can do on their turn and what it costs, and a compendium of every table, with a way back from every screen.

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S08_01_player-session-cli` | BE | A player's own session: level up, perks, spells, and crafting (backend) | APP-31 | APP-27, APP-30 |
| `FE_S08_02_player-session-page` | FE | A player's own session: level up, perks, spells, and crafting (frontend) | APP-31 | BE_S08_24_player-level-up-options, BE_S08_25_player-perk-list, BE_S08_26_player-spell-list, APP-27, APP-30 |
| `BE_S08_03_item-lookup-craft-preview` | BE | Look up items, and see what a craft is expected to give (backend) | APP-32 | APP-27, BE_S08_10_compendium-catalog-cli |
| `FE_S08_04_item-lookup-page` | FE | Look up items (frontend) | APP-32 | BE_S08_27_item-lookup-catalog, APP-27 |
| `BE_S08_05_bestiary-knowledge-cli` | BE | A bestiary, and the GM decides what the players know (backend) | APP-29 | APP-26, APP-27, BE_S08_10_compendium-catalog-cli |
| `FE_S08_06_bestiary-page` | FE | A bestiary, and the GM decides what the players know (frontend) | APP-29 | BE_S08_05_bestiary-knowledge-cli, APP-26, APP-27 |
| `BE_S08_07_encounter-tracker-cli` | BE | An offline encounter tracker: initiative and whose turn it is (backend) | APP-34 | BE_S07_03_character-list-cli, GD_S19_09_initiative-ties |
| `FE_S08_08_encounter-tracker-page` | FE | An offline encounter tracker: initiative and whose turn it is (frontend) | APP-34 | BE_S08_07_encounter-tracker-cli, FE_S07_04_character-list-page |
| `PO_S08_09_file-compendium-creation-form-issues` | PO | File the compendium, back button, and creation form issues | — | — |
| `BE_S08_10_compendium-catalog-cli` | BE | A compendium of every table to study a build: the catalog command and the CLI screen (backend) | — | APP-27 |
| `FE_S08_11_compendium-tables-page` | FE | A compendium of every table to study a build (frontend) | — | BE_S08_10_compendium-catalog-cli, FE_S08_12_back-on-every-screen |
| `FE_S08_12_back-on-every-screen` | FE | A Back button on every screen | — | — |
| `PO_S08_13_file-action-menu-issues` | PO | File the action menu issues | — | — |
| `GD_S08_14_action-menu-rules` | GD | What a character can do on their turn, and what it costs: the action menu rules | — | GD_S05_01_loadout-attacks-melee-ladders, GD_S05_02_fighting-stances, GD_S05_03_defense-perk-ladders, GD_S05_04_trip-and-disarm |
| `BE_S08_15_action-menu-command-cli` | BE | What a character can do on their turn, and what it costs: the action menu command and the CLI screen (backend) | — | GD_S08_14_action-menu-rules, BE_S08_07_encounter-tracker-cli |
| `FE_S08_16_action-menu-page` | FE | What a character can do on their turn, and what it costs: the action menu in the app (frontend) | — | BE_S08_15_action-menu-command-cli, FE_S08_08_encounter-tracker-page |
| `FE_S08_17_pinned-navbar` | FE | A navbar pinned on top, with a burger menu on mobile | — | FE_S11_01_frontend-i18next |
| `FE_S08_18_navbar-primary-links` | FE | A short navbar: only the primary entries inline, the rest in the menu | — | FE_S08_17_pinned-navbar |
| `BE_S08_19_character-portrait` | BE | A portrait on the character file (backend) | — | — |
| `FE_S08_20_expandable-entity-card` | FE | A list card that expands to show a character or a monster (frontend) | — | BE_S08_19_character-portrait, FE_S08_06_bestiary-page |
| `FE_S08_21_character-and-monster-pages` | FE | A page for one character and one monster (frontend) | — | FE_S08_20_expandable-entity-card |
| `PO_S08_22_file-navbar-redesign-issue` | PO | File the navbar redesign issue | — | — |
| `FE_S08_23_navbar-clean-menu-panel` | FE | A clean navbar: every entry in one menu panel | — | FE_S08_17_pinned-navbar |
| `BE_S08_27_item-lookup-catalog` | BE | Look up every item, crafted ones too, and filter by price (backend) | — | APP-27, BE_S08_10_compendium-catalog-cli |
| `BE_S08_28_craft-preview-command` | BE | See what a craft is expected to give (backend) | — | GD_S15_01_crafting-module, BE_S08_27_item-lookup-catalog |
| `FE_S08_29_craft-preview-page` | FE | See what a craft is expected to give (frontend) | — | BE_S08_28_craft-preview-command, FE_S08_04_item-lookup-page |

| `BE_S08_24_player-level-up-options` | BE | What a character can take at a level up (backend) | — | APP-27, APP-30 |
| `BE_S08_25_player-perk-list` | BE | The perks a character holds, their ranks, and what each modifies (backend) | — | APP-27, APP-30 |
| `BE_S08_30_unpend-modifier-targets-in-vectors` | BE | The modifier targets the perk-list vector applies are no longer pending, and the contract diagram has the game log | — | BE_S08_25_player-perk-list, BE_S30_01_game-log |
| `PO_S08_31_file-arena-issues` | PO | File the arena issues | — | — |
| `BE_S08_32_arena-command` | BE | An arena: one character against a monster, turn by turn, with every round's AP accounted for (backend) | — | BE_S08_15_action-menu-command-cli |
| `BE_S08_33_arena-mcp-tools` | BE | Fight in the arena from MCP: held arena tools and the AP audit (backend) | — | BE_S08_32_arena-command |
| `FE_S08_34_arena-page` | FE | Fight in the arena, turn by turn, in the app (frontend) | — | BE_S08_32_arena-command, FE_S08_16_action-menu-page, BE_S08_36_arena-fighters-from-actor-and-monster, BE_S08_42_arena-party-fighters-from-actors |
| `QA_S08_35_arena-prose-playtests` | QA | Arena playtests written in prose, run by an agent that checks every round's AP | — | BE_S08_33_arena-mcp-tools, BE_S08_36_arena-fighters-from-actor-and-monster, BE_S08_42_arena-party-fighters-from-actors, QA_S01_07_driver-plays-the-rules |
| `BE_S08_36_arena-fighters-from-actor-and-monster` | BE | The arena builds its fighters from a stored actor and a monster key (backend) | — | BE_S08_32_arena-command, GD_S08_41_arena-fighter-build-rules |
| `PO_S08_37_file-arena-fighter-builder` | PO | File the arena's missing step: fighters from an actor and a monster | — | — |
| `BE_S08_38_arena-summon-fighters` | BE | A summon is a fighter in the arena, with its own initiative (backend) | — | BE_S06_08_casting-makes-summon-records, BE_S08_36_arena-fighters-from-actor-and-monster |
| `FE_S08_39_arena-summon-board` | FE | The arena board shows the player's summons, up to four, each with its own turn (frontend) | — | BE_S08_38_arena-summon-fighters, FE_S08_34_arena-page |
| `QA_S08_40_arena-summoner-playtests` | QA | Arena playtests of the three summoner styles and the minion spells | — | BE_S08_38_arena-summon-fighters, BE_S06_09_commanding-and-bonds-on-records, QA_S08_35_arena-prose-playtests |
| `BE_S08_26_player-spell-list` | BE | A character's spells with their cost, and the spells it researched (backend) | — | APP-27, APP-30 |
| `GD_S08_41_arena-fighter-build-rules` | GD | The arena builds a fighter from who it is: the rules (ruleset) | — | BE_S08_32_arena-command |
| `BE_S08_42_arena-party-fighters-from-actors` | BE | The arena builds the party's fighters from stored actors (backend) | — | BE_S08_36_arena-fighters-from-actor-and-monster, GD_S08_41_arena-fighter-build-rules |
| `BE_S08_43_session-step-null-input-and-panic-recovery` | BE | A session step with a null input no longer panics, and a panic cannot kill the MCP server (backend) | — | — |
| `FE_S08_44_confirm-before-deleting-a-save` | FE | Deleting a saved game asks first (frontend) | — | — |

**GitHub:** story [#265](https://github.com/SETA1609/riftweave-core/issues/265); tasks [`BE_S08_01_player-session-cli` #302](https://github.com/SETA1609/riftweave-core/issues/302), [`FE_S08_02_player-session-page` #303](https://github.com/SETA1609/riftweave-core/issues/303), [`BE_S08_03_item-lookup-craft-preview` #304](https://github.com/SETA1609/riftweave-core/issues/304), [`FE_S08_04_item-lookup-page` #305](https://github.com/SETA1609/riftweave-core/issues/305), [`BE_S08_05_bestiary-knowledge-cli` #306](https://github.com/SETA1609/riftweave-core/issues/306), [`FE_S08_06_bestiary-page` #307](https://github.com/SETA1609/riftweave-core/issues/307), [`BE_S08_07_encounter-tracker-cli` #308](https://github.com/SETA1609/riftweave-core/issues/308), [`FE_S08_08_encounter-tracker-page` #309](https://github.com/SETA1609/riftweave-core/issues/309), [`PO_S08_09_file-compendium-creation-form-issues` #310](https://github.com/SETA1609/riftweave-core/issues/310), [`BE_S08_10_compendium-catalog-cli` #311](https://github.com/SETA1609/riftweave-core/issues/311), [`FE_S08_11_compendium-tables-page` #312](https://github.com/SETA1609/riftweave-core/issues/312), [`FE_S08_12_back-on-every-screen` #313](https://github.com/SETA1609/riftweave-core/issues/313), [`PO_S08_13_file-action-menu-issues` #386](https://github.com/SETA1609/riftweave-core/issues/386), [`GD_S08_14_action-menu-rules` #387](https://github.com/SETA1609/riftweave-core/issues/387), [`BE_S08_15_action-menu-command-cli` #388](https://github.com/SETA1609/riftweave-core/issues/388), [`FE_S08_16_action-menu-page` #389](https://github.com/SETA1609/riftweave-core/issues/389).

**Done when:** every issue above is done, and each screen exists in the frontend with a way back, each command it uses is an MCP tool (no terminal screen is built, PO_S23_02), and its session steps replay the same in Python and Go.
