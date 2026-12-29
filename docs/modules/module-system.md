# Formal Module System

Modified: 2026-12-16

**Status:** Implemented — module directory structure, manifest schema, Python loader with discover/validate/merge, conflict detection, and **validator integration**. The core validator (`validate.py`) discovers and validates module data automatically.

---

## Overview

The Riftweave module system is a **data-oriented** extension framework. Modules are self-describing directories under `ruleset/modules/` that can add new entries to existing core collections and introduce entirely new collections.

The design follows three principles:

1. **Declarative** — a module is just a directory containing a `manifest.json` and data files. No registration code needed.
2. **Composable** — modules merge data with core and each other. Conflict detection flags duplicate IDs explicitly.
3. **Backward-compatible** — if no modules exist, `validate.py` behaves exactly as before. The core `ruleset/data/` and `ruleset/schemas/` are untouched.

---

## How to Create a New Module

1. **Create a directory** under `ruleset/modules/<your_module_name>/`.
2. **Add `manifest.json`** with at minimum: `id`, `version`, `description`.
3. **Create `data/`** with JSON files following core data conventions (each file must have a `$schema` field referencing a schema in `ruleset/schemas/`).
4. **List your data files** in `manifest.json` under the `"data"` key.
5. **Run `python ruleset/scripts/validate.py`** — your module data is validated automatically.

Example:

```
ruleset/modules/my-custom-content/
├── manifest.json
└── data/
    └── my_features.json
```

```
// manifest.json
{
  "$schema": "../../schemas/module.manifest.schema.json",
  "id": "my_custom_content",
  "version": "1.0.0",
  "description": "Adds custom features and equipment.",
  "data": ["data/my_features.json"]
}
```

---

## Module Loading Flow

```
┌─────────────────────────────────────────────────────────┐
│                   ruleset/modules/                       │
│                                                         │
│   example-module/          my-module/                   │
│   ├── manifest.json        ├── manifest.json            │
│   ├── data/                ├── data/                    │
│   └── schemas/             └── schemas/                 │
└─────────────────────┬───────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│  1. DISCOVER                                                │
│     validate.py scans modules/  for subdirs with            │
│     manifest.json. Skip hidden dirs (.name).                │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│  2. VALIDATE MANIFEST                                       │
│     Each manifest validated against                         │
│     module.manifest.schema.json                             │
│     Required: id (snake_case), version (semver),            │
│               description                                   │
│     Invalid manifest → ModuleLoadError, module skipped      │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│  3. LOAD DATA FILES                                         │
│     For each path in manifest.data:                         │
│       Parse JSON, validate $schema against schema store     │
│       Run referential integrity checks                      │
│     Missing files or invalid JSON → validation failure      │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────┐
│  4. LOAD SCHEMA FILES (optional)                            │
│     For each path in manifest.schemas:                      │
│       Parse JSON Schema, inject into shared schema_store    │
│       Available for $ref resolution by core + other modules │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼
      Core validation complete → results reported
      Module validation complete → results reported
      Combined: X file(s): Y passed, Z failed

      (Merging is a separate step done by consuming engines
       or test tools, not by validate.py)
```

---

## Merging Rules

When a consuming engine loads modules via `module_loader.merge_data()`, the following rules apply:

### Rule 1: Add, or Override by Listing the Key
Modules may **add** new entries to core collections. A module overrides a core entry only by listing its key in the manifest's `overrides` ([overrides.md](../core/overrides.md), which wins here); a duplicate with no override flag still fails. `merge_data()` does not read `overrides` yet, so it flags every duplicate as a conflict. [V 2026-11-09]

### Rule 2: No Inter-Module Override
If two modules both contribute an entry with the same `key` in the same collection, a conflict is flagged. The first module loaded "wins" in terms of which entry appears in the merged data, but both are flagged.

### Rule 3: Conflicts Are Reported, Not Silently Resolved
The `merge_data()` function returns a list of conflict tuples. The caller decides how to handle them (warn, abort, skip). The default test harness treats any conflict as a failure.

### Conflict Matrix

| Source A | Source B | Outcome |
|----------|----------|---------|
| core (id=1) | module (id=1) | **Conflict**, unless the module lists the key in `overrides` |
| module_a (id=100) | module_b (id=100) | **Conflict** — duplicate across modules |
| core (id=1) | core (id=1) | Not possible (single source) |
| module (id=500) | — (new) | **OK** — appended |
| module (no id) | — | **OK** — appended (no id to check) |

