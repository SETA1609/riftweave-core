# S32 Choose armor by slot and layer

Modified: 2026-12-29

## S32 Choose armor by slot and layer

**Goal:** Mix body pieces and compatible layers when the module is active. The same equipment command and sheet still work for a core character.

**Type:** module, overrides S31

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off; off, the armor set vectors are unchanged.
2. **Backend:** `riftweave combat` with the module on resolves the slot and layer that was hit.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`, wear pieces by slot and layer; disable it and the whole set is back.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "equip|combat"}`; `execute` the same hit with the module on, and the numbers match step 2.

**Checked:** not yet

**Delivery:** Optional override of [S31](S31-whole-set-armor.md). Start after `QA_S31_10_verify-armor-set` passes and the 1.0 tag lands. Replace the equipment policy by key in the manifest.

| Stage | Work |
| --- | --- |
| Rules | `GD_S32_19_split-armor-module` defines legal equipment and expected protection. |
| Backend | `BE_S32_20_resolve-armor-layers` resolves the loadout for sessions and combat. |
| Frontend | `FE_S32_21_armor-slots-and-layers` uses the resolved choices and totals on the play sheet. |
| MCP and servers | `QA_S32_22_verify-split-armor` verifies discovery, execution, HTTP responses and replay. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S32_19_split-armor-module` | GD | Override the whole-set policy with slots and layers | GD_S25_21_split-armor-module | QA_S31_10_verify-armor-set, PO_S28_21_licensing-audit-tag-v1 |
| `BE_S32_20_resolve-armor-layers` | BE | Resolve the enabled armor policy in the same commands | BE_S25_22_resolve-armor-layers | GD_S32_19_split-armor-module |
| `FE_S32_21_armor-slots-and-layers` | FE | Show slots and compatible layers on the sheet | FE_S25_23_armor-slots-and-layers | BE_S32_20_resolve-armor-layers |
| `QA_S32_22_verify-split-armor` | QA | Verify split armor and the return to core | QA_S25_24_verify-split-armor | FE_S32_21_armor-slots-and-layers, FE_S01_24_register-page-tools |

**Done when:** Run the [same scenario across all interfaces](../../ROADMAP.md#feature-delivery) and attach the results to the final QA issue. Replay the S31 fixture with the module absent and installed but disabled. Enable it, equip a torso piece and a helmet, add a legal layer, then try a duplicate slot and layer. Compare protection and the refusal. Disable it and replay the original core save unchanged.
