# S22 Tactical action points are a module

Modified: 2026-12-29

## S22 Tactical action points are a module

**Goal:** A character plays with a pool that refills each turn. Choosing the module adds guard from held points, carried points and the partial starting pool.

**Type:** module, overrides S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off.
2. **Backend:** The Go vectors pass with the module on and off (`cd backend && go test ./...`).
3. **Page:** `./scripts/app.sh`: with the module off the page offers a pool that refills each turn; choose it and it also offers guard from held points, carried points and the partial starting pool.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "action"}`; `execute` the same call with the module on and off, and the results match the page.

**Checked:** not yet

**Delivery:** Splits a feature that core has today (recorded in [S00](S00-process-and-conventions.md)). Starts after `QA_S20_28_verify-modules-off-by-default`. Open: These numbers sit in the `pool` block, not in keyed rows, so the block needs a key a module can override.

| Stage | Work |
| --- | --- |
| Rules | `GD_S22_19_split-tactical-ap-module` moves the rules. |
| Backend | `BE_S22_20_play-tactical-ap-module` plays both configurations. |
| Frontend | `FE_S22_21_show-tactical-ap-module` shows the chosen rules. |
| MCP and servers | `QA_S22_22_verify-tactical-ap-module` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S22_19_split-tactical-ap-module` | GD | Move the extra rules out of core into `tactical_ap` | — | QA_S20_28_verify-modules-off-by-default |
| `BE_S22_20_play-tactical-ap-module` | BE | Play the core rules with and without `tactical_ap` | — | GD_S22_19_split-tactical-ap-module |
| `FE_S22_21_show-tactical-ap-module` | FE | Show the `tactical_ap` choices only when it is chosen | — | BE_S22_20_play-tactical-ap-module |
| `QA_S22_22_verify-tactical-ap-module` | QA | Verify core and `tactical_ap` across the servers | — | FE_S22_21_show-tactical-ap-module, FE_S01_24_register-page-tools |

**Done when:** The scenario runs with the module absent, off, on and off again; only the enabled run differs, and a save that needs the module is never changed silently.

**Closed issues:**
