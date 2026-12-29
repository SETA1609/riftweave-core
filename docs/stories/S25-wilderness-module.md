# S25 Hazards and detailed loot are a module

Modified: 2026-12-29

## S25 Hazards and detailed loot are a module

**Goal:** The full game plays with hazards and the detailed loot and economy tables; the beginner game has only rest, buy and sell.

**Type:** module, overrides S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off.
2. **Backend:** The Go vectors pass with the module on and off (`cd backend && go test ./...`).
3. **Page:** `./scripts/app.sh`: with the module off the page offers rest, buy and sell; choose it and it also offers hazards and the detailed loot and economy tables.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "rest|loot|economy"}`; `execute` the same call with the module on and off, and the results match the page.

**Checked:** not yet

**Delivery:** Splits a feature that core has today (recorded in [S00](S00-process-and-conventions.md)). Starts after `QA_S09_18_verify-module-choice`. Open: The release criteria count at least 10 hazards in core, so that floor has to move or change.

| Stage | Work |
| --- | --- |
| Rules | `GD_S25_25_split-wilderness-module` moves the rules. |
| Backend | `BE_S25_26_play-wilderness-module` plays both configurations. |
| Frontend | `FE_S25_27_show-wilderness-module` shows the chosen rules. |
| MCP and servers | `QA_S25_28_verify-wilderness-module` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S25_25_split-wilderness-module` | GD | Move the extra rules out of core into `wilderness` | — | QA_S09_18_verify-module-choice |
| `BE_S25_26_play-wilderness-module` | BE | Play the core rules with and without `wilderness` | — | GD_S25_25_split-wilderness-module |
| `FE_S25_27_show-wilderness-module` | FE | Show the `wilderness` choices only when it is chosen | — | BE_S25_26_play-wilderness-module |
| `QA_S25_28_verify-wilderness-module` | QA | Verify core and `wilderness` across the servers | — | FE_S25_27_show-wilderness-module, FE_S01_24_register-page-tools |

**Done when:** The scenario runs with the module absent, off, on and off again; only the enabled run differs, and a save that needs the module is never changed silently.

**Closed issues:**