---

## Extension Points

Modules may extend the following core collections. These represent the stable, intended extension surface:

| Collection | Extensible? | Notes |
|------------|-------------|-------|
| `features` | **Yes** | Perks, traits, racial traits |
| `equipment` | **Yes** | Weapons, armor, consumables |
| `spells` | **Yes** | New spells using existing effects |
| `skills` | **Yes** | New skills (must follow existing ability association pattern) |
| `races` | **Yes** | New ancestries and lineages |
| `materials` | **Yes** | New crafting materials |
| `gems` | **Yes** | New gems |
| `ingredients` | **Yes** | New alchemy ingredients |
| `monsters` | **Yes** | New creature entries |
| `backgrounds` | **Yes** | New character backgrounds |
| `traits` | **Yes** | New racial traits (should pair with race entries) |
| `effects` | **Yes** | Modules add rows. Unknown opcodes are ignored. Core key conflicts fail. |
| `conditions` | **Yes** | Modules add bundles. Core key conflicts fail. |
| `abilities` | **No** | Fixed attribute set (str/per/end/int/wil/agi/cha/lck) |
| `wuxing` | **No** | Fixed five-phase system |
| `tiers` | **No** | Fixed crafting quality ladder |

Modules may also introduce **new top-level collections** (e.g. `recipes`, `crafting_recipes`, `cultural_styles`). These are loaded and pass through the validation pipeline as long as they declare a `$schema` that exists in the store.

---

## The Go module registry

The backend finds and reads modules in one place, `backend/internal/module` (BE_S24_10). `Discover(root)` finds every directory of `ruleset/modules/` that holds a `manifest.json`, parses each manifest once (`Parse`: id, version, `requires`, `data`, `schemas`, `overrides`, `extends.collections`), and orders the modules so each comes after the ones it `requires`; modules ready at the same time come in rounds, each round by id. A missing `requires`, a cycle (`modules require each other: a -> b -> a`), and two directories with one id are errors that name them. `Enabled(ids)` is the settings' list: a nil list enables every module, an empty one none, a module left out is known but not loaded, and one whose `requires` is not enabled is refused with its reason. `core.Open`, the WebAssembly opener, and the CLI's `settings` and `files` commands take the registry; none scans for manifests or parses one of its own, and a test fails if a backend file other than the registry (and the module build tool) names `manifest.json`. [V 2026-12-15, `go test ./internal/module ./internal/data`]

