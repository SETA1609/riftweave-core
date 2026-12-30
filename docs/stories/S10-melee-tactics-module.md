# S10 Melee tactics are a module

Modified: 2026-12-29

## S10 Melee tactics are a module

**Goal:** The full game plays with fighting stances, trip, disarm and their perk ladders; the beginner game has only attack, jab, block and dodge.

**Type:** module, overrides S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off.
2. **Backend:** The Go vectors pass with the module on and off (`cd backend && go test ./...`).
3. **Page:** `./scripts/app.sh`: with the module off the page offers attack, jab, block and dodge; choose it and it also offers fighting stances, trip, disarm and their perk ladders.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "combat|attack"}`; `execute` the same call with the module on and off, and the results match the page.

**Checked:** not yet

**Delivery:** Splits a feature that core has today (recorded in [S00](S00-process-and-conventions.md)). Starts after `QA_S09_18_verify-module-choice`. Open: Which shield and evasion perks stay in core.

| Stage | Work |
| --- | --- |
| Rules | `GD_S10_09_split-melee-tactics-module` moves the rules. |
| Backend | `BE_S10_10_play-melee-tactics-module` plays both configurations. |
| Frontend | `FE_S10_11_show-melee-tactics-module` shows the chosen rules. |
| MCP and servers | `QA_S10_12_verify-melee-tactics-module` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S10_09_split-melee-tactics-module` | GD | Move the extra rules out of core into `melee_tactics` | — | QA_S09_18_verify-module-choice |
| `BE_S10_10_play-melee-tactics-module` | BE | Play the core rules with and without `melee_tactics` | — | GD_S10_09_split-melee-tactics-module |
| `FE_S10_11_show-melee-tactics-module` | FE | Show the `melee_tactics` choices only when it is chosen | — | BE_S10_10_play-melee-tactics-module |
| `QA_S10_12_verify-melee-tactics-module` | QA | Verify core and `melee_tactics` across the servers | — | FE_S10_11_show-melee-tactics-module, FE_S01_24_register-page-tools |

**Done when:** The scenario runs with the module absent, off, on and off again; only the enabled run differs, and a save that needs the module is never changed silently.

**Closed issues:**
