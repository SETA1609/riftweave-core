# S00 Process and conventions

Modified: 2026-12-29

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S00 Process and conventions

**Goal:** Issues are easy to file, split, and find: one role per issue, a story for each goal, and tools that read the ids.

**Type:** foundation

**Check it:**

1. `uv run --project tools/devops --locked --no-dev devops-tools roadmap-order --settings-file tools/devops/pyproject.toml show` prints the graph, and no `Needs` names an id no issue has (the tool counts an unknown id as open, so it blocks quietly).
2. Every story file has a Type and Check it ([format](README.md#story-format)).
3. `devops-tools changelog-fragments ... check --branch <issue branch>` passes on an issue branch.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S00_01_issue-splitting-by-role` | PO | Better documentation on how issues should be split, with a table reference | — | M5-76 |
| `PO_S00_54_plan-basic-crafting-story` | PO | Give the basic craft its own story | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_55_plan-workshop-story` | PO | Put the workshop upgrades behind the basic craft | — | PO_S00_51_incremental-feature-delivery |
| `OPS_S00_02_format-data-files` | OPS | Format the data files | M5-52 | M5-51 |
| `PO_S00_56_plan-companion-mount-stories` | PO | Give companions and riding their own stories | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_57_plan-survival-matchup-stories` | PO | Give survival and damage matchups their own stories | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_58_plan-breakthrough-story` | PO | Plan the breakthrough path in S38 | — | PO_S00_51_incremental-feature-delivery |
| `OPS_S00_03_doc-last-changed-stamp` | OPS | Every doc shows when it last changed | M5-53 | — |
| `OPS_S00_04_refresh-stale-story-docs` | OPS | Refresh the story and issue docs after S00 and S17 landed | — | — |
| `OPS_S00_06_faster-python-checks` | OPS | Faster Python checks: reuse validators, cache loot values, run test files side by side | — | — |
| `OPS_S00_07_dispatch-and-string-constants` | OPS | Dispatch by switch or table, and named constants for meaningful strings | — | — |
| `FE_S00_09_frontend-unit-test-gaps` | FE | Unit specs for the frontend code that has none | — | — |
| `PO_S00_10_close-stuck-po-issues` | PO | Close the four PO issues that merged as todo | — | — |
| `PO_S00_52_flush-closed-issues` | PO | Flush closed issues and document the ten-file limit | — | OPS_S00_20_story-branch-flow |
| `PO_S00_11_json-schema-theory` | PO | A theory page on JSON Schema: how it works, why, and for what | — | — |
| `PO_S00_12_file-collection-split-issues` | PO | File the split of a collection into many files | — | — |

| `FE_S00_08_sibling-docs-for-code` | FE | Move the frontend's code comments into sibling Markdown files | — | FE_S11_01_frontend-i18next |

| `FE_S00_05_regenerate-openapi-types` | FE | Regenerate the frontend's API types from the current contract | — | — |
| `OPS_S00_12_code-check-findings` | OPS | Clear the findings of an external code check | — | — |
| `QA_S00_13_unit-specs-start-with-clean-storage` | QA | Every unit spec starts with empty storage, so a saved setting cannot leak between spec files | — | — |
| `PO_S00_13_issue-and-story-bookkeeping` | PO | Close the issues the closer missed, and bring the story tables in line with the issues | — | — |
| `PO_S00_14_file-deferred-issue-splits` | PO | File the splits of the three issues the 2026-12-16 run deferred | — | — |
| `PO_S00_53_retain-story-branches` | PO | Keep merged story branches as the issue history | — | OPS_S00_20_story-branch-flow |
| `PO_S00_18_file-review-high-findings` | PO | File the high findings of the three reviews, and tie the ones an issue already covers | — | — |

| `PO_S00_17_design-review-session-1` | PO | Game design review, session 1: the findings | — | — |

| `PO_S00_16_frontend-review-session-1` | PO | Frontend code review, session 1: the findings | — | — |

| `PO_S00_15_backend-review-session-1` | PO | Backend code review, session 1: the findings | — | — |
| `OPS_S00_20_story-branch-flow` | OPS | One branch per story, issues without a status line, and flushed closed issues | — | — |
| `PO_S00_51_incremental-feature-delivery` | PO | Plan playable core features and their optional overrides | — | OPS_S00_20_story-branch-flow |
| `PO_S00_59_story-types-and-checks` | PO | Give every story a type, and a check a person runs | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_60_checks-for-core-stories` | PO | Say how each core story is checked | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_61_move-issues-to-their-feature` | PO | Move issues to the feature they serve | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_62_modules-over-core-stories` | PO | Name the core story each module overrides | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_63_roadmap-in-check-order` | PO | Order the roadmap by what a person can check | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_64_focus-in-check-order` | PO | Point the focus line at the check order | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_65_number-stories-in-order` | PO | Number the stories in the order of work | — | — |
| `PO_S00_66_release-v0-0-1` | PO | Release v0.0.1 | — | — |
| `PO_S00_68_add-threat-rating-story` | PO | File the threat rating story | — | — |
| `PO_S00_69_easy-core-stories` | PO | File the easy core stories and renumber | — | — |

| `DE_S00_67_collections-read-subdirectories` | DE | Collections read their folders, one row per file | — | — |

**GitHub:** story [#258](https://github.com/SETA1609/riftweave-core/issues/258); tasks [`OPS_S00_02_format-data-files` #276](https://github.com/SETA1609/riftweave-core/issues/276), [`OPS_S00_03_doc-last-changed-stamp` #277](https://github.com/SETA1609/riftweave-core/issues/277).

**Done when:** every issue above is done, and every open issue has a role id and a story; the tooling reads the new ids; the data files and docs carry their format and modified date.

### Changes to the plan

A ticked box is done. Story numbers are the order of work since 2026-12-28: finish the lowest
open story first. Online play comes after 1.0 and stays last.

- [x] One branch per story, issues without a status line, flushed closed issues (`OPS_S00_20`)
- [x] Playable core features with optional override modules (`PO_S00_51`)
- [x] A type and a check for every story; modules name the story they override (`PO_S00_59`, `PO_S00_62`)
- [x] Issues moved to the feature they serve (`PO_S00_61`)
- [x] Roadmap and focus line in check order (`PO_S00_63`, `PO_S00_64`; replaced by the next item)
- [x] Stories numbered in order of work: tooling, parity, 1.0, new rules, content, SRD book, redesign and front-end fixes, online (`PO_S00_65`)
- [x] Threat rating added as `S40`; content, SRD book, redesign, and online moved up one (`PO_S00_68_add-threat-rating-story`)
- [x] A full and a beginner game by modules: loader in `S09`, splits in `S10`, `S11` and `S23` to `S26`; `S09` to `S19` are now `S12` to `S22`, `S20` to `S40` are now `S27` to `S47` (`PO_S00_69_easy-core-stories`)
- [x] Finished stories recorded here and their files removed (`PO_S00_65`)

### Finished stories

Their issues are merged. None has had its check run by a person.

- [x] **Normal forms and data integrity** (was S02): The schemas and data meet the third normal form, with one casing for properties, and an integrity gate keeps them there.
- [x] **Diagrams** (was S03): The data model is drawn from the data, area by area, and the diagrams print.
- [x] **Melee combat** (was S05): Attacks follow the loadout, and melee, stances, defence, and maneuvers have their perk ladders.
- [x] **Turn-based action economy** (was S19): A turn at the table is a set of small, priced choices, as in Fallout and Divinity: Original Sin 2, not one attack or one spell. A move goes a set distance; drawing, swapping, and readying a weapon each have a cost; unspent AP either guards you or carries a little, never into a burst; a fight starts on a partial pool; perks, traits, and conditions can change the pool; a minor spell costs less AP than a major one; and initiative ties break one way everywhere.
- [x] **Go refactor: state machines, dispatch tables, and hash sets** (was S24): The Go backend is faster to change and to read, and no slower to run. The branched functions become state machines, pipelines, and lists of named rules; a handler picked by a name is a table lookup; a membership test that is hot is a hash set; a value with its modifiers is one line; modules come from one registry that orders them by `requires` and loads every module's rows. Behaviour does not change: every vector passes before and after, the benchmarks show each change is no slower, and a complexity gate keeps the functions small from then on.
- [x] **Saved characters, the profile, and a step-by-step creation flow** (was S25): A player makes a character through a flow of pages, one step or a group of steps at a time, in the order the core gives (who: name and sex; race; background; traits; attributes; tag skills; perks; review). The character is saved to a roster that tracks every saved character, as the bestiary tracks monsters, and a single player selects one as the profile: the current character every play page starts from.
- [x] **A resource API guide** (was S26): One written guide says how the API should look before any more endpoints are built: the resources a person works with (rules, characters, creation drafts, the profile, saved games, encounters, the bestiary, settings, files, authoring), each endpoint with its method, path, purpose, and the core command that holds its rule, without code. Every later endpoint issue follows it, and the HTTP server and the browser keep one shape for every resource.
- [x] **Browser storage: IndexedDB laid out for how it is read** (was S27): The web app keeps characters, saved games, the profile, and drafts in IndexedDB the data-oriented way ([docs/theory/indexeddb.md](../theory/indexeddb.md)): small records split by who reads them, an index for each filter and sort a page has, one record per game step instead of the whole game rewritten, one transaction per user action, versioned upgrades tested from every old version, and persistent storage asked for when it matters. The core gets a column index for its lists only where a benchmark shows it pays.

#### Checks still to run

##### Melee combat (was S05)

- [ ] Checked by a person

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `combat`, `stance`, and `attack_sequence` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave attack_sequence` runs a full attack and a jab with their AP.
3. **Page:** `./scripts/app.sh`, then `/play/attack`: a full attack, a stance toggle, a shield block, a trip, and a disarm each show the command's numbers.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "attack|stance"}`; `execute` a plan that toggles a stance and attacks; the numbers match step 2.

##### Turn-based action economy (was S19)

- [ ] Checked by a person

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `actions` and `action_menu` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave action_menu` prices a move, a draw, a swap, and a guard at pool 3 and pool 4.
3. **Page:** `./scripts/app.sh`, then the action menu shows at least two choices each turn for every loadout, and passing a turn banks or guards.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "action"}`; `execute` the same menu, and the prices match step 2.

##### Saved characters, the profile, and a step-by-step creation flow (was S25)

- [ ] Checked by a person

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `creation` and `stored_actor` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave creation` leads a draft step by step to a finished character.
3. **Page:** `./scripts/app.sh`, then make a character at `/play/character_creation`, find it at `/characters`, play as it, change its inventory and coins, and switch to another, all offline.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "creation|profile"}`; `execute` makes the same character, and its sheet matches step 2.

### Old story numbers

Closed issues keep their ids, so `FE_S25_07` or a `(S25)` in a code comment means the old
number. Open issues were renamed and name their old id in `Was`.

On 2026-12-29 `S09` to `S19` became `S12` to `S22`, and `S20` to `S40` became `S27` to
`S47`; the table below is the renumbering before that.

| Story | Was |
| --- | --- |
| S01 | S32 |
| S02 | new |
| S03 | S23 |
| S04 | S18 |
| S05 | S12 |
| S06 | S11 |
| S07 | S22 |
| S08 | new |
| S09 | new |
| S10 | S07 |
| S11 | S04 |
| S12 | S08 |
| S13 | S17 |
| S14 | S06 |
| S15 | S28 |
| S16 | S20 |
| S17 | S09 |
| S18 | S40 |
| S19 | S29 |
| S20 | new |
| S21 | S01 |
| S22 | S33 |
| S23 | S34 |
| S24 | S41 |
| S25 | S42 |
| S26 | S38 |
| S27 | S39 |
| S28 | S35 |
| S29 | S36 |
| S30 | S37 |
| S31 | S15 |
| S32 | S16 |
| S34 | S13 |
| S35 | S14 |
| S36 | S21 |
| S37 | new |
| S38 | S10 |
| S39 | S30 |
| S40 | S31 |

**Closed issues:**

- [x] `PO_S00_01_issue-splitting-by-role` Better documentation on how issues should be split, with a table reference (#243, 2026-11-18)
- [x] `OPS_S00_04_refresh-stale-story-docs` Refresh the story and issue docs after S05 and S06 landed (#392, 2026-11-20)
- [x] `FE_S00_05_regenerate-openapi-types` Regenerate the frontend's API types from the current contract (#399, 2026-11-20)
- [x] `OPS_S00_06_faster-python-checks` Faster Python checks: reuse validators, cache loot values, run test files side by side (#401, 2026-11-20)
- [x] `OPS_S00_07_dispatch-and-string-constants` Dispatch by switch or table, and named constants for meaningful strings (#432, 2026-11-21)
- [x] `PO_S00_10_close-stuck-po-issues` Close the four PO issues that merged as todo (#476, 2026-11-24)
- [x] `PO_S00_11_json-schema-theory` A theory page on JSON Schema: how it works, why, and for what (#502, 2026-11-27)
- [x] `OPS_S00_12_code-check-findings` Clear the findings of an external code check (#565, 2026-12-09)
- [x] `QA_S00_13_unit-specs-start-with-clean-storage` Every unit spec starts with empty storage, so a saved setting cannot leak between spec files (#604, 2026-12-10)
- [x] `PO_S00_12_file-collection-split-issues` File the split of a collection into many files (#642, 2026-12-13)
- [x] `FE_S00_09_frontend-unit-test-gaps` Unit specs for the frontend code that has none (#652, 2026-12-14)
- [x] `PO_S00_13_issue-and-story-bookkeeping` Close the issues the closer missed, and bring the story tables in line with the issues (#668, 2026-12-16)
- [x] `PO_S00_14_file-deferred-issue-splits` File the splits of the three issues the 2026-12-16 run deferred (#674, 2026-12-16)
- [x] `PO_S00_15_backend-review-session-1` Backend code review, session 1: the findings (#675, 2026-12-16)
- [x] `PO_S00_16_frontend-review-session-1` Frontend code review, session 1: the findings (#676, 2026-12-16)
- [x] `PO_S00_17_design-review-session-1` Game design review, session 1: the findings (#677, 2026-12-16)
- [x] `PO_S00_18_file-review-high-findings` File the high findings of the three reviews, and tie the ones an issue already covers (#678, 2026-12-16)
- [x] `PO_S00_19_docs-without-owner-provenance` The rules documents state rules, not who asked for them (#694, 2026-12-18)
- [x] `OPS_S00_20_story-branch-flow` One branch per story, issues without a status line, and flushed closed issues (#701; ticked by hand, the last pull request into `development`)
- [x] `PO_S00_53_retain-story-branches` Keep merged story branches as the issue history (#707, 2026-12-24)
- [x] `PO_S00_51_incremental-feature-delivery` Plan playable core features and their optional overrides (#705, 2026-12-24)
- [x] `PO_S00_52_flush-closed-issues` Flush closed issues and document the ten-file limit (#706, 2026-12-24)
- [x] `PO_S00_54_plan-basic-crafting-story` Give the basic craft its own story (#709, 2026-12-24)
- [x] `PO_S00_55_plan-workshop-story` Put the workshop upgrades behind the basic craft (#710, 2026-12-24)
- [x] `PO_S00_56_plan-companion-mount-stories` Give companions and riding their own stories (#711, 2026-12-24)
- [x] `PO_S00_57_plan-survival-matchup-stories` Give survival and damage matchups their own stories (#712, 2026-12-24)
- [x] `PO_S00_58_plan-breakthrough-story` Plan the breakthrough path in S15 (#713, 2026-12-24)
- [x] `PO_S00_59_story-types-and-checks` Give every story a type, and a check a person runs (#714, 2026-12-26)
- [x] `PO_S00_60_checks-for-core-stories` Say how each core story is checked (#715, 2026-12-26)
- [x] `PO_S00_61_move-issues-to-their-feature` Move issues to the feature they serve (#716, 2026-12-26)
- [x] `PO_S00_62_modules-over-core-stories` Name the core story each module overrides (#717, 2026-12-26)
- [x] `PO_S00_63_roadmap-in-check-order` Order the roadmap by what a person can check (#718, 2026-12-26)
- [x] `PO_S00_64_focus-in-check-order` Point the focus line at the check order (#720, 2026-12-27)
- [x] `FE_S25_07_current-character-profile-page` Play as the current character (frontend) (#724, 2026-12-28)
- [x] `FE_S25_13_drop-the-quick-sheet` Drop the Quick sheet: the creation flow makes, exports, and prints the character (frontend) (#724, 2026-12-28)
- [x] `FE_S25_18_play-pages-start-from-the-profile` The sheet, the attack form, the playthrough, and a new session start from the profile (frontend) (#724, 2026-12-28)
- [x] `FE_S25_19_session-saves-write-back-to-the-character` A session's changes are written back to the profile's character (frontend) (#724, 2026-12-28)
- [x] `QA_S25_20_green-frontend-ci` The frontend check passes again (frontend) (#724, 2026-12-28)
- [x] `DE_S02_02_second-normal-form` Second normal form: a reference is the key alone (#394, 2026-11-20)
- [x] `DE_S02_04_descriptions-without-numbers` Third normal form: a description does not restate its numbers (#395, 2026-11-20)
- [x] `DE_S02_03_monster-hp-computed` Third normal form: monster hit points are computed (#397, 2026-11-20)
- [x] `DE_S02_01_one-property-casing` One property casing (#398, 2026-11-20)
- [x] `DE_S02_05_spell-mana-computed` Third normal form: a spell's mana is computed, and every reader shows the number (#461, 2026-11-24)
- [x] `DE_S02_06_pydantic-models-in-python` Typed models in the Python scripts with pydantic (#607, 2026-12-10)
- [x] `DE_S02_07_pydantic-models-for-creation` Typed models for the creation command in Python (#615, 2026-12-11)
- [x] `DE_S02_08_collection-in-many-files` A collection can live in many files, merged into one array (#643, 2026-12-13)
- [x] `BE_S02_09_go-loader-reads-collection-files` The Go loader reads every file of a collection (#648, 2026-12-14)
- [x] `PO_S02_12_file-go-monster-readers` File the Go monster readers that GD_S02_10 needs (#657, 2026-12-15)
- [x] `PO_S02_14_split-the-monsters-scripts-first` File the Python half of the monsters split (#662, 2026-12-15)
- [x] `BE_S02_11_go-monster-readers-read-collection-files` The Go readers of monsters, and the catalog's collections, read every file of a collection (#659, 2026-12-16)
- [x] `DE_S02_13_python-reads-monsters-through-collection-rows` The Python scripts and tests read the monsters through `collection_rows` (#665, 2026-12-16)
- [x] `GD_S02_10_split-monsters-by-family` Split monsters/core.json by family (#672, 2026-12-16)
- [x] `GD_S05_01_loadout-attacks-melee-ladders` Attacks by loadout, the jab, the full attack, and the melee perk ladders (#253, 2026-11-19)
- [x] `GD_S05_02_fighting-stances` Fighting stances: toggles a perk unlocks (#254, 2026-11-19)
- [x] `GD_S05_03_defense-perk-ladders` Defense perk ladders: shields, shield bash, evasion, no armor, and armor on casting (#255, 2026-11-20)
- [x] `GD_S05_04_trip-and-disarm` Trip and disarm: maneuvers a perk unlocks, and rider perks that put one on every attack (#256, 2026-11-20)
- [x] `PO_S19_01_file-turn-economy-issues` File the turn-based action economy issues (#385, 2026-11-19)
- [x] `GD_S19_02_movement-distance-per-ap` How far one move goes: squares per AP from the race's speed (#427, 2026-11-21)
- [x] `GD_S19_03_swap-draw-costs` Drawing, sheathing, and swapping a loadout cost AP (#428, 2026-11-21)
- [x] `GD_S19_05_ap-bank-cap-and-guard` Carry a little AP, and turn the rest into guard (#429, 2026-11-21)
- [x] `GD_S19_08_spell-ap-by-level` A minor spell costs less AP than a major one (#430, 2026-11-21)
- [x] `GD_S19_09_initiative-ties` One rule for initiative ties (#431, 2026-11-21)
- [x] `GD_S19_04_ready-and-opportunity-attacks` Opportunity attacks as reactions in the pipeline (#435, 2026-11-23)
- [x] `GD_S19_06_combat-start-ap` A fight starts on a partial pool (#458, 2026-11-24)
- [x] `GD_S19_07_ap-perks-traits-haste-slow` Perks, creation traits, and conditions that change the AP pool (#459, 2026-11-24)
- [x] `PO_S24_01_file-go-refactor-issues` File the Go refactor issues (#473, 2026-11-24; closed by PO_S00_10)
- [x] `QA_S24_02_go-benchmarks-and-complexity-gate` Benchmarks and a complexity gate before the Go refactor (#477, 2026-11-24)
- [x] `PO_S24_11_file-string-constant-issues` File the string constant gate and its conversion issues (#521, 2026-12-01)
- [x] `QA_S24_12_string-literal-gate` A gate on string literals used as meanings in Go (#522, 2026-12-01)
- [x] `BE_S24_16_command-and-cli-names` Named constants for command names, operations, MCP methods, and CLI words (#525, 2026-12-04)
- [x] `BE_S24_07_table-driven-data-loader` A table-driven ruleset loader (#526, 2026-12-04)
- [x] `BE_S24_17_crud-op-names` CRUD names for the contract's read operations, starting with `held` (#601, 2026-12-10)
- [x] `BE_S24_03_modifier-applier` One helper applies a target's modifiers, with one error (#649, 2026-12-14)
- [x] `BE_S24_06_command-dispatch-tables` Dispatch tables for commands, operations, routes, and dev steps (#650, 2026-12-14)
- [x] `BE_S24_13_combat-vocabularies` Named types for the attack and combat vocabularies (#651, 2026-12-14)
- [x] `BE_S24_14_pool-and-progression-vocabularies` Named types for pools, rest, consumables, and progression (#655, 2026-12-15)
- [x] `BE_S24_15_world-vocabularies` Named types for economy, hazards, loot, spellcraft, and the smaller packages (#656, 2026-12-15)
- [x] `BE_S24_09_shared-adapter-helpers` One copy of the helpers the binaries share (#658, 2026-12-15)
- [x] `BE_S24_08_rule-check-lists` The casting and creation checks as lists of named rules (#661, 2026-12-16)
- [x] `BE_S24_10_module-registry` One module registry that discovers, orders, and loads every module (#663, 2026-12-16)
- [x] `BE_S24_05_combat-strike-pipeline` One combat strike as a pipeline of stages (#666, 2026-12-16)
- [x] `BE_S24_04_attack-sequence-state-machine` The attack sequence as a state machine with a per-action table (#673, 2026-12-16)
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
- [x] `PO_S26_01_api-guide` Write the resource API guide (#484, 2026-11-24)
- [x] `PO_S27_01_indexeddb-theory-and-storage-issues` A theory page on IndexedDB, and the storage issues (#500, 2026-11-25)
- [x] `FE_S27_02_versioned-storage-upgrades` Versioned IndexedDB upgrades, tabs, failures, and persistent storage (frontend) (#514, 2026-11-30)
- [x] `BE_S27_05_catalog-column-index` A measured column index for catalog lists (backend) (#528, 2026-12-04)
- [x] `FE_S27_04_character-summary-store` The roster's summary store and its indexes (frontend) (#529, 2026-12-04)
- [x] `FE_S27_03_append-only-save-log` An append-only save log: one record per step (frontend) (#647, 2026-12-13)
- [x] `FE_S27_06_record-names-the-save-it-writes` A step is recorded into the save it came from, never into whichever save is current (frontend) (#690, 2026-12-17)
- [x] `PO_S00_65_number-stories-in-order` Number the stories in the order of work (#725, 2026-12-28)
- [x] `PO_S00_66_release-v0-0-1` Release v0.0.1 (#727, 2026-12-28)
- [x] `DE_S00_67_collections-read-subdirectories` Collections read their folders, one row per file (#729, 2026-12-28)
- [x] `PO_S00_68_add-threat-rating-story` File the threat rating story (#730, 2026-12-28)
- [x] `OPS_S00_02_format-data-files` Format the data files (#732, 2026-12-29)
- [x] `OPS_S00_03_doc-last-changed-stamp` Every doc shows when it last changed (#733, 2026-12-29)
- [x] `FE_S00_08_sibling-docs-for-code` Move the frontend's code comments into sibling Markdown files (#734, 2026-12-29)
- [x] `PO_S00_69_easy-core-stories` File the easy core stories and renumber (#737, 2026-12-30)
