# S40 Rate how dangerous a monster is

Modified: 2026-12-29

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S40 Rate how dangerous a monster is

**Goal:** A GM sees that a level 1 monster that can paralyze or cause bleeding is more dangerous than one that only attacks, and sorts the bestiary by it.

**Type:** core

**Check it:**

1. **Rules:** `./scripts/test.sh` passes the threat vectors.
2. **Backend:** `riftweave catalog` returns a threat rating for each monster.
3. **Page:** `./scripts/app.sh`, then sort the bestiary by threat.
4. **Agent:** `execute` returns the same rating.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S40_07_threat-rating-rules` | GD | Rate a monster's threat from what it can do | GD_S33_11_threat-rating-rules | — |
| `BE_S40_08_threat-rating-command` | BE | Compute the threat rating (backend) | BE_S33_12_threat-rating-command | GD_S40_07_threat-rating-rules |
| `FE_S40_09_threat-rating-in-bestiary` | FE | Show and sort by threat in the bestiary (frontend) | FE_S33_13_threat-rating-in-bestiary | BE_S40_08_threat-rating-command |
| `QA_S40_10_verify-threat-rating` | QA | Verify the threat rating across the page and servers | QA_S33_14_verify-threat-rating | FE_S40_09_threat-rating-in-bestiary |

**Done when:** the same monster has the same rating on the page, over HTTP, and through `execute`.

**Closed issues:**
