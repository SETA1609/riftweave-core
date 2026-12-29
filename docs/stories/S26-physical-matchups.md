# S26 Choose an attack by damage type

Modified: 2026-12-28

## S26 Choose an attack by damage type

**Goal:** Compare two attacks against the same defender and explain the difference once.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the triangle vectors pass in Python and Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave combat` returns the triangle's multiplier in the strike's breakdown.
3. **Page:** `./scripts/app.sh`, then `/play/attack`: an advantaged and a disadvantaged strike show the command's multiplier.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "combat|attack"}`; `execute` the same strikes, and the numbers match step 2.

**Checked:** not yet

| Stage | Issue | Result |
| --- | --- | --- |
| Rules | `GD_S38_01` | Choose the defender input. Say how it sits with armor resistances. |
| Backend | `BE_S38_03` | Read the selected cycle once per hit. For ranged attacks use the round. Exclude elemental damage. |
| Frontend | `FE_S38_04` | Explain the comparison and multiplier beside ordinary armor resistance. Preview a different round before firing. |
| MCP and HTTP | `QA_S38_05` | Try an advantage, its inverse, a tie and a neutral elemental round against one target. |

**Done when:** One type adjustment appears per eligible hit. Neutral attacks match core. [Compare the same fixture across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S26_02_damage-type-triangle` | GD | Damage-type triangle: the physical types beat and lose to each other | GD_S38_01_damage-type-triangle, GD_S15_09_damage-type-triangle | GD_S17_15_ammunition-holds-damage-type, QA_S12_08_arena-prose-playtests, PO_S21_13_licensing-audit-tag-v1 |
| `BE_S26_03_physical-matchups` | BE | Resolve physical matchups through combat and attack_sequence | BE_S38_03_physical-matchups | GD_S26_02_damage-type-triangle |
| `FE_S26_04_physical-matchups` | FE | Show physical matchups on the attack form | FE_S38_04_physical-matchups | BE_S26_03_physical-matchups |
| `QA_S26_05_physical-matchups` | QA | Verify physical matchups across the page and servers | QA_S38_05_physical-matchups | FE_S26_04_physical-matchups |
