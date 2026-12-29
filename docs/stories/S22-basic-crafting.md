# S22 Forge one item from a recipe

Modified: 2026-12-28

## S22 Forge one item from a recipe

**Goal:** Preview the cost of a steel longsword and decide whether to risk the ingredients on a single skill check.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the crafting vectors pass in Python and Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave craft` previews a recipe's item and odds, then crafts it with a seeded roll.
3. **Page:** `./scripts/app.sh`, then the craft page previews the recipe, crafts it, and the item shows in the inventory.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "craft"}` finds `craft`; `execute` a plan that previews and crafts, and the result matches step 2.

**Checked:** not yet

| Stage | Issue | Result |
| --- | --- | --- |
| Rules | `GD_S33_01` | Define the cost of a failed roll, the required materials and the success output. |
| Backend | `BE_S33_02` | Preview without spending, then apply one craft step to the session. |
| Frontend | `FE_S33_03` | Pick a recipe and see the cost, chance, roll and remaining stock in the item view. |
| MCP and HTTP | `QA_S33_04` | Discover the recipe operations, repeat the roll and replay the inventory log. |

**Done when:** A preview costs nothing. One successful attempt produces one sword. Failure follows the documented cost and missing steel leaves inventory intact. [Compare the same fixture across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S22_15_basic-craft` | GD | Resolve a basic recipe with one skill check | GD_S33_01_basic-craft, GD_S08_45_basic-craft | M1-07 |
| `BE_S22_16_craft-preview-command` | BE | Preview and craft a basic recipe (backend) | BE_S33_02_craft-preview-command, BE_S08_28_craft-preview-command | BE_S08_27_item-lookup-catalog, GD_S22_15_basic-craft |
| `FE_S22_17_craft-preview-page` | FE | Preview and craft a basic recipe (frontend) | FE_S33_03_craft-preview-page, FE_S08_29_craft-preview-page | BE_S22_16_craft-preview-command, FE_S08_04_item-lookup-page |
| `QA_S22_18_verify-basic-craft` | QA | Verify the basic craft across the page and servers | QA_S33_04_verify-basic-craft, QA_S08_46_verify-basic-craft | FE_S22_17_craft-preview-page, FE_S01_24_register-page-tools |
