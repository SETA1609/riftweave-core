# S33 Forge one item from a recipe

## S33 Forge one item from a recipe

**Goal:** Preview the cost of a steel longsword and decide whether to risk the ingredients on a single skill check.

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
| `GD_S33_01_basic-craft` | GD | Resolve a basic recipe with one skill check | GD_S08_45_basic-craft | M1-07 |
| `BE_S33_02_craft-preview-command` | BE | Preview and craft a basic recipe (backend) | BE_S08_28_craft-preview-command | BE_S08_27_item-lookup-catalog, GD_S33_01_basic-craft |
| `FE_S33_03_craft-preview-page` | FE | Preview and craft a basic recipe (frontend) | FE_S08_29_craft-preview-page | BE_S33_02_craft-preview-command, FE_S08_04_item-lookup-page |
| `QA_S33_04_verify-basic-craft` | QA | Verify the basic craft across the page and servers | QA_S08_46_verify-basic-craft | FE_S33_03_craft-preview-page, FE_S32_05_register-page-tools |
