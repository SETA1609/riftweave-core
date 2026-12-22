#### GD_S02_10_split-monsters-by-family Split monsters/core.json by family
- Merged: #672, 2026-12-16
- Priority: low
- Needs: BE_S02_09_go-loader-reads-collection-files, BE_S02_11_go-monster-readers-read-collection-files, DE_S02_13_python-reads-monsters-through-collection-rows
- Modified: 2026-12-16
- Do: `monsters/core.json` is 2,025 lines and every new monster edits it. Move the rows into one file per family (for example `undead.json`, `beasts.json`, `humanoids.json`; the families are the creature types in `monsters/bases/`) and delete `core.json`. Rows, keys, and order inside a family do not change; no row is edited. The Python scripts and tests that read `monsters/core.json` directly are `DE_S02_13` (it passed 20 counted files with the data move, so it is split off, 2026-12-15); this issue is the data move, the two docs, and the check that the split equals the old file. **Go readers:** `BE_S02_09` covers only the keyed tables; the monster list is also read directly by `data.go`, `monster/compose.go`, and the catalog, which `BE_S02_11` moves first (found 2026-12-14). Open branches that touch `monsters/core.json` conflict once, so merge this when none is open.
- Keys: none
- Files: ~16 (ruleset/scripts/{balance_report,bestiary_reference,loot_reference,monster_reference}.py, ruleset/data/monsters/*.json, docs/modules/monsters.md, docs/backend/files.md, docs/decisions/GD_S02_10_split-monsters-by-family.md, changes/GD_S02_10_split-monsters-by-family.md, this issue)
- See: docs/issues/open/DE_S02_08_collection-in-many-files.md
- Done when: the rows of the new files, put in file order, equal the rows of the old `core.json` as a set (checked by key and by content); every monster sheet vector and the bestiary tests pass unchanged in Python and Go; `validate.py` and `go test ./...` pass.
