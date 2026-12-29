# S29 Ride one mount across the board

Modified: 2026-12-28

## S29 Ride one mount across the board

**Goal:** Move once on foot and once mounted. Decide whether the extra reach justifies the AP.

**Type:** module, overrides S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off; off, every core vector is unchanged.
2. **Backend:** `riftweave action_menu` with the module enabled answers as the module's vectors say.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; the action menu shows the mounted moves; disable it and the page is as before.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "action"}`; `execute` the same call with the module on, and the numbers match step 2.

**Checked:** not yet

**Overrides:** The S00 movement policy for a rider on an eligible mount. List replaced keys in the manifest’s [`overrides`](../core/overrides.md). Reject undeclared duplicates. The first rule issue settles the exact keys [A].

| Stage | Issue | Result |
| --- | --- | --- |
| Rules | `GD_S36_01` | Extend the S00 movement cost after QA_S08_35. Leave vehicles and ships for separate stories. |
| Backend | `BE_S36_02` | Resolve the rider and mount as one move and charge the rider exactly once. Reject an occupied destination. |
| Frontend | `FE_S36_03` | Show legal destinations and AP before moving. Dismount and preview the same path again. |
| MCP and HTTP | `QA_S36_04` | Ride to the last legal square, try one beyond and dismount. |

**Done when:** Distance, AP and final squares agree with the movement vector. Repeat the core case with the module absent and disabled after use. [Compare the same fixture across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S29_12_mounts-vehicles-ships-module` | GD | Mounts, vehicles, and ship combat module | GD_S36_01_mounts-vehicles-ships-module, GD_S15_06_mounts-vehicles-ships-module | M1-02, PO_S21_13_licensing-audit-tag-v1, QA_S12_08_arena-prose-playtests |
| `BE_S29_13_mounted-movement` | BE | Resolve mounted movement through actions and arena | BE_S36_02_mounted-movement | GD_S29_12_mounts-vehicles-ships-module |
| `FE_S29_14_mounted-movement` | FE | Show mounted movement on the arena board | FE_S36_03_mounted-movement | BE_S29_13_mounted-movement |
| `QA_S29_15_mounted-movement` | QA | Verify mounted movement across the page and servers | QA_S36_04_mounted-movement | FE_S29_14_mounted-movement |