`data.Load` reads each module's `data` files and keeps the rows of every array the manifest lists in `extends.collections`, in module order, in `Ruleset.ModuleRows` by array name (`ruleset.ModuleRows["factions"]`), so a module's rows reach the commands and not only the catalog. A module that needs more than rows (Wuxing's phases and cycles) has a handler in a table keyed by its id (`moduleLoaders`); there is no `if` on a module id. Only Wuxing has a handler today; a command that reads another module's rows is its own issue. [V]

## Manifest Format

Every module **must** have a `manifest.json` in its root directory.

```json
{
  "$schema": "../../schemas/module.manifest.schema.json",
  "id":       "example_module",
  "version":  "1.0.0",
  "description": "Demonstration module for the Riftweave module system.",

  "author": "Riftweave Core Team",
  "requires": [],

  "extends": {
    "collections": ["features"],
    "types": {
      "equipment": [],
      "feature":   []
    }
  },

  "data":    ["data/example_features.json"],
  "schemas": []
}
```

| Field | Required | Type | Description |
|-------|----------|------|-------------|
| `$schema` | no | string | Relative path to the manifest schema |
| `id` | yes | snake_case string | Unique identifier for the module |
| `version` | yes | semver string | e.g. "1.0.0", "0.3.1" |
| `description` | yes | string | Human-readable summary |
| `author` | no | string | Creator or maintainer |
| `requires` | no | string[] | Module IDs this module depends on (future use) |
| `extends.collections` | no | string[] | Core collections this module extends |
| `extends.types` | no | object | New enum values added to shared vocabularies |
| `data` | no | string[] | Relative paths to JSON data files |
| `schemas` | no | string[] | Relative paths to JSON Schema files |

---

## Data Files

Data files follow the exact same format as core collection files:

```json
{
  "$schema": "../../../schemas/feature.schema.json",
  "features": [
    {
      "id": 1001,
      "key": "module_demo_perk",
      "label": "Module Demo Perk",
      "description": "A perk added by the example module.",
      "type": "perk",
      "category": "combat",
      "prerequisite": { "abilities": { "str": 5 } },
      "ranks": 1,
      "effects": [
        { "type": "bonus", "target": "melee_damage", "value": 0.05 }
      ]
    }
  ]
}
```

Key rules:
- Each data file **must** declare a `$schema` field pointing to a schema in `ruleset/schemas/`.
- The `$schema` is used by `validate.py` for JSON Schema validation and cross-schema `$ref` resolution.
- A module entry is identified by its `key`. An entry with no `key` falls back to a string `id`, and with neither it is simply appended.

---

## Validation Integration

The core validator (`ruleset/scripts/validate.py`) now includes automatic module discovery and validation:

1. **Core pass:** validates all files under `ruleset/data/` (same as before).
2. **Module pass:** discovers modules under `ruleset/modules/`, validates each manifest, then validates each data file against its `$schema`.
3. **Combined ID index:** module entry IDs are included in the referential integrity index, so cross-references between core and modules are checked.
4. **Combined report:** results from both passes are reported together.

```
18 file(s): 18 passed, 0 failed
  Modules: 1 passed, 0 failed (of 1 module data files)
19 file(s): 19 passed, 0 failed
```

If no modules exist, the output is identical to the pre-module behavior:

```
18 file(s): 18 passed, 0 failed
```

---

## Example Module

A working example lives at `ruleset/modules/example-module/`. It adds a single combat perk (id 1001) to the features collection. Validate it:

```bash
python ruleset/scripts/validate.py
```

Load it programmatically:

```python
from module_loader import load_all_modules, merge_data

modules = load_all_modules()
core_data = {}  # or load from ruleset/data/
merged, conflicts = merge_data(core_data, modules)
```

---

## Running Tests

```bash
python -m unittest ruleset/scripts/test_module_system.py
```

The test suite covers (36 tests):
- Manifest schema validation (required fields, format checks, extra fields)
- Module discovery (empty dirs, hidden dirs, multiple modules, duplicate IDs)
- Data file loading (success, missing files, bad JSON, no-id entries)
- Schema file loading and store injection
- Data merging (no conflicts, conflict with core, conflict between modules, new collections, empty core, empty modules)
- Negative cases (invalid ids, invalid versions, extra manifest fields)
- Integration (example module loads and merges cleanly)
- Edge cases (nonexistent dir, hidden dirs, no modules dir)

---

## Worked Example: Wuxing

Wuxing is the reference for a module that adds a collection, reads tags on core rows, and emits
modifiers. Follow the same steps for a new cross-cutting module.

1. **Keep core independent.** Core rows may carry a tag the module reads (`phase`), but the tag is
   optional in the schema and no core rule reads it.
2. **Make the directory.** `ruleset/modules/wuxing/` holds `manifest.json`, `data/wuxing.json`, and
   `tests/vectors.json`.
3. **Write the manifest.** `id`, `version`, the collections it adds under `extends.collections`
   (`phases`, `cycles`), and its files under `data`.
4. **Point `$schema` home.** A data file names its schema relatively:
   `../../../schemas/wuxing.schema.json`. `validate.py` then checks it with core.
5. **Read tags, never call systems.** `wuxing_reference.py` reads the module's data. A consumer
   emits the result as a modifier through the [contract](../core/contract.md).
6. **Add vectors in the module.** `test_wuxing.py` runs `tests/vectors.json` through the reference.
7. **Teach the backend.** `data.Load` takes module directories and reads each one's manifest, and
   `internal/wuxing` reads the module's data. `core.Open` loads every module beside `ruleset/data`;
   `core.New` loads only the modules it is given. A command whose module is off returns a
   rule error.
8. **Check both ways.** Core vectors must pass with and without the module.

## Known Limitations (v1 Foundation)

- **No dependency resolution** — `requires` is declared but not enforced. Modules are loaded in discovery order only.
- **No schema extension** — module schemas are injected into the store but cannot extend core schema enums. Adding new `equipment.type` values requires a schema update.
- **No override mechanism** — duplicates are flagged but not resolved. An explicit `overrides` policy is a future feature.
- **No module-aware CI step** — the example module is validated in the standard `validate.py` run, but there's no separate CI step for module-only testing.
- **No automatic conflict resolution in merge** — `merge_data()` reports conflicts but does not decide which entry to keep.

These limitations are intentional. The foundation is minimal and mergeable. Each can be addressed in follow-up branches.
