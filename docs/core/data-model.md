# Data model

Modified: 2026-11-18

What shape Riftweave's information has. For what a data model is, the common types, and why
this one was chosen, see [the theory page](../theory/data-models.md). This page links to the
document that owns each rule and does not repeat it.

The collections and the references between them are drawn, from the schemas, in
[data-model-diagram.md](data-model-diagram.md) (Mermaid ER diagrams), and what a row is built on
(a base and its overrides, a monster's templates) in [composition-diagram.md](composition-diagram.md)
(Mermaid class diagrams); regenerate both with `python ruleset/scripts/data_model_diagram.py --write`. The rows themselves are drawn as Mermaid
flowcharts: the perk prerequisites in [perk-ladders.md](perk-ladders.md) and every formula tree in
[formula-trees.md](formula-trees.md) (regenerate with `python ruleset/scripts/data_flowcharts.py --write`).

## The type

Riftweave is **a relational model stored as JSON documents**, loaded by the backend into flat
in-memory tables. It is a hybrid, and each layer has its own type. [V 2026-11-11]

| Layer | Type | What that means here |
| --- | --- | --- |
| Logical | Relational | Tables of rows, unique keys, references that act as foreign keys, one fact in one place |
| Storage | Document | JSON files under `ruleset/data/`, with some nested lists, such as a spell's `effects` |
| Runtime | Flat tables | `backend/internal/data`: dense slices of rows with a key index, built once at load |

## The parts

| Part | Rule | Owner |
| --- | --- | --- |
| Tables of rows | A file wraps named lists of rows. A row's identity is its `key`; a few vocabulary rows use a string `id`. [V 2026-11-11] | [keys.md](keys.md) |
| Schemas | Every data file names its JSON Schema, except `formulas/` (below), and unknown fields are rejected. [V 2026-11-11] | `ruleset/schemas/` |
| References | `core:<category>/<key>`. A numeric id is not a reference. [V 2026-11-11] | [keys.md](keys.md), [integrity.md](integrity.md) |
| Shared pools | An effect is one row; spells, consumables, and ingredients point at it. [V 2026-11-11] | `ruleset/data/effects/core.json` |
| Composition | A row is a base, plus templates, plus overrides, merged into one flat row. [V 2026-11-11] | [monsters.md](../modules/monsters.md), [overrides.md](overrides.md) |
| Normal forms | The source files must meet 1NF, 2NF, and 3NF: one kind of value per field, no fact about part of a key, no fact about another non-key field. The forms past 3NF (BCNF, 4NF, 5NF) are not required, so data may be denormalized beyond 3NF. Generated files and the runtime tables may copy. [V 2026-11-17] | [normal-forms.md](../theory/normal-forms.md), [integrity.md](integrity.md) |
| Stored and computed | Store the primary facts. Derived stats are functions of them. [V 2026-11-11] | [contract.md](contract.md), [derived.md](derived.md) |
| One way to change a value | A modifier, with one stacking rule. [V 2026-11-11] | [contract.md](contract.md), [modifier.md](modifier.md) |
| Modifier targets | A modifier's `target` is a key naming one row, of the kind its operation needs; targets no other table holds are rows of `modifier_targets`. [V 2026-11-11] | [modifier.md](modifier.md#target), [integrity.md](integrity.md) |
| Formulas as data | Math is a tree in JSON, compiled by the backend to a flat program. [V 2026-11-11] | [formula.md](formula.md) |
| Rolls as inputs | The rules never roll. A roll is an input, so a result can be repeated. [V 2026-11-11] | [resolution.md](resolution.md) |
| Vectors | An input and its exact expected result. An implementation that disagrees is wrong. [V 2026-11-11] | [vectors.md](vectors.md) |
| Modules | A module adds rows, and overrides a core row only by listing its key. [V 2026-11-11] | [overrides.md](overrides.md) |

## What it is not

- **Not entity-component (ECS).** A monster is a whole row, not an id with attachable
  components. `monsters.md` describes ECS as a possible later path. [V 2026-11-11]
- **Not object inheritance.** Base, templates, and overrides merge into one flat row. A
  derived monster cannot change its creature type. [V 2026-11-11]
- **Not a database.** There is no query engine or transaction. The files are the source of
  truth, and git is their history. [V 2026-11-11]

## A collection in many files

A collection's rows may live in several files, so a large table does not make every pull request edit the same file. [V 2026-12-13, `test_collection.py`]

- **The rule:** a collection is the array named like its directory (`data/maneuvers/` holds `maneuvers`), and its rows are those of every `*.json` file in that directory and its folders, in the order of their paths, so alphabetical. Each file is a wrapper object whose `$schema` points at the same schema file (written relative to the file, so longer in a folder) and that array. Other top-level keys of a file (`rules`, a second list) are not rows and are not merged. `bases/` folders and hidden files and folders are not read.
- **One row per file:** a folder inside a collection is a family (`monsters/undead/`), and each file in it holds one row and is named after its key (`skeleton.json`). Files directly in the collection's directory may still hold many rows while the data moves. Order in a list is the order of the paths; a table where order carries meaning gets an `order` field. The Python reference reads folders since DE_S00_67; the Go core does not yet.
- **One keyspace:** a `key` in two files, or twice in one, fails `validate.py` and names the files ([integrity gate 10](integrity.md#10-the-files-of-one-collection-share-one-keyspace)). A module may redefine a key only by listing it in its manifest's `overrides`; the later row takes the earlier row's place.
- **Left alone:** `bases/` directories, `equipment/` (a key is unique within its category, so its files are not one keyspace), and a directory's files that hold another array (`monsters/templates.json`).
- **Code:** `ruleset/scripts/collection.py` (`collection_rows`) in Python. The Go loader reads the same files into its `Table` ([files.md](../backend/files.md#the-rulesets-own-files)), against the cases in `ruleset/tests/fixtures/collections/cases.json`. No data file has moved yet.

## Known exceptions

Places where the data does not yet follow the model:

- **Formulas have no schema.** The four files in `formulas/` name no `$schema`, so `validate.py` skips them with a warning. [V 2026-11-11]
- **JSON Schema cannot check references.** `validate.py` and tests do that on top of it, and a
  free-text field such as `parameter` is only checked where a test says so. [V 2026-11-11]
- **Module overrides.** `module_loader.merge_data()` does not read `overrides` yet.
  [V 2026-11-11]
- **Normal-form gaps.** Enums written beside their tables (M5-72) and descriptions that restate numbers outside `features` (M5-75 gates features only); a spell's mana is computed, not stored (DE_S02_05), as a monster's HP is (DE_S02_03); each issue holds its audit counts, and [normal-forms.md](../theory/normal-forms.md) explains the forms. [V 2026-11-17]
