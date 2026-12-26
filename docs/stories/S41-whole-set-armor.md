# S41 Wear one complete armor set

## S41 Wear one complete armor set

**Goal:** Equip one item for the entire body, replace it or remove it. A shield stays in the offhand. A player can fight and replay a session with no module installed.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the armor set vectors pass in Python and Go.
2. **Backend:** `riftweave combat` resolves a hit against the equipped set and shows the reduction it used.
3. **Page:** `./scripts/app.sh`, then equip one set from the inventory panel, take a hit in the arena, swap it and reload.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "equip|combat"}`; `execute` the same swap and hit, and the numbers match step 2.

**Checked:** not yet

**Delivery:** Core

| Stage | Work |
| --- | --- |
| Rules | `GD_S41_01_whole-set-armor` defines legal equipment and expected protection. |
| Backend | `BE_S41_02_equip-armor-set` resolves the loadout for sessions and combat. |
| Frontend | `FE_S41_03_armor-set-on-sheet` uses the resolved choices and totals on the play sheet. |
| MCP and servers | `QA_S41_04_verify-armor-set` verifies discovery, execution, HTTP responses and replay. |

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S41_01_whole-set-armor` | GD | Define one equipped item as the whole armor set | — | GD_S01_19_worn-armor-against-the-damage-bands |
| `BE_S41_02_equip-armor-set` | BE | Resolve one armor set for the stored actor | — | GD_S41_01_whole-set-armor, BE_S08_42_arena-party-fighters-from-actors |
| `FE_S41_03_armor-set-on-sheet` | FE | Equip a complete set from the inventory | — | BE_S41_02_equip-armor-set, FE_S25_08_inventory-and-coins |
| `QA_S41_04_verify-armor-set` | QA | Verify one armor set across the sheet and servers | — | FE_S41_03_armor-set-on-sheet, FE_S08_34_arena-page, FE_S32_05_register-page-tools |

**Done when:** Run the [same scenario across all interfaces](../../ROADMAP.md#feature-delivery) and attach the results to the final QA issue. Start unarmored. Equip `core:armor/steel_chainmail` as one set [A], swap sets, then remove it. Replay a fixed physical hit at each step. Compare armor DR, shield DR, HP and saved equipment. Refuse two sets without changing the actor.
