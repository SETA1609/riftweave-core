# S42 Choose armor by slot and layer

## S42 Choose armor by slot and layer

**Goal:** Mix body pieces and compatible layers when the module is active. The same equipment command and sheet still work for a core character.

**Delivery:** Optional override of [S41](S41-whole-set-armor.md). Start after `QA_S41_04_verify-armor-set` passes and the 1.0 tag lands. Replace the equipment policy by key in the manifest.

| Stage | Work |
| --- | --- |
| Rules | `GD_S42_01_split-armor-module` defines legal equipment and expected protection. |
| Backend | `BE_S42_02_resolve-armor-layers` resolves the loadout for sessions and combat. |
| Frontend | `FE_S42_03_armor-slots-and-layers` uses the resolved choices and totals on the play sheet. |
| MCP and servers | `QA_S42_04_verify-split-armor` verifies discovery, execution, HTTP responses and replay. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S42_01_split-armor-module` | GD | Override the whole-set policy with slots and layers | — | QA_S41_04_verify-armor-set, PO_S01_01_licensing-audit-tag-v1 |
| `BE_S42_02_resolve-armor-layers` | BE | Resolve the enabled armor policy in the same commands | — | GD_S42_01_split-armor-module |
| `FE_S42_03_armor-slots-and-layers` | FE | Show slots and compatible layers on the sheet | — | BE_S42_02_resolve-armor-layers |
| `QA_S42_04_verify-split-armor` | QA | Verify split armor and the return to core | — | FE_S42_03_armor-slots-and-layers, FE_S32_05_register-page-tools |

**Done when:** Run the [same scenario across all interfaces](../../ROADMAP.md#feature-delivery) and attach the results to the final QA issue. Replay the S41 fixture with the module absent and installed but disabled. Enable it, equip a torso piece and a helmet, add a legal layer, then try a duplicate slot and layer. Compare protection and the refusal. Disable it and replay the original core save unchanged.
