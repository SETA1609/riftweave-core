# S08 Play sessions in both apps

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S08 Play sessions in both apps

**Goal:** A player and a GM run their part of a session in either app: the player's character, items and crafting, the bestiary, encounters with a menu of what a character can do on their turn and what it costs, and a compendium of every table, with a way back from every screen.

**Delivery:** Core. For crafting follow GD_S08_45 → BE_S08_28 → FE_S08_29 → QA_S08_46. For a fight follow GD_S08_41 → BE_S08_42 → FE_S08_34 → QA_S08_35. QA_S08_40 repeats the ordinary fight with an S06 summon after QA_S08_35. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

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
| `BE_S08_28_craft-preview-command` | BE | Preview and craft a basic recipe (backend) | — | BE_S08_27_item-lookup-catalog, GD_S08_45_basic-craft |
| `FE_S08_29_craft-preview-page` | FE | Preview and craft a basic recipe (frontend) | — | BE_S08_28_craft-preview-command, FE_S08_04_item-lookup-page |

| `BE_S08_24_player-level-up-options` | BE | What a character can take at a level up (backend) | — | APP-27, APP-30 |
| `BE_S08_25_player-perk-list` | BE | The perks a character holds, their ranks, and what each modifies (backend) | — | APP-27, APP-30 |
| `BE_S08_30_unpend-modifier-targets-in-vectors` | BE | The modifier targets the perk-list vector applies are no longer pending, and the contract diagram has the game log | — | BE_S08_25_player-perk-list, BE_S30_01_game-log |
| `PO_S08_31_file-arena-issues` | PO | File the arena issues | — | — |
| `BE_S08_32_arena-command` | BE | An arena: one character against a monster, turn by turn, with every round's AP accounted for (backend) | — | BE_S08_15_action-menu-command-cli |
| `BE_S08_33_arena-mcp-tools` | BE | Fight in the arena from MCP: held arena tools and the AP audit (backend) | — | BE_S08_32_arena-command |
| `FE_S08_34_arena-page` | FE | Fight in the arena, turn by turn, in the app (frontend) | — | BE_S08_32_arena-command, FE_S08_16_action-menu-page, BE_S08_36_arena-fighters-from-actor-and-monster, BE_S08_42_arena-party-fighters-from-actors |
| `QA_S08_35_arena-prose-playtests` | QA | Arena playtests written in prose, run by an agent that checks every round's AP | — | BE_S08_33_arena-mcp-tools, BE_S08_36_arena-fighters-from-actor-and-monster, BE_S08_42_arena-party-fighters-from-actors, QA_S01_07_driver-plays-the-rules, FE_S08_34_arena-page, FE_S32_05_register-page-tools |
| `BE_S08_36_arena-fighters-from-actor-and-monster` | BE | The arena builds its fighters from a stored actor and a monster key (backend) | — | BE_S08_32_arena-command, GD_S08_41_arena-fighter-build-rules |
| `PO_S08_37_file-arena-fighter-builder` | PO | File the arena's missing step: fighters from an actor and a monster | — | — |
| `BE_S08_38_arena-summon-fighters` | BE | A summon is a fighter in the arena, with its own initiative (backend) | — | BE_S06_08_casting-makes-summon-records, BE_S08_36_arena-fighters-from-actor-and-monster |
| `FE_S08_39_arena-summon-board` | FE | The arena board shows the player's summons, up to four, each with its own turn (frontend) | — | BE_S08_38_arena-summon-fighters, FE_S08_34_arena-page, BE_S06_09_commanding-and-bonds-on-records |
| `QA_S08_40_arena-summoner-playtests` | QA | Arena playtests of the three summoner styles and the minion spells | — | BE_S08_38_arena-summon-fighters, BE_S06_09_commanding-and-bonds-on-records, QA_S08_35_arena-prose-playtests, FE_S08_39_arena-summon-board |
| `BE_S08_26_player-spell-list` | BE | A character's spells with their cost, and the spells it researched (backend) | — | APP-27, APP-30 |
| `GD_S08_41_arena-fighter-build-rules` | GD | The arena builds a fighter from who it is: the rules (ruleset) | — | BE_S08_32_arena-command |
| `BE_S08_42_arena-party-fighters-from-actors` | BE | The arena builds the party's fighters from stored actors (backend) | — | BE_S08_36_arena-fighters-from-actor-and-monster, GD_S08_41_arena-fighter-build-rules |
| `BE_S08_43_session-step-null-input-and-panic-recovery` | BE | A session step with a null input no longer panics, and a panic cannot kill the MCP server (backend) | — | — |
| `FE_S08_44_confirm-before-deleting-a-save` | FE | Deleting a saved game asks first (frontend) | — | — |
| `GD_S08_45_basic-craft` | GD | Resolve a basic recipe with one skill check | — | M1-07 |
| `QA_S08_46_verify-basic-craft` | QA | Verify the basic craft across the page and servers | — | FE_S08_29_craft-preview-page, FE_S32_05_register-page-tools |

