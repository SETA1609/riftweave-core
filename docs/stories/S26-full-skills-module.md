# S26 The full skill list is a module

Modified: 2026-12-29

## S26 The full skill list is a module

**Goal:** The full game plays with the full skill list; the beginner game has only the grouped sheet.

**Type:** module, overrides S00

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off.
2. **Backend:** The Go vectors pass with the module on and off (`cd backend && go test ./...`).
3. **Page:** `./scripts/app.sh`: with the module off the page offers the grouped sheet; choose it and it also offers the full skill list.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "skill|progression"}`; `execute` the same call with the module on and off, and the results match the page.

**Checked:** not yet

**Delivery:** Splits a feature that core has today (recorded in [S00](S00-process-and-conventions.md)). Starts after `QA_S09_18_verify-module-choice`. Open: Attacks, spells and perks name single skills, so core has to say what a group answers for. This is the riskiest split.

| Stage | Work |
| --- | --- |
| Rules | `GD_S26_06_split-full-skills-module` moves the rules. |
| Backend | `BE_S26_07_play-full-skills-module` plays both configurations. |
| Frontend | `FE_S26_08_show-full-skills-module` shows the chosen rules. |
| MCP and servers | `QA_S26_09_verify-full-skills-module` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S26_06_split-full-skills-module` | GD | Move the extra rules out of core into `full_skills` | — | QA_S09_18_verify-module-choice |
| `BE_S26_07_play-full-skills-module` | BE | Play the core rules with and without `full_skills` | — | GD_S26_06_split-full-skills-module |
| `FE_S26_08_show-full-skills-module` | FE | Show the `full_skills` choices only when it is chosen | — | BE_S26_07_play-full-skills-module |
| `QA_S26_09_verify-full-skills-module` | QA | Verify core and `full_skills` across the servers | — | FE_S26_08_show-full-skills-module, FE_S01_24_register-page-tools |

**Done when:** The scenario runs with the module absent, off, on and off again; only the enabled run differs, and a save that needs the module is never changed silently.

**Closed issues:**
