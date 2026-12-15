#### GD_S02_10_split-monsters-by-family Split monsters/core.json by family
- Status: todo
- Priority: low
- Needs: BE_S02_09_go-loader-reads-collection-files, BE_S02_11_go-monster-readers-read-collection-files
- Modified: 2026-12-14
- Do: `monsters/core.json` is 2,025 lines and every new monster edits it. Move the rows into one file per family (for example `undead.json`, `beasts.json`, `humanoids.json`; the families are the creature types in `monsters/bases/`) and delete `core.json`. Rows, keys, and order inside a family do not change; no row is edited. The Python scripts that read `monsters/core.json` directly (`balance_report.py`, `bestiary_reference.py`, `loot_reference.py`, `monster_reference.py` and the tests that read it) read through `collection.collection_rows` first, or they break [V 2026-12-13, DE_S02_08 decision]; if that passes 20 counted files, split it into a scripts issue and the data move. **Go readers:** `BE_S02_09` covers only the keyed tables; the monster list is also read directly by `data.go`, `monster/compose.go`, and the catalog, which `BE_S02_11` moves first (found 2026-12-14). Open branches that touch `monsters/core.json` conflict once, so merge this when none is open.
- Keys: none
- Files: ~16 (ruleset/scripts/{balance_report,bestiary_reference,loot_reference,monster_reference}.py, ruleset/data/monsters/*.json, docs/modules/monsters.md, docs/backend/files.md, docs/decisions/GD_S02_10_split-monsters-by-family.md, changes/GD_S02_10_split-monsters-by-family.md, this issue)
- See: docs/issues/open/DE_S02_08_collection-in-many-files.md
- Done when: the rows of the new files, put in file order, equal the rows of the old `core.json` as a set (checked by key and by content); every monster sheet vector and the bestiary tests pass unchanged in Python and Go; `validate.py` and `go test ./...` pass.
