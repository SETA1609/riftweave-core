# S01 Release 1.0 gates

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S01 Release 1.0 gates

**Goal:** The SRD is playtested, balanced, legally clean, and tagged `v1.0.0`.

**Type:** foundation

**Check it:**

1. `python ruleset/scripts/level_one.py` puts every level 1 build inside the opening fight band.
2. The QA_S01_14 report shows the same fight through `execute` and in the app.
3. The licence audit is done and `v1.0.0` is tagged (`PO_S01_01_licensing-audit-tag-v1`).

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S01_01_licensing-audit-tag-v1` | PO | Licensing and attribution audit, tag v1.0.0 | M5-09 | M2-01, M2-02, M2-03, M2-04, M2-05, M3-02, M3-03, M3-04, M4-03, M4-04, M4-05, M5-01, M5-05, M5-06, M5-07, M5-08, GD_S01_03_perk-throughput-veto, M5-20, QA_S01_14_level-one-agent-human-pass |
| `QA_S01_02_alpha-playtest-human-cli` | QA | Alpha playtest through the human CLI | M5-18 | M2-01, M2-06, M3-02, M3-06, M4-03, M5-04, APP-04, APP-05, APP-08 |
| `GD_S01_03_perk-throughput-veto` | GD | Perk throughput veto and distillation | M5-19 | QA_S01_02_alpha-playtest-human-cli, BE_S08_10_compendium-catalog-cli, FE_S08_11_compendium-tables-page, BE_S08_05_bestiary-knowledge-cli, FE_S08_06_bestiary-page, FE_S01_22_perk-review-in-the-compendium |
| `GD_S01_04_skill-damage-pacing` | GD | Skill and damage pacing over thirty levels | M5-50 | QA_S01_02_alpha-playtest-human-cli |
| `QA_S01_05_level-one-opening-fight` | QA | A level 1 recommended character fights a level 1 mob: a caster, a melee build, and a ranged build | — | — |
| `PO_S01_06_file-level-one-fight-issue` | PO | File the level 1 opening fight issue | — | — |
| `QA_S01_07_driver-plays-the-rules` | QA | Make the level 1 driver play the rules, and rerun it | — | — |
| `GD_S01_08_monster-level-one-pool` | GD | Count a level 1 monster's creation pool | — | — |
| `GD_S01_09_evasion-quarter-band` | GD | The evasion band is a quarter of the Evasion skill | — | — |
| `GD_S01_10_background-trained-skill` | GD | Every background trains one fighting skill, and so does every monster | — | GD_S01_08_monster-level-one-pool |
| `BE_S01_11_trained-skill-creation-command` | BE | Take the trained skill in the creation command (backend) | — | GD_S01_10_background-trained-skill |
| `FE_S01_12_trained-skill-creation-step` | FE | Pick the trained skill on the background step (frontend) | — | BE_S01_11_trained-skill-creation-command |
| `GD_S01_13_level-one-damage-and-cost` | GD | Make level 1 mobs dangerous and price level 1 spells | — | QA_S01_07_driver-plays-the-rules, GD_S01_08_monster-level-one-pool, GD_S01_09_evasion-quarter-band, GD_S01_10_background-trained-skill, GD_S01_15_flat-background-bonuses |
| `QA_S01_14_level-one-agent-human-pass` | QA | Play the level 1 fight as an agent through MCP and as a person in the app | — | GD_S01_13_level-one-damage-and-cost, GD_S01_16_weapon-backgrounds, FE_S08_16_action-menu-page, FE_S28_04_spellbook-cast-and-learn |
| `GD_S01_15_flat-background-bonuses` | GD | Backgrounds give flat bonuses to at least three skills, with no trained-skill choice | — | — |
| `GD_S01_16_weapon-backgrounds` | GD | A background for every weapon skill | — | GD_S01_15_flat-background-bonuses |
| `PO_S01_17_file-flat-background-issues` | PO | Replace the trained skill with flat background bonuses and weapon backgrounds | — | — |
| `GD_S01_18_monster-skill-growth-across-skills` | GD | Monster skills grow by one main skill, not by every skill at once (ruleset) | — | GD_S01_04_skill-damage-pacing |
| `GD_S01_19_worn-armor-against-the-damage-bands` | GD | A worn armor set no longer stops every hit the damage bands allow (ruleset) | — | — |
| `PO_S01_20_file-perk-review-issues` | PO | File what the perk veto needs from the web app | — | — |
| `BE_S01_21_perk-columns-in-the-catalog` | BE | The perk table shows a perk's level and what it changes (backend) | — | — |
| `FE_S01_22_perk-review-in-the-compendium` | FE | The compendium shows and tries a perk, so the veto can be judged in the app (frontend) | — | BE_S01_21_perk-columns-in-the-catalog |

**GitHub:** story [#259](https://github.com/SETA1609/riftweave-core/issues/259); tasks [`PO_S01_01_licensing-audit-tag-v1` #278](https://github.com/SETA1609/riftweave-core/issues/278), [`QA_S01_02_alpha-playtest-human-cli` #279](https://github.com/SETA1609/riftweave-core/issues/279), [`GD_S01_03_perk-throughput-veto` #280](https://github.com/SETA1609/riftweave-core/issues/280), [`GD_S01_04_skill-damage-pacing` #281](https://github.com/SETA1609/riftweave-core/issues/281).

**Done when:** every issue above is done, and the alpha playtest is logged, the perk throughput and pacing checks pass, the licence audit is done, a level 1 character passes the opening fight band in the driver, through MCP, and in the app, and `v1.0.0` is tagged.

**Closed issues:**

- [x] `PO_S01_06_file-level-one-fight-issue` File the level 1 opening fight issue (#579, 2026-12-09)
- [x] `QA_S01_05_level-one-opening-fight` A level 1 recommended character fights a level 1 mob: a caster, a melee build, and a ranged build (#589, 2026-12-10)
- [x] `GD_S01_09_evasion-quarter-band` The evasion band is a quarter of the Evasion skill (#605, 2026-12-10)
- [x] `GD_S01_08_monster-level-one-pool` Count a level 1 monster's creation pool (#606, 2026-12-10)
- [x] `QA_S01_02_alpha-playtest-human-cli` Alpha playtest through the human CLI (#610, 2026-12-11)
- [x] `GD_S01_10_background-trained-skill` Every background trains one fighting skill, and so does every monster (#611, 2026-12-11)
- [x] `PO_S01_17_file-flat-background-issues` Replace the trained skill with flat background bonuses and weapon backgrounds (#623, 2026-12-11)
- [x] `BE_S01_11_trained-skill-creation-command` Take the trained skill in the creation command (backend) (dropped, 2026-12-11)
- [x] `FE_S01_12_trained-skill-creation-step` Pick the trained skill on the background step (frontend) (dropped, 2026-12-11)
- [x] `GD_S01_15_flat-background-bonuses` Backgrounds give flat bonuses to at least three skills, with no trained-skill choice (#633, 2026-12-12)
- [x] `GD_S01_16_weapon-backgrounds` A background for every weapon skill (#638, 2026-12-13)
- [x] `GD_S01_19_worn-armor-against-the-damage-bands` A worn armor set no longer stops every hit the damage bands allow (ruleset) (#682, 2026-12-17)
- [x] `PO_S01_20_file-perk-review-issues` File what the perk veto needs from the web app (#686, 2026-12-17)
- [x] `BE_S01_21_perk-columns-in-the-catalog` The perk table shows a perk's level and what it changes (backend) (#696, 2026-12-22)
