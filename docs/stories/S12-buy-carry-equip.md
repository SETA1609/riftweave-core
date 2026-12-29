# S12 Buy, carry, and equip items

Modified: 2026-12-29

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S12 Buy, carry, and equip items

**Goal:** A player buys a sword, equips it, sells a potion, and sees the attack use the sword. Spending more coins than they have is refused.

**Type:** core

**Check it:**

1. **Rules:** `./scripts/test.sh` passes the item vectors.
2. **Backend:** the command buys and equips on a saved character.
3. **Page:** `./scripts/app.sh`, then the sheet's inventory does the same.
4. **Agent:** `search` finds the command and `execute` gives the same result.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S12_11_buy-carry-equip-rules` | GD | Say how a character gets, carries, equips, and loses an item | GD_S09_10_buy-carry-equip-rules | — |
| `BE_S12_12_inventory-command` | BE | Change a character's items and coins as session steps (backend) | BE_S09_11_inventory-command | GD_S12_11_buy-carry-equip-rules |
| `FE_S12_10_inventory-and-coins` | FE | Inventory, equipment, and coins on the sheet (frontend) | FE_S09_09_inventory-and-coins | BE_S12_12_inventory-command, FE_S25_07_current-character-profile-page |
| `QA_S12_13_verify-buy-carry-equip` | QA | Verify buy, carry, and equip across the page and servers | QA_S09_13_verify-buy-carry-equip | FE_S12_10_inventory-and-coins |

**Done when:** the same fixture gives the same actor on the page, over HTTP, and through `execute`, and a refusal leaves it unchanged.

**Closed issues:**
