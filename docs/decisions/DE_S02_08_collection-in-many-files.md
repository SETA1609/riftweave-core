# DE_S02_08_collection-in-many-files A collection can live in many files

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** a collection is the array named like its directory, and its rows are those of every `*.json` file in the directory, in file-name order. No data moved. [V 2026-12-13: `test_collection.py`, 19 tests, and `validate.py` run on copies with `maneuvers`, `builds`, `weapon_families`, `attack_sequences` split in two]
- **The array is named like the directory, not "any list".** The first version took every list of a file as a collection; splitting `attack_sequences/core.json` (which also holds `ranged_hands`, a list that is not rows) failed. Caught by a hidden test.
- **Equipment is exempt** (`KEYED_PER_FILE`): `core:weapon/shield` and `core:armor/shield` may share a key. No collision exists today. [V 2026-12-13]
- **Merge cases live in `ruleset/tests/fixtures/collections/cases.json`, not in `vectors/`.** The Go test runs every file of `vectors/` as a core command, and a loader case is not one. The Go loader (BE_S02_09) reads the same fixture. This changes the issue text, which said vectors.
- **Done in `validate.py`:** 14 whole-collection reads and the `monsters` and `spells` base resolution (a base may be in a sibling file) go through `collection_rows`.
- **Not done, and needed by `GD_S02_10`:** other scripts read `monsters/core.json` directly (`balance_report.py`, `bestiary_reference.py`, `loot_reference.py`, `monster_reference.py` and some tests). They break when `core.json` is removed. `GD_S02_10` now lists them. [V 2026-12-13, grep]
- **Rough edges:** a broken base of a split `monsters` or `spells` collection is reported once per file, not once; the gate reports only the first problem of a directory; `load_spells` treats `spells/core.json` as the directory. [A]
- **Not decided:** which collections split after monsters. [U]
