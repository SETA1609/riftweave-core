# Composition

Modified: 2026-12-12

Many rows are built from parts instead of written out: a monster from a creature type and
templates, a weapon from a base and a material's overrides. There is one way to do it. Any new
composed row (a bound weapon, a summon with its power and nature) uses this order and these
merge rules, not a procedure of its own.
Every family that builds on a base is drawn, from the schemas and the data, in
[composition-diagram.md](composition-diagram.md).

```
row = compose(base, layers, overrides)
1  start     a copy of the base
2  layers    each layer changes the copy, in order (a template, one per slot)
3  overrides each field of overrides lands on top
4  identity  key, id, and source come from the row itself, never from a part
```

A **base** is what the row is and is never a template; a **template** is a layer, named by its slot
(`element`, `power`, `nature`, `minion`), the same for a monster and a character
([templates.md](templates.md#the-names)); an **override** is the row's own `overrides`, which land last.

## How an override lands

| Value | Result |
| --- | --- |
| A plain value, or a list | Replaces the field |
| `{ "$extend": [...] }` on a list | Appends to the field |
| `{ "$replace": value }` | Replaces the field whole, for an object that drops some of the base's fields (a derived monster's `resist`) |
| Any other object (`cost`, `attributes`, `weapon`, `resist`) | Merged field by field, each field by these same rules; fields it does not name keep the base's value (M5-73) |
| An object on a spell (`cost`, `save`, a summon block) | Merged per field; fields it does not name keep the base's value (M3-26) |

An override lists only what differs: a value equal to what the row inherits (after its layers)
is a copy of a fact about the base, and `validate.py` fails it
([integrity.md](integrity.md#5-an-override-lists-only-what-differs)). A new `cost.quantity` is
written alone, without the `cost.unit` it keeps. Both loaders merge the same way: Python's
`_merge_field` and Go's `data.MergeOverride`. [V 2026-11-17]

A base is what the row starts from: a creature type, another monster, or an equipment base, named by a typed reference ([keys.md](keys.md)). A
layer knows only how to change a row, so adding a kind of layer adds no merge rule. Composition
merges into one flat row; there is no inheritance at run time, and a consumer reads the flat
row. `ruleset/scripts/validate.py` holds the function, `compose_row`. [V 2026-11-10]

## A base that is an item

An equipment base (`equipment/bases/<category>/`) states `is_item`. When it is `true`, the base
is also the item of the same key, with no overrides: `bases/weapons/dagger.json` is
`core:weapon/dagger`, and `weapons.json` holds no row for it. A row in the item file exists only
where it changes something (`cursed_iron_longsword` on the `longsword` base). When it is
`false`, the base is a shape only and no item of its key exists (`ring_base`, `plate`). A row
whose key is an item base's key is a duplicate and fails validation. `is_item`, like
`default_materials`, is read from the base and is not a field of the resolved item.

Every reader of equipment (the validator, the loot and economy references, the Go loader) reads
the item base rows first, in file-name order, then the file's rows, through one helper:
`equipment_rows` in `validate.py`, `equipmentRows` in `backend/internal/data`. [V 2026-11-11]

## A spell built on a spell

A spell row may name `base`, another spell in the same file (`core:spell/<key>`), and
`overrides`, the fields that differ (M3-26). It composes as any row does: a copy of the base spell, then the
overrides, with an object field merged per field (the table above), so an override of
`cost.mana` keeps the base's `cost.reagents`. The row's own `key`, `label`, `description`, and
`source` are its identity; the base's are never kept. The base is an ordinary spell and stays
castable. A base may not itself name a base, so there is one level and no cycle, and a base that
does not resolve is a validation error. Python (`validate.py`, `resolve_spell_bases`) and
the Go loader resolve spell bases before anything reads a spell, so every check, reference, and
command reads the flat row. [V 2026-11-14, `test_spells.py`, `go test ./internal/data`, the
`greater_unlock` casting vector] A module's spell built on a core spell is not resolved yet. [A]

The rules specific to each kind of row stay with it: monsters in
[monsters.md](../modules/monsters.md), and module overrides of a whole row in
[overrides.md](overrides.md).
