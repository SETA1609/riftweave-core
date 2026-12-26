# S14 Content parity: bestiary, items, and the table

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S14 Content parity: bestiary, items, and the table

**Goal:** After `v1.0.0`, monsters and magic items reach SRD size, a referee has GM tools and pre-built characters, and new players test it at a table.

**Type:** foundation

**Check it:**

1. `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass.
2. `riftweave catalog` counts about 150 base monsters and 100 named items.
3. `./scripts/app.sh`, then `/play/bestiary` and `/play/items` list them; a pre-built character opens at `/characters`.
4. Three tabletop sessions are logged (`QA_S14_06_tabletop-playtest`).

**Checked:** not yet

**Delivery:** Content. Check a monster in the bestiary and arena. For encounter budgets follow GD_S14_04 → BE_S29_05 → FE_S29_06 and compare the same party through `encounter`. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S14_01_bestiary-levels-1-15` | GD | Bestiary levels 1 to 15: about 25 more, with animals and stock NPCs | M6-07 | PO_S01_01_licensing-audit-tag-v1, M3-10, M3-15 |
| `GD_S14_02_bestiary-levels-16-30` | GD | Bestiary levels 16 to 30: about 65 more | M6-08 | GD_S14_01_bestiary-levels-1-15 |
| `GD_S14_03_named-magic-items` | GD | About 100 named magic items | M6-09 | PO_S01_01_licensing-audit-tag-v1, M5-48 |
| `GD_S14_04_gm-encounter-travel-tools` | GD | GM tools: encounter budgets and travel | M6-10 | PO_S01_01_licensing-audit-tag-v1 |
| `GD_S14_05_prebuilt-characters` | GD | Six pre-built characters at levels 1, 5, and 10 | M6-12 | M5-47, GD_S13_01_combat-stealth-perks, GD_S13_02_magic-social-perks |
| `QA_S14_06_tabletop-playtest` | QA | Tabletop playtest: three sessions with new players | M6-13 | GD_S14_05_prebuilt-characters, GD_S16_01_optional-defence-roll, APP-11 |

**GitHub:** story [#271](https://github.com/SETA1609/riftweave-core/issues/271); tasks [`GD_S14_01_bestiary-levels-1-15` #341](https://github.com/SETA1609/riftweave-core/issues/341), [`GD_S14_02_bestiary-levels-16-30` #342](https://github.com/SETA1609/riftweave-core/issues/342), [`GD_S14_03_named-magic-items` #343](https://github.com/SETA1609/riftweave-core/issues/343), [`GD_S14_04_gm-encounter-travel-tools` #344](https://github.com/SETA1609/riftweave-core/issues/344), [`GD_S14_05_prebuilt-characters` #345](https://github.com/SETA1609/riftweave-core/issues/345), [`QA_S14_06_tabletop-playtest` #346](https://github.com/SETA1609/riftweave-core/issues/346).

**Done when:** every issue above is done, and about 150 base monsters and 100 named items exist, encounter and travel budgets come from data, and three tabletop sessions are logged.
