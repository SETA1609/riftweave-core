# S20 A character plays well from level 1 to 30

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S20 A character plays well from level 1 to 30

**Goal:** A fight can be lost at level 1, a build still has choices worth buying at level 30, and no perk is a trap or a must.

**Type:** foundation

**Check it:**

1. `python ruleset/scripts/level_one.py` puts every level 1 build inside the opening fight band.
2. A rerun of the playtest driver shows no main skill at the cap before level 15.
3. Play the level 1 fight in the app.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S20_18_perk-throughput-veto` | GD | Perk throughput veto and distillation | GD_S01_03_perk-throughput-veto, M5-19 | QA_S01_02_alpha-playtest-human-cli, BE_S08_10_compendium-catalog-cli, FE_S08_11_compendium-tables-page, BE_S08_05_bestiary-knowledge-cli, FE_S08_06_bestiary-page, FE_S02_16_perk-review-in-the-compendium |
| `GD_S20_19_skill-damage-pacing` | GD | Skill and damage pacing over thirty levels | GD_S01_04_skill-damage-pacing, M5-50 | QA_S01_02_alpha-playtest-human-cli |
| `GD_S20_20_level-one-damage-and-cost` | GD | Make level 1 mobs dangerous and price level 1 spells | GD_S01_13_level-one-damage-and-cost | QA_S02_15_driver-plays-the-rules, GD_S01_08_monster-level-one-pool, GD_S01_09_evasion-quarter-band, GD_S01_10_background-trained-skill, GD_S01_15_flat-background-bonuses |
| `GD_S20_22_monster-skill-growth-across-skills` | GD | Monster skills grow by one main skill, not by every skill at once (ruleset) | GD_S01_18_monster-skill-growth-across-skills | GD_S20_19_skill-damage-pacing |
| `QA_S20_21_level-one-agent-human-pass` | QA | Play the level 1 fight as an agent through MCP and as a person in the app | QA_S01_14_level-one-agent-human-pass | GD_S20_20_level-one-damage-and-cost, GD_S01_16_weapon-backgrounds, FE_S08_16_action-menu-page, FE_S28_04_spellbook-cast-and-learn |
| `QA_S20_23_agent-with-two-tools` | QA | An agent plays with only `search` and `execute` | QA_S32_11_agent-with-two-tools | BE_S32_10_mcp-two-tools, QA_S12_08_arena-prose-playtests, QA_S20_21_level-one-agent-human-pass, FE_S01_24_register-page-tools |

**Done when:** every issue above is done and the three checks pass.

**Closed issues:**
