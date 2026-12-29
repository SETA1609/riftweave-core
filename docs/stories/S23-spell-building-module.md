# S23 Spell building is a module

Modified: 2026-12-29

## S23 Spell building is a module

**Goal:** A character plays with ready-made spells. Choosing the module adds building and changing spells.

**Type:** module, overrides S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off.
2. **Backend:** The Go vectors pass with the module on and off (`cd backend && go test ./...`).
3. **Page:** `./scripts/app.sh`: with the module off the page offers ready-made spells; choose it and it also offers building and changing spells.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "spell|cast"}`; `execute` the same call with the module on and off, and the results match the page.

**Checked:** not yet

**Delivery:** Splits a feature that core has today (recorded in [S00](S00-process-and-conventions.md)). Starts after `QA_S20_28_verify-modules-off-by-default`. Open: Which spells count as ready-made.

| Stage | Work |
| --- | --- |
| Rules | `GD_S23_18_split-spell-building-module` moves the rules. |
| Backend | `BE_S23_19_play-spell-building-module` plays both configurations. |
| Frontend | `FE_S23_20_show-spell-building-module` shows the chosen rules. |
| MCP and servers | `QA_S23_21_verify-spell-building-module` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S23_18_split-spell-building-module` | GD | Move the extra rules out of core into `spell_building` | — | QA_S20_28_verify-modules-off-by-default |
| `BE_S23_19_play-spell-building-module` | BE | Play the core rules with and without `spell_building` | — | GD_S23_18_split-spell-building-module |
| `FE_S23_20_show-spell-building-module` | FE | Show the `spell_building` choices only when it is chosen | — | BE_S23_19_play-spell-building-module |
| `QA_S23_21_verify-spell-building-module` | QA | Verify core and `spell_building` across the servers | — | FE_S23_20_show-spell-building-module, FE_S01_24_register-page-tools |

**Done when:** The scenario runs with the module absent, off, on and off again; only the enabled run differs, and a save that needs the module is never changed silently.

**Closed issues:**
