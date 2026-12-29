# S20 Only the chosen modules change play

Modified: 2026-12-29

## S20 Only the chosen modules change play

**Goal:** A fresh install plays the core rules alone. A chosen module adds or overrides rows in the web app, the backend and the agent tools.

**Type:** foundation

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with a module that overrides a row.
2. **Backend:** `riftweave actions` shows the core cost with no settings and the module's cost with the module chosen.
3. **Page:** `./scripts/app.sh`: a fresh browser has every module off; choosing one changes the page, removing it restores it.
4. **Agent:** `riftweave mcp`: `execute` the same action in both configurations; the numbers match step 2.

**Checked:** not yet

**Delivery:** Foundation for the easy core: S21 to S26 start after its final check.

| Stage | Work |
| --- | --- |
| Backend | `BE_S20_24_apply-module-overrides` applies overrides. |
| Rules | `DE_S20_25_python-merge-reads-overrides` does the same in Python. |
| Backend | `BE_S20_26_no-module-on-by-default` changes the default. |
| Frontend | `FE_S20_27_choose-modules` chooses modules. |
| MCP and servers | `QA_S20_28_verify-modules-off-by-default` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S20_24_apply-module-overrides` | BE | Apply a module's overrides in the rules commands | — | — |
| `DE_S20_25_python-merge-reads-overrides` | DE | Read overrides when the Python scripts merge modules | — | — |
| `BE_S20_26_no-module-on-by-default` | BE | Turn no module on unless one is chosen | — | BE_S20_24_apply-module-overrides, DE_S20_25_python-merge-reads-overrides |
| `FE_S20_27_choose-modules` | FE | Choose modules on a settings page | — | BE_S20_26_no-module-on-by-default |
| `QA_S20_28_verify-modules-off-by-default` | QA | Verify that only chosen modules change play | — | FE_S20_27_choose-modules, FE_S01_24_register-page-tools |

**Done when:** A fresh install and an empty list give the same results, a chosen module changes only what it declares, and removing it gives the first results again.

**Closed issues:**
