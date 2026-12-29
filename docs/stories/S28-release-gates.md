# S28 Release 1.0 gates

Modified: 2026-12-29

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S28 Release 1.0 gates

**Goal:** The SRD is legally clean, its release checks hold, and it is tagged `v1.0.0`.

**Type:** foundation

**Check it:**

1. Every item of [Definition of finished](../../ROADMAP.md#definition-of-finished) is shown to hold.
2. The licence audit is done and `v1.0.0` is tagged (`PO_S28_21_licensing-audit-tag-v1`).

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S28_21_licensing-audit-tag-v1` | PO | Licensing and attribution audit, tag v1.0.0 | PO_S21_13_licensing-audit-tag-v1 | M2-01, M2-02, M2-03, M2-04, M2-05, M3-02, M3-03, M3-04, M4-03, M4-04, M4-05, M5-01, M5-05, M5-06, M5-07, M5-08, GD_S27_11_perk-throughput-veto, M5-20, QA_S27_14_level-one-agent-human-pass, QA_S20_28_verify-modules-off-by-default, QA_S21_17_verify-melee-tactics-module, QA_S22_22_verify-tactical-ap-module, QA_S23_21_verify-spell-building-module, QA_S24_25_verify-materials-module, QA_S25_28_verify-full-skills-module, QA_S26_09_verify-wilderness-module |
| `QA_S01_02_alpha-playtest-human-cli` | QA | Alpha playtest through the human CLI | M5-18 | M2-01, M2-06, M3-02, M3-06, M4-03, M5-04, APP-04, APP-05, APP-08 |
| `QA_S01_05_level-one-opening-fight` | QA | A level 1 recommended character fights a level 1 mob: a caster, a melee build, and a ranged build | — | — |
| `PO_S01_06_file-level-one-fight-issue` | PO | File the level 1 opening fight issue | — | — |
| `GD_S01_08_monster-level-one-pool` | GD | Count a level 1 monster's creation pool | — | — |
| `GD_S01_09_evasion-quarter-band` | GD | The evasion band is a quarter of the Evasion skill | — | — |
| `GD_S01_10_background-trained-skill` | GD | Every background trains one fighting skill, and so does every monster | — | GD_S01_08_monster-level-one-pool |
| `BE_S01_11_trained-skill-creation-command` | BE | Take the trained skill in the creation command (backend) | — | GD_S01_10_background-trained-skill |
| `FE_S01_12_trained-skill-creation-step` | FE | Pick the trained skill on the background step (frontend) | — | BE_S01_11_trained-skill-creation-command |
| `GD_S01_15_flat-background-bonuses` | GD | Backgrounds give flat bonuses to at least three skills, with no trained-skill choice | — | — |
| `GD_S01_16_weapon-backgrounds` | GD | A background for every weapon skill | — | GD_S01_15_flat-background-bonuses |
| `PO_S01_17_file-flat-background-issues` | PO | Replace the trained skill with flat background bonuses and weapon backgrounds | — | — |
| `GD_S01_19_worn-armor-against-the-damage-bands` | GD | A worn armor set no longer stops every hit the damage bands allow (ruleset) | — | — |
| `PO_S01_20_file-perk-review-issues` | PO | File what the perk veto needs from the web app | — | — |
| `BE_S01_21_perk-columns-in-the-catalog` | BE | The perk table shows a perk's level and what it changes (backend) | — | — |

**GitHub:** story [#259](https://github.com/SETA1609/riftweave-core/issues/259); tasks [`PO_S28_21_licensing-audit-tag-v1` #278](https://github.com/SETA1609/riftweave-core/issues/278), [`QA_S01_02_alpha-playtest-human-cli` #279](https://github.com/SETA1609/riftweave-core/issues/279), [`GD_S27_11_perk-throughput-veto` #280](https://github.com/SETA1609/riftweave-core/issues/280), [`GD_S27_12_skill-damage-pacing` #281](https://github.com/SETA1609/riftweave-core/issues/281).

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