**GitHub:** story [#265](https://github.com/SETA1609/riftweave-core/issues/265); tasks [`BE_S08_01_player-session-cli` #302](https://github.com/SETA1609/riftweave-core/issues/302), [`FE_S08_02_player-session-page` #303](https://github.com/SETA1609/riftweave-core/issues/303), [`BE_S08_03_item-lookup-craft-preview` #304](https://github.com/SETA1609/riftweave-core/issues/304), [`FE_S08_04_item-lookup-page` #305](https://github.com/SETA1609/riftweave-core/issues/305), [`BE_S08_05_bestiary-knowledge-cli` #306](https://github.com/SETA1609/riftweave-core/issues/306), [`FE_S08_06_bestiary-page` #307](https://github.com/SETA1609/riftweave-core/issues/307), [`BE_S08_07_encounter-tracker-cli` #308](https://github.com/SETA1609/riftweave-core/issues/308), [`FE_S08_08_encounter-tracker-page` #309](https://github.com/SETA1609/riftweave-core/issues/309), [`PO_S08_09_file-compendium-creation-form-issues` #310](https://github.com/SETA1609/riftweave-core/issues/310), [`BE_S08_10_compendium-catalog-cli` #311](https://github.com/SETA1609/riftweave-core/issues/311), [`FE_S08_11_compendium-tables-page` #312](https://github.com/SETA1609/riftweave-core/issues/312), [`FE_S08_12_back-on-every-screen` #313](https://github.com/SETA1609/riftweave-core/issues/313), [`PO_S08_13_file-action-menu-issues` #386](https://github.com/SETA1609/riftweave-core/issues/386), [`GD_S08_14_action-menu-rules` #387](https://github.com/SETA1609/riftweave-core/issues/387), [`BE_S08_15_action-menu-command-cli` #388](https://github.com/SETA1609/riftweave-core/issues/388), [`FE_S08_16_action-menu-page` #389](https://github.com/SETA1609/riftweave-core/issues/389).

**Done when:** Each action works from the page, the command is discoverable with `search` and runnable with `execute`, and its HTTP result and session replay match the Python and Go vectors. Include the arena, summon and recipe checks above.

**Closed issues:**

- [x] `PO_S08_09_file-compendium-creation-form-issues` File the compendium, back button, and creation form issues (#247, 2026-11-18)
- [x] `PO_S08_13_file-action-menu-issues` File the action menu issues (#390, 2026-11-19)
- [x] `BE_S08_10_compendium-catalog-cli` A compendium of every table to study a build: the catalog command and the CLI screen (backend) (#439, 2026-11-23)
- [x] `BE_S08_05_bestiary-knowledge-cli` A bestiary, and the GM decides what the players know (backend) (#448, 2026-11-23)
- [x] `BE_S08_07_encounter-tracker-cli` An offline encounter tracker: initiative and whose turn it is (backend) (#481, 2026-11-24)
- [x] `FE_S08_17_pinned-navbar` A navbar pinned on top, with a burger menu on mobile (#503, 2026-11-27)
- [x] `FE_S08_08_encounter-tracker-page` An offline encounter tracker: initiative and whose turn it is (frontend) (#504, 2026-11-29)
- [x] `FE_S08_12_back-on-every-screen` A Back button on every screen (#506, 2026-11-29)
- [x] `FE_S08_06_bestiary-page` A bestiary, and the GM decides what the players know (frontend) (#507, 2026-11-29)
- [x] `BE_S08_19_character-portrait` A portrait on the character file (backend) (#511, 2026-11-29)
- [x] `FE_S08_11_compendium-tables-page` A compendium of every table to study a build (frontend) (#513, 2026-12-01)
- [x] `PO_S08_22_file-navbar-redesign-issue` File the navbar redesign issue (#531, 2026-12-04)
- [x] `FE_S08_18_navbar-primary-links` A short navbar: only the primary entries inline, the rest in the menu (dropped, 2026-12-04)
- [x] `FE_S08_23_navbar-clean-menu-panel` A clean navbar: every entry in one menu panel (#540, 2026-12-06)
- [x] `BE_S08_01_player-session-cli` A player's own session: level up, perks, spells, and crafting (backend) (#542, 2026-12-07)
- [x] `BE_S08_03_item-lookup-craft-preview` Look up items, and see what a craft is expected to give (backend) (#543, 2026-12-07)
- [x] `BE_S08_27_item-lookup-catalog` Look up every item, crafted ones too, and filter by price (backend) (#586, 2026-12-09)
- [x] `BE_S08_24_player-level-up-options` What a character can take at a level up (backend) (#594, 2026-12-10)
- [x] `BE_S08_25_player-perk-list` The perks a character holds, their ranks, and what each modifies (backend) (#597, 2026-12-10)
- [x] `FE_S08_04_item-lookup-page` Look up items (frontend) (#599, 2026-12-10)
- [x] `BE_S08_30_unpend-modifier-targets-in-vectors` The modifier targets the perk-list vector applies are no longer pending, and the contract diagram has the game log (#602, 2026-12-10)
- [x] `BE_S08_26_player-spell-list` A character's spells with their cost, and the spells it researched (backend) (#614, 2026-12-10)
- [x] `PO_S08_31_file-arena-issues` File the arena issues (#616, 2026-12-11)
- [x] `BE_S08_15_action-menu-command-cli` What a character can do on their turn, and what it costs: the action menu command and the CLI screen (backend) (#618, 2026-12-11)
- [x] `GD_S08_14_action-menu-rules` What a character can do on their turn, and what it costs: the action menu rules (#618, 2026-12-11)
- [x] `FE_S08_20_expandable-entity-card` A list card that expands to show a character or a monster (frontend) (#621, 2026-12-11)
- [x] `BE_S08_32_arena-command` An arena: one character against a monster, turn by turn, with every round's AP accounted for (backend) (#624, 2026-12-12)
- [x] `FE_S08_16_action-menu-page` What a character can do on their turn, and what it costs: the action menu in the app (frontend) (#625, 2026-12-12)
- [x] `FE_S08_21_character-and-monster-pages` A page for one character and one monster (frontend) (#627, 2026-12-12)
- [x] `BE_S08_33_arena-mcp-tools` Fight in the arena from MCP: held arena tools and the AP audit (backend) (#636, 2026-12-13)
- [x] `PO_S08_37_file-arena-fighter-builder` File the arena's missing step: fighters from an actor and a monster (#645, 2026-12-13)
- [x] `GD_S08_41_arena-fighter-build-rules` The arena builds a fighter from who it is: the rules (ruleset) (#680, 2026-12-16)
- [x] `BE_S08_43_session-step-null-input-and-panic-recovery` A session step with a null input no longer panics, and a panic cannot kill the MCP server (backend) (#687, 2026-12-17)
- [x] `FE_S08_44_confirm-before-deleting-a-save` Deleting a saved game asks first (frontend) (#689, 2026-12-17)
- [x] `BE_S08_36_arena-fighters-from-actor-and-monster` The arena builds its fighters from a stored actor and a monster key (backend) (#695, 2026-12-23)
