# S02 Tools to check the rules

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S02 Tools to check the rules

**Goal:** A person can try any perk in the app, and the level 1 driver plays the rules as written, so later stories are checked with tools and not by hand.

**Type:** foundation

**Check it:**

1. **Rules:** `python ruleset/scripts/level_one.py` reports a fight played by the rules.
2. **Page:** `./scripts/app.sh`, then the compendium shows and tries a perk.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `QA_S02_15_driver-plays-the-rules` | QA | Make the level 1 driver play the rules, and rerun it | QA_S01_07_driver-plays-the-rules | — |
| `FE_S02_16_perk-review-in-the-compendium` | FE | The compendium shows and tries a perk, so the veto can be judged in the app (frontend) | FE_S01_22_perk-review-in-the-compendium | BE_S01_21_perk-columns-in-the-catalog |

**Done when:** both issues are done and the two checks pass.

**Closed issues:**
