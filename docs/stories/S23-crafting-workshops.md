# S23 Improve a recipe at a workshop

Modified: 2026-12-28

## S23 Improve a recipe at a workshop

**Goal:** Make a better item at a station. After the first graded item works, brewing and enchanting each get a separate release check.

**Type:** module, overrides S22

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with each module on and off; with them off the S22 vectors are unchanged.
2. **Backend:** `riftweave craft` with the crafting module on returns a quality grade, a time, and a station; off, the S22 result.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; the craft page shows the quality; disable it and it shows the simple craft.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "craft"}`; `execute` the same craft with the module on, and the numbers match step 2.

**Checked:** not yet

**Overrides:** S22 recipe resolution after QA_S33_04 and the 1.0 tag. The alchemy and enchanting manifests extend the station policy independently. List replaced keys in the manifest’s [`overrides`](../core/overrides.md). Reject undeclared duplicates. The first rule issue settles the exact keys [A].

| Stage | Issue | Result |
| --- | --- | --- |
| Station rule | `GD_S34_01` | Start from one S22 recipe. Price time and quality before expanding to 30 recipes. |
| Station to servers | `BE_S34_02`, `FE_S34_03`, `QA_S34_04` | Run preview and craft on the recipe page and replay the grade and steel spent. |
| Brew rule | `GD_S34_05` | Only after the station check, define discovery and toxicity. |
| Brew to servers | `BE_S34_06`, `FE_S34_07`, `QA_S34_08` | Brew and consume a potion. Compare effects and doses. |
| Enchant rule | `GD_S34_09` | After the station check, define eligible slots and charges. |
| Enchant to servers | `BE_S34_10`, `FE_S34_11`, `QA_S34_12` | Make a wand, spend a charge, refuse a custom spell and reload. |

**Done when:** Each enabled recipe produces the stated item exactly once. Disabling a single extension leaves other recipes usable. Repeat the core case with the module absent and disabled after use. [Compare the same fixture across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S23_06_crafting-module` | GD | Crafting module: recipes, quality, stations | GD_S34_01_crafting-module, GD_S15_01_crafting-module | M1-07, PO_S21_13_licensing-audit-tag-v1, QA_S22_18_verify-basic-craft |
| `BE_S23_07_station-crafting` | BE | Resolve station crafting through craft_preview and craft | BE_S34_02_station-crafting | GD_S23_06_crafting-module |
| `FE_S23_08_station-crafting` | FE | Show station crafting on the recipe page | FE_S34_03_station-crafting | BE_S23_07_station-crafting |
| `QA_S23_09_station-crafting` | QA | Verify station crafting across the page and servers | QA_S34_04_station-crafting | FE_S23_08_station-crafting |
| `GD_S23_10_alchemy-module` | GD | Alchemy module: quality formula and discovery | GD_S34_05_alchemy-module, GD_S15_02_alchemy-module | QA_S23_09_station-crafting |
| `BE_S23_11_potion-brewing` | BE | Resolve potion brewing through craft and consume | BE_S34_06_potion-brewing | GD_S23_10_alchemy-module |
| `FE_S23_12_potion-brewing` | FE | Show potion brewing on the recipe page | FE_S34_07_potion-brewing | BE_S23_11_potion-brewing |
| `QA_S23_13_potion-brewing` | QA | Verify potion brewing across the page and servers | QA_S34_08_potion-brewing | FE_S23_12_potion-brewing |
| `GD_S23_14_enchanting-module` | GD | Magic crafting module: enchanting | GD_S34_09_enchanting-module, GD_S15_03_enchanting-module | QA_S23_09_station-crafting, M3-01 |
| `BE_S23_15_item-enchanting` | BE | Resolve item enchanting through craft and catalog | BE_S34_10_item-enchanting | GD_S23_14_enchanting-module |
| `FE_S23_16_item-enchanting` | FE | Show item enchanting on the item page | FE_S34_11_item-enchanting | BE_S23_15_item-enchanting |
| `QA_S23_17_item-enchanting` | QA | Verify item enchanting across the page and servers | QA_S34_12_item-enchanting | FE_S23_16_item-enchanting |
