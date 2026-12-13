# gm-world

Modified: 2026-12-04

`rw-gm-world` (FE_S28_07), the route `play/gm_world` under GM tools: hazards, loot, and trade. Laid out as the older bestiary mockup (since replaced, PO_S22_14): a searchable roster on the left, the picked entry and its resolver on the right; one column on a phone. Nothing is saved to a game, and no rule is here: every number comes from the response.

| Block | Command | Roster | Inputs |
| --- | --- | --- | --- |
| `rw-hazard-block` | `hazard` | the hazards | `detect`, `disarm`, `trigger`, or `spell`; one skill of the actor by key, LCK, the d100 (0 sends none), the damage roll, or the spell |
| `rw-loot-block` | `loot` | the loot tables, then the monsters | the rolls, and the looter's LCK |
| `rw-trade-block` | `economy` | none | `convert` a cost, or `trade`: the side, the merchant, the item's cost, and a barter (skill 0 sends none) |

- **`rw-roster`** is the search box over the list; it matches the label or the key.
- **Where the rows come from:** monsters are listed by `catalog`. The catalog has no hazards, loot tables, or merchants, so those and the currency units are read from the ruleset's data files, as the build bundles them; a module's rows are not listed. [V] 2026-12-04, `backend/internal/catalog`

References: [hazards.md](../../../../docs/core/hazards.md), [loot.md](../../../../docs/core/loot.md), [economy.md](../../../../docs/core/economy.md).
