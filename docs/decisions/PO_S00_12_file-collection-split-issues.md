# PO_S00_12_file-collection-split-issues File the split of a collection

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** the source of a collection may be many files; at run time a collection is one array. [V 2026-12-13: `features/core.json` 6,769 lines, `monsters/core.json` 2,025; the Go loader names one file per collection]
  - Three issues, because a rule and its two readers are different roles: `DE_S02_08` (rule, `validate.py`, vectors), `BE_S02_09` (Go loader), `GD_S02_10` (the move of the monster rows).
- **A registry, not a new layout:** the Go `Table[Row]` already is one dense slice and a key to index map per collection. Splitting files does not touch it.
- **Struct of arrays:** not for rows read at load. Consider it per collection when a measured loop reads one or two fields of many rows. [A]
- **Not decided:** which other collections split after monsters (features, spells, and effects are the large ones). [U]
- **Why a separate GD issue:** the move is data only, and it makes every open branch that edits `monsters/core.json` conflict once.
