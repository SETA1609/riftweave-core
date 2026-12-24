# S38 Choose an attack by damage type

## S38 Choose an attack by damage type

**Goal:** Compare two attacks against the same defender and explain the difference once.

**Overrides:** The S05 physical matchup calculation after QA_S08_35. Skill and type bonuses must never stack [A]; `GD_S38_01` decides. List replaced keys in the manifest’s [`overrides`](../core/overrides.md). Reject undeclared duplicates. The first rule issue settles the exact keys [A].

| Stage | Issue | Result |
| --- | --- | --- |
| Rules | `GD_S38_01`, `GD_S38_02` | Choose the defender input. Resolve the overlap with the skill cycle before exposing either policy. If superseded, record the decision in the guard issue. |
| Backend | `BE_S38_03` | Read the selected cycle once per hit. For ranged attacks use the round. Exclude elemental damage and prevent a second adjustment from the guard example. |
| Frontend | `FE_S38_04` | Explain the comparison and multiplier beside ordinary armor resistance. Preview a different round before firing. |
| MCP and HTTP | `QA_S38_05` | Try an advantage, its inverse, a tie and a neutral elemental round against one target. |

**Done when:** One type adjustment appears per eligible hit. Neutral attacks match core. Repeat the core case with the module absent and disabled after use. [Compare the same fixture across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S38_01_damage-type-triangle` | GD | Damage-type triangle: the physical types beat and lose to each other | GD_S15_09_damage-type-triangle | GD_S17_15_ammunition-holds-damage-type, QA_S08_35_arena-prose-playtests, PO_S01_01_licensing-audit-tag-v1 |
| `GD_S38_02_weapon-advantage-module` | GD | Weapon advantage module: the guard cycle | GD_S15_08_weapon-advantage-module | M3-03, PO_S01_01_licensing-audit-tag-v1, M5-20, GD_S38_01_damage-type-triangle |
| `BE_S38_03_physical-matchups` | BE | Resolve physical matchups through combat and attack_sequence | — | GD_S38_01_damage-type-triangle, GD_S38_02_weapon-advantage-module |
| `FE_S38_04_physical-matchups` | FE | Show physical matchups on the attack form | — | BE_S38_03_physical-matchups |
| `QA_S38_05_physical-matchups` | QA | Verify physical matchups across the page and servers | — | FE_S38_04_physical-matchups |
