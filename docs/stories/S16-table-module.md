# S16 Table module

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S16 Table module

**Goal:** An optional module makes the rules quicker at a physical table.

**Delivery:** After QA_S08_35, check each override of S05 defense, S08 leveling or S19 turns through the command, sheet or tracker and both servers with the module on and off. Include the GD_S19_10 initiative variant. [Verification steps](../../ROADMAP.md#feature-delivery).
**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S16_01_optional-defence-roll` | GD | Table module: an optional defence roll | POST-10 | PO_S01_01_licensing-audit-tag-v1, QA_S08_35_arena-prose-playtests |
| `GD_S16_02_result-bands-crit-doubles` | GD | Table module: result bands and crit on doubles | POST-11 | GD_S16_01_optional-defence-roll |
| `GD_S16_03_milestone-levelling-turns` | GD | Table module: milestone levelling and standard turns | POST-12 | GD_S16_01_optional-defence-roll, FE_S08_02_player-session-page |

**GitHub:** story [#273](https://github.com/SETA1609/riftweave-core/issues/273); tasks [`GD_S16_01_optional-defence-roll` #355](https://github.com/SETA1609/riftweave-core/issues/355), [`GD_S16_02_result-bands-crit-doubles` #356](https://github.com/SETA1609/riftweave-core/issues/356), [`GD_S16_03_milestone-levelling-turns` #357](https://github.com/SETA1609/riftweave-core/issues/357).

**Done when:** every issue above is done, and the defence roll, result bands, and milestone levelling are in the table module with vectors.
