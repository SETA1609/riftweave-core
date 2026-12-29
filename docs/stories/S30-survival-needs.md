# S30 Eat and drink before resting

Modified: 2026-12-28

## S30 Eat and drink before resting

**Goal:** Track hunger and thirst through a meal and one rest without changing the core food rows.

**Type:** module, overrides S15

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off; off, every core vector is unchanged.
2. **Backend:** `riftweave rest` with the module enabled answers as the module's vectors say.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; the play sheet shows the meters and a meal lowers hunger; disable it and the page is as before.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "rest|consume"}`; `execute` the same call with the module on, and the numbers match step 2.

**Checked:** not yet

**Overrides:** The S15 time and meal effects after core consumption and rest work. List replaced keys in the manifest’s [`overrides`](../core/overrides.md). Reject undeclared duplicates. The first rule issue settles the exact keys [A].

| Stage | Issue | Result |
| --- | --- | --- |
| Rules | `GD_S37_01` | Set the two rates, nutrition rows and threshold conditions. Start with a core rest and meal on the S15 sheet. |
| Backend | `BE_S37_02` | Advance both meters from elapsed time. Apply the threshold condition once and read nutrition by consumable reference. |
| Frontend | `FE_S37_03` | Show the next threshold and changes after eating, drinking or resting. Keep the existing meal replacement display. |
| MCP and HTTP | `QA_S37_04` | Start below a threshold. Rest across it, eat, drink and try to eat in combat. |

**Done when:** Meter values, remaining food and active penalties agree with the nutrition vectors. Repeat the core case with the module absent and disabled after use. [Compare the same fixture across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S30_05_survival-needs-module` | GD | Survival needs module | GD_S37_01_survival-needs-module, GD_S15_07_survival-needs-module | M1-04, M1-05, M2-07, PO_S21_13_licensing-audit-tag-v1, FE_S15_13_conditions-panel-sets-the-status |
| `BE_S30_06_survival-needs` | BE | Resolve survival needs through consume and rest | BE_S37_02_survival-needs | GD_S30_05_survival-needs-module |
| `FE_S30_07_survival-needs` | FE | Show survival needs on the play sheet | FE_S37_03_survival-needs | BE_S30_06_survival-needs |
| `QA_S30_08_survival-needs` | QA | Verify survival needs across the page and servers | QA_S37_04_survival-needs | FE_S30_07_survival-needs |
