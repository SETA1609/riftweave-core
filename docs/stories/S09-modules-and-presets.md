# S09 Full game or beginner game, by modules

Modified: 2026-12-29

## S09 Full game or beginner game, by modules

**Goal:** A player gets the full game, or picks the beginner game for new players and one-night play. The web app, the backend and the agent tools use only the chosen modules.

**Type:** foundation

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with a module that overrides a row.
2. **Backend:** `riftweave actions` shows the module's cost with the module chosen and the core cost without it.
3. **Page:** `./scripts/app.sh`: a fresh browser asks, with the full game preselected; each choice changes the pages and is kept.
4. **Agent:** `riftweave mcp`: `execute` the same action in both configurations; the numbers match step 2.

**Checked:** not yet

**Delivery:** Foundation for the two games. Every later rule, command and page is built against the chosen modules.

| Stage | Work |
| --- | --- |
| Backend | `BE_S09_14_apply-module-overrides` applies overrides. |
| Rules | `DE_S09_15_python-merge-reads-overrides` does the same in Python. |
| Backend | `BE_S09_16_full-and-beginner-presets` names the presets. |
| Frontend | `FE_S09_17_choose-full-or-beginner` asks and remembers. |
| MCP and servers | `QA_S09_18_verify-module-choice` verifies the three interfaces. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S09_14_apply-module-overrides` | BE | Apply a module's overrides in the rules commands | — | — |
| `DE_S09_15_python-merge-reads-overrides` | DE | Read overrides when the Python scripts merge modules | — | — |
| `BE_S09_16_full-and-beginner-presets` | BE | Name the full and the beginner module presets | — | BE_S09_14_apply-module-overrides, DE_S09_15_python-merge-reads-overrides |
| `FE_S09_17_choose-full-or-beginner` | FE | Ask full game or beginner game at first start | — | BE_S09_16_full-and-beginner-presets |
| `QA_S09_18_verify-module-choice` | QA | Verify that only chosen modules change play | — | FE_S09_17_choose-full-or-beginner, FE_S01_24_register-page-tools |

**Done when:** Each preset gives its own results over all three interfaces, a chosen module changes only what it declares, and a save is never changed silently.

**Closed issues:**
