# S34 Content parity: perks, effects, and spells

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S34 Content parity: perks, effects, and spells

**Goal:** After `v1.0.0`, perks, effects, and spells reach the size of the D&D SRD 5.2 (plan: `docs/decisions/M6-01.md`).

**Type:** foundation

**Check it:**

1. `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the balance checks pass on the new rows.
2. `riftweave catalog` counts about 220 perks, 150 effects, and 200 spells.
3. `./scripts/app.sh`, then `/play/compendium` and `/play/spellbook` list them.
4. `riftweave mcp`: `search` `{"pattern": "catalog"}`; `execute` the catalog and the counts match step 2.

**Checked:** not yet

**Delivery:** Content. Check a representative new perk or spell in the catalog, on the sheet and through progression or casting. A new mechanic needs its own core story. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S34_21_combat-stealth-perks` | GD | Combat and stealth perks: about 60 more | GD_S33_05_combat-stealth-perks, GD_S13_01_combat-stealth-perks, M6-02 | PO_S21_13_licensing-audit-tag-v1, GD_S20_18_perk-throughput-veto, DE_S11_09_base-perk-schema |
| `GD_S34_22_magic-social-perks` | GD | Magic, social, and general perks: about 70 more | GD_S33_06_magic-social-perks, GD_S13_02_magic-social-perks, M6-03 | PO_S21_13_licensing-audit-tag-v1, GD_S20_18_perk-throughput-veto, DE_S11_09_base-perk-schema |
| `GD_S34_23_effect-pool-150` | GD | Effect pool to about 150 | GD_S33_07_effect-pool-150, GD_S13_03_effect-pool-150, M6-04 | PO_S21_13_licensing-audit-tag-v1, M3-06 |
| `GD_S34_24_spells-red-to-blue` | GD | Spells for red, orange, yellow, green, and blue: about 60 more | GD_S33_08_spells-red-to-blue, GD_S13_04_spells-red-to-blue, M6-05 | GD_S34_23_effect-pool-150 |
| `GD_S34_25_spells-indigo-to-black` | GD | Spells for indigo, violet, white, and black: about 65 more | GD_S33_09_spells-indigo-to-black, GD_S13_05_spells-indigo-to-black, M6-06 | GD_S34_23_effect-pool-150 |
| `GD_S34_26_d100-bonus-multiples-of-5` | GD | Bonuses on a d100 target are multiples of 5 | GD_S33_10_d100-bonus-multiples-of-5, GD_S13_06_d100-bonus-multiples-of-5, M6-11 | PO_S21_13_licensing-audit-tag-v1, DE_S11_09_base-perk-schema |

**GitHub:** story [#270](https://github.com/SETA1609/riftweave-core/issues/270); tasks [`GD_S34_21_combat-stealth-perks` #335](https://github.com/SETA1609/riftweave-core/issues/335), [`GD_S34_22_magic-social-perks` #336](https://github.com/SETA1609/riftweave-core/issues/336), [`GD_S34_23_effect-pool-150` #337](https://github.com/SETA1609/riftweave-core/issues/337), [`GD_S34_24_spells-red-to-blue` #338](https://github.com/SETA1609/riftweave-core/issues/338), [`GD_S34_25_spells-indigo-to-black` #339](https://github.com/SETA1609/riftweave-core/issues/339), [`GD_S34_26_d100-bonus-multiples-of-5` #340](https://github.com/SETA1609/riftweave-core/issues/340).

**Done when:** every issue above is done, and about 220 perks and about 200 spells over about 150 effects pass the balance checks.
