# DE_S02_13_python-reads-monsters-through-collection-rows The Python scripts and tests read the monsters through collection_rows

Date: 2026-12-15
Modified: 2026-12-16

- **Decision:** `collection.monster_rows(data_directory)` is `collection_rows(<data>/monsters, "monsters")`; `validate.py`, `balance_report.py`, `bestiary_reference.py`, `loot_reference.py`, and `monster_reference.py` read the monsters through it, and so do the six tests that read the file (`test_bestiary`, `test_loot`, `test_wuxing`, `test_composition`, `test_typed_bases`, `test_spells`). A scan in `test_collection.py` fails if another script names the one monsters file, so `GD_S02_10` can delete it. No data moved. [V 2026-12-15: `run_tests.py` (every file but the diagram test, fixed in #664), `validate.py` 58 of 58, `go test` unaffected]
- **The issue's `validate.py` reads were already `collection_rows`** in this checkout (two calls); they now call the helper. [V]
- **Test changes, all mine:** the six tests changed where they read, not what they assert. The scan skips its own file, which writes a `core.json` into a temporary copy; a first version scanned itself and the worker could not pass it, so the base was changed (worker branch re-applied). [V]
- **Not done:** the family split itself is `GD_S02_10`, now unblocked on the Python side (it still needs `BE_S02_11`, #659).
