# S35 Bring a companion to a second fight

## S35 Bring a companion to a second fight

**Goal:** Recruit one follower, give an order, end combat and see the same follower in a second encounter.

**Type:** module, overrides S06

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off; off, every core vector is unchanged.
2. **Backend:** `riftweave arena` with the module enabled answers as the module's vectors say.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; a companion takes its turn on the arena board; disable it and the page is as before.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "companion|arena"}`; `execute` the same call with the module on, and the numbers match step 2.

**Checked:** not yet

**Overrides:** The S06 roster lifetime policy. Ordinary summons still expire. List replaced keys in the manifest’s [`overrides`](../core/overrides.md). Reject undeclared duplicates. The first rule issue settles the exact keys [A].

| Stage | Issue | Result |
| --- | --- | --- |
| Rules | `GD_S35_01` | Define ownership and the roster limit after QA_S06_12. |
| Backend | `BE_S35_02` | Store one persistent follower under its owner and restore the same identity when a new fight starts. Reject another player’s orders. |
| Frontend | `FE_S35_03` | Recruit or dismiss the follower and show who may issue an order. Open the next encounter from the saved party. |
| MCP and HTTP | `QA_S35_04` | Recruit once, command, reload and fight again. Attempt an order from another owner. |

**Done when:** One follower returns with the same owner. Dismissal removes it from the next fight. Repeat the core case with the module absent and disabled after use. [Compare the same fixture across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S35_01_companions-module` | GD | Companions and followers module | GD_S15_05_companions-module | M1-03, PO_S01_01_licensing-audit-tag-v1, QA_S06_12_arena-summoner-playtests |
| `BE_S35_02_persistent-companion` | BE | Resolve persistent companion through command_summons and arena | — | GD_S35_01_companions-module |
| `FE_S35_03_persistent-companion` | FE | Show persistent companion on the party page | — | BE_S35_02_persistent-companion |
| `QA_S35_04_persistent-companion` | QA | Verify persistent companion across the page and servers | — | FE_S35_03_persistent-companion |
