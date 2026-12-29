# S32 Table module

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S32 Table module

**Goal:** An optional module makes the rules quicker at a physical table.

**Type:** module, overrides S00, S12 and S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the table module on and off; off, every core vector is unchanged.
2. **Backend:** `riftweave combat` with the module on resolves a passive defender in one roll.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; one attack is one roll and shows its band; the tracker orders by side.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "combat|encounter"}`; `execute` the same attack with the module on, and the numbers match step 2.

**Checked:** not yet

**Delivery:** After QA_S08_35, check each override of S00 defense, S12 leveling or S00 turns through the command, sheet or tracker and both servers with the module on and off. Include the GD_S16_04 initiative variant. [Verification steps](../../ROADMAP.md#feature-delivery).
**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S32_12_optional-defence-roll` | GD | Table module: an optional defence roll | GD_S16_01_optional-defence-roll, POST-10 | PO_S21_13_licensing-audit-tag-v1, QA_S12_08_arena-prose-playtests |
| `GD_S32_13_result-bands-crit-doubles` | GD | Table module: result bands and crit on doubles | GD_S16_02_result-bands-crit-doubles, POST-11 | GD_S32_12_optional-defence-roll |
| `GD_S32_14_milestone-levelling-turns` | GD | Table module: milestone levelling and standard turns | GD_S16_03_milestone-levelling-turns, POST-12 | GD_S32_12_optional-defence-roll, FE_S10_08_player-session-page |
| `GD_S32_15_side-initiative-table-module` | GD | Side initiative for the table: fast foes, players, slow foes | GD_S16_04_side-initiative-table-module, GD_S19_10_side-initiative-table-module | GD_S19_09_initiative-ties, GD_S32_12_optional-defence-roll |
| `BE_S32_16_go-plays-table-module` | BE | The core commands play the table module (backend) | BE_S16_05_go-plays-table-module | GD_S32_12_optional-defence-roll, GD_S32_13_result-bands-crit-doubles, GD_S32_14_milestone-levelling-turns, GD_S32_15_side-initiative-table-module |
| `FE_S32_17_show-table-module` | FE | The app shows the table module (frontend) | FE_S16_06_show-table-module | BE_S32_16_go-plays-table-module |
| `QA_S32_18_verify-table-module` | QA | Verify the table module across the page and servers | QA_S16_07_verify-table-module | FE_S32_17_show-table-module |

**GitHub:** story [#273](https://github.com/SETA1609/riftweave-core/issues/273); tasks [`GD_S32_12_optional-defence-roll` #355](https://github.com/SETA1609/riftweave-core/issues/355), [`GD_S32_13_result-bands-crit-doubles` #356](https://github.com/SETA1609/riftweave-core/issues/356), [`GD_S32_14_milestone-levelling-turns` #357](https://github.com/SETA1609/riftweave-core/issues/357).

**Done when:** every issue above is done, and the defence roll, result bands, and milestone levelling are in the table module with vectors.
