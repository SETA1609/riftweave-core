# S23 Materials, quality and gems are a module

Modified: 2026-12-29

## S23 Materials, quality and gems are a module

**Goal:** The full game plays with materials, quality tiers and gems; the beginner game has only plain items with their printed numbers.

**Type:** module, overrides S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off.
2. **Backend:** The Go vectors pass with the module on and off (`cd backend && go test ./...`).
3. **Page:** `./scripts/app.sh`: with the module off the page offers plain items with their printed numbers; choose it and it also offers materials, quality tiers and gems.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "equip|item"}`; `execute` the same call with the module on and off, and the results match the page.

**Checked:** not yet

**Delivery:** Splits a feature that core has today (recorded in [S00](S00-process-and-conventions.md)). Starts after `QA_S09_18_verify-module-choice`. Open: The crafting stories use materials, so they would require this module or a plain form of it.

| Stage | Work |
| --- | --- |
| Rules | `GD_S23_18_split-materials-module` moves the rules. |
| Backend | `BE_S23_19_play-materials-module` plays both configurations. |
| Frontend | `FE_S23_20_show-materials-module` shows the chosen rules. |
| MCP and servers | `QA_S23_21_verify-materials-module` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S23_18_split-materials-module` | GD | Move the extra rules out of core into `materials` | — | QA_S09_18_verify-module-choice |
| `BE_S23_19_play-materials-module` | BE | Play the core rules with and without `materials` | — | GD_S23_18_split-materials-module |
| `FE_S23_20_show-materials-module` | FE | Show the `materials` choices only when it is chosen | — | BE_S23_19_play-materials-module |
| `QA_S23_21_verify-materials-module` | QA | Verify core and `materials` across the servers | — | FE_S23_20_show-materials-module, FE_S01_24_register-page-tools |

**Done when:** The scenario runs with the module absent, off, on and off again; only the enabled run differs, and a save that needs the module is never changed silently.

**Closed issues:**
