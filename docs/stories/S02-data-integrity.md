# S02 Normal forms and data integrity

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S02 Normal forms and data integrity

**Type:** foundation. **Closed 2026-12-24:** no open issues. It takes no new issues.

**Goal:** The schemas and data meet the third normal form, with one casing for properties, and an integrity gate keeps them there.

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `DE_S02_01_one-property-casing` | DE | One property casing | M5-40 | M5-37 |
| `DE_S02_02_second-normal-form` | DE | Second normal form: a reference is the key alone | M5-71 | M5-70 |
| `DE_S02_03_monster-hp-computed` | DE | Third normal form: monster hit points are computed | M5-74 | M5-73 |
| `DE_S02_04_descriptions-without-numbers` | DE | Third normal form: a description does not restate its numbers | M5-75 | DE_S02_02_second-normal-form |
| `DE_S02_05_spell-mana-computed` | DE | Third normal form: a spell's mana is computed, and every reader shows the number | | BE_S08_10_compendium-catalog-cli |
| `DE_S02_06_pydantic-models-in-python` | DE | Typed models in the Python scripts with pydantic | — | — |
| `DE_S02_07_pydantic-models-for-creation` | DE | Typed models for the creation command in Python | — | DE_S02_06_pydantic-models-in-python |
| `DE_S02_08_collection-in-many-files` | DE | A collection can live in many files, merged into one array | — | — |
| `BE_S02_09_go-loader-reads-collection-files` | BE | The Go loader reads every file of a collection | — | DE_S02_08_collection-in-many-files |
| `BE_S02_11_go-monster-readers-read-collection-files` | BE | The Go readers of monsters, and the catalog's collections, read every file of a collection | — | BE_S02_09_go-loader-reads-collection-files |
| `DE_S02_13_python-reads-monsters-through-collection-rows` | DE | The Python scripts and tests read the monsters through `collection_rows` | — | DE_S02_08_collection-in-many-files |
| `GD_S02_10_split-monsters-by-family` | GD | Split monsters/core.json by family | — | BE_S02_09_go-loader-reads-collection-files, BE_S02_11_go-monster-readers-read-collection-files, DE_S02_13_python-reads-monsters-through-collection-rows |
| `PO_S02_12_file-go-monster-readers` | PO | File the Go monster readers that GD_S02_10 needs | — | — |
| `PO_S02_14_split-the-monsters-scripts-first` | PO | File the Python half of the monsters split | — | — |

**GitHub:** story [#260](https://github.com/SETA1609/riftweave-core/issues/260); tasks [`DE_S02_01_one-property-casing` #282](https://github.com/SETA1609/riftweave-core/issues/282), [`DE_S02_02_second-normal-form` #283](https://github.com/SETA1609/riftweave-core/issues/283), [`DE_S02_03_monster-hp-computed` #284](https://github.com/SETA1609/riftweave-core/issues/284), [`DE_S02_04_descriptions-without-numbers` #285](https://github.com/SETA1609/riftweave-core/issues/285).

**Done when:** every issue above is done, and validate.py and test_integrity.py enforce the normal forms and the casing on every collection.

**Closed issues:**

- [x] `DE_S02_02_second-normal-form` Second normal form: a reference is the key alone (#394, 2026-11-20)
- [x] `DE_S02_04_descriptions-without-numbers` Third normal form: a description does not restate its numbers (#395, 2026-11-20)
- [x] `DE_S02_03_monster-hp-computed` Third normal form: monster hit points are computed (#397, 2026-11-20)
- [x] `DE_S02_01_one-property-casing` One property casing (#398, 2026-11-20)
- [x] `DE_S02_05_spell-mana-computed` Third normal form: a spell's mana is computed, and every reader shows the number (#461, 2026-11-24)
- [x] `DE_S02_06_pydantic-models-in-python` Typed models in the Python scripts with pydantic (#607, 2026-12-10)
- [x] `DE_S02_07_pydantic-models-for-creation` Typed models for the creation command in Python (#615, 2026-12-11)
- [x] `DE_S02_08_collection-in-many-files` A collection can live in many files, merged into one array (#643, 2026-12-13)
- [x] `BE_S02_09_go-loader-reads-collection-files` The Go loader reads every file of a collection (#648, 2026-12-14)
- [x] `PO_S02_12_file-go-monster-readers` File the Go monster readers that GD_S02_10 needs (#657, 2026-12-15)
- [x] `PO_S02_14_split-the-monsters-scripts-first` File the Python half of the monsters split (#662, 2026-12-15)
- [x] `BE_S02_11_go-monster-readers-read-collection-files` The Go readers of monsters, and the catalog's collections, read every file of a collection (#659, 2026-12-16)
- [x] `DE_S02_13_python-reads-monsters-through-collection-rows` The Python scripts and tests read the monsters through `collection_rows` (#665, 2026-12-16)
- [x] `GD_S02_10_split-monsters-by-family` Split monsters/core.json by family (#672, 2026-12-16)
