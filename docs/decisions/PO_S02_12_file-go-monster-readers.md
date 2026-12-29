# PO_S02_12_file-go-monster-readers File the Go monster readers that GD_S02_10 needs

Date: 2026-12-14
Modified: 2026-12-16

- **Found:** `BE_S02_09` (PR #648) made the keyed tables read every file of a collection, and its decision said steps with a reader of their own still name one file. `GD_S02_10` was written as if that covered monsters. It does not: `data.go` (`loadMonsters`), `monster/compose.go` (`coreFile`), and the catalog (`file: "monsters/core.json"`) read the one file. [V 2026-12-14]
- **Decision:** file `BE_S02_11` to move those three (and the catalog's other collections named like their directory) onto one `data.CollectionRows`, and make `GD_S02_10` wait for it, so the split cannot land with Go unable to read the monsters. The Python scripts the issue names are still part of `GD_S02_10`. [A]
- **Left:** the other one-file steps (effects refs, conditions, spells, hazards, items, loot) stay as `BE_S02_09` listed them; none is a collection a split is planned for.
