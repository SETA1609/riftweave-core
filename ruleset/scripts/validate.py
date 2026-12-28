#!/usr/bin/env python3
"""Validate all JSON data files against their $schema references.

If modules exist under ruleset/modules/, each module's manifest and data files
are also validated. Module data files share the same schema store as core data.
"""

import copy
import json
import math
import os
import re
import functools
from functools import partial
import sys
import warnings
from pathlib import Path

from jsonschema import Draft7Validator, ValidationError
from jsonschema.exceptions import best_match
from referencing import Registry, Resource
from referencing.exceptions import NoSuchResource
from referencing.jsonschema import DRAFT7
from urllib.parse import unquote, urlparse

import collection

ROOT = Path(__file__).resolve().parent.parent
DATA_DIR = ROOT / "data"
SCHEMA_DIR = ROOT / "schemas"
MODULES_DIR = ROOT / "modules"
MONSTERS_BASES_DIR = DATA_DIR / "monsters" / "bases"


# Mapping: delivery context name -> required channel name.
# Extend this dict to add enforcement for new delivery channels.
CHANNEL_REQUIREMENTS = {
    "ingredient": "ingredient",
    "enchantment": "enchantment",
    "maneuver": "maneuver",
    "grenade": "grenade",
}


def _format_channel_violation(
    effect_ref, required_channel, declared_channels, location
):
    declared = sorted(declared_channels) if declared_channels else []
    effect_key = effect_ref.split("/")[-1] if "/" in effect_ref else effect_ref
    return (
        f"Validation Error:\n"
        f"  Effect '{effect_key}' is used as '{required_channel}' in {location},\n"
        f"  but only declares these channels: {declared}"
    )


def validate_effect_channel(effect_ref, used_in, effect_channels):
    """Return True if the effect is permitted for the given delivery context.

    The required channel is looked up from CHANNEL_REQUIREMENTS using `used_in`.
    Module refs (module:) are accepted without channel data.
    Non-core refs pass silently (existence errors are caught elsewhere).
    """
    if not isinstance(effect_ref, str) or effect_channels is None:
        return True
    if effect_ref.startswith("module:"):
        return True
    if not effect_ref.startswith("core:"):
        return True
    required_channel = CHANNEL_REQUIREMENTS.get(used_in)
    if required_channel is None:
        return True
    declared = effect_channels.get(effect_ref, set())
    return required_channel in declared


def build_effect_channels(data_files, module_data_files=None):
    """Build 'core:effect/<key>' -> set(channels) map for enforcement.

    Collects from core and module data files (later entries override,
    supporting module overrides of core effects).
    """
    channels = {}
    fps = list(data_files or [])
    if module_data_files:
        fps.extend(fp for fp, _ in module_data_files)
    for fp in fps:
        try:
            data = json.loads(fp.read_text())
        except (json.JSONDecodeError, OSError):
            continue
        effs = data.get("effects")
        if not isinstance(effs, list):
            continue
        for item in effs:
            if isinstance(item, dict):
                key = item.get("key")
                chlist = item.get("channels")
                if isinstance(key, str) and isinstance(chlist, list):
                    channels[f"core:effect/{key}"] = set(chlist)
    return channels


# Maps equipment source filenames to namespaced reference categories.
# Cross-references use core:<category>/<key> with singular category names
# (e.g. core:weapon/shortsword, core:armor/leather_jerkin, core:consumable/potion_minor_healing).
EQUIPMENT_FILE_CATEGORIES = {
    "weapons.json": "weapon",
    "armor.json": "armor",
    "consumables.json": "consumable",
    "accessories.json": "accessory",
    "gear.json": "gear",
    "ammunition.json": "ammunition",
}

# Maps collection names to their singular category for namespaced refs.
COLLECTION_CATEGORIES = {
    "effects": "effect",
    "spells": "spell",
    "ingredients": "ingredient",
    "skills": "skill",
    "features": "feature",
    "races": "race",
    "conditions": "condition",
    "materials": "material",
    "gems": "gem",
    "monsters": "monster",
    "summons": "summon",
    "backgrounds": "background",
    "recipes": "recipe",
    "crafted_items": "crafted_item",
    "origins": "origin",
    "hazards": "hazard",
    "checks": "check",
    "natural_weapons": "natural_weapon",
    "monster_templates": "template",
    "character_templates": "template",
    "skill_groups": "skill_group",
    "weapon_families": "weapon_family",
    "summon_bonuses": "summon_bonus",
    "maneuvers": "maneuver",
    "stances": "stance",
}


def load_store():
    store = {}
    for f in sorted(SCHEMA_DIR.glob("*.schema.json")):
        store[f.as_uri()] = json.loads(f.read_text())
    return store


_REGISTRIES = {}
_VALIDATORS = {}


@functools.lru_cache(maxsize=None)
def _retrieve(uri):
    """Load a schema that is not in the store from its file, as RefResolver did (schema.json is
    not a *.schema.json, so it is reached this way). Only local files; cached per uri."""
    parsed = urlparse(uri)
    if parsed.scheme != "file":
        raise NoSuchResource(ref=uri)
    try:
        contents = json.loads(Path(unquote(parsed.path)).read_text())
    except OSError:
        raise NoSuchResource(ref=uri) from None
    return Resource(contents=contents, specification=DRAFT7)


def schema_registry(store):
    """A `referencing` registry of every schema in `store` ({file uri: schema}), under its file uri
    and under its own `$id` where it has one. Built once per store (OPS_S00_06)."""
    key = id(store)
    if key not in _REGISTRIES:
        registry = Registry(retrieve=_retrieve).with_resources(
            (uri, Resource(contents=schema, specification=DRAFT7)) for uri, schema in store.items()
        )
        _REGISTRIES[key] = (store, registry.crawl())
    return _REGISTRIES[key][1]


def schema_validator(schema, uri, store):
    """A Draft 7 validator for `schema`, read from `uri`: a relative `$ref` resolves against `uri`
    and the schemas in `store`. One validator per schema and store, so a reference is resolved once,
    not once per file or vector (OPS_S00_06). Replaces jsonschema's deprecated RefResolver."""
    key = (id(store), uri, id(schema))
    if key not in _VALIDATORS:
        rooted = schema if "$id" in schema else {**schema, "$id": uri}
        _VALIDATORS[key] = (store, schema, Draft7Validator(rooted, registry=schema_registry(store)))
    return _VALIDATORS[key][2]


def first_schema_error(validator, instance):
    """The error jsonschema.validate would raise (its best match), or None."""
    return best_match(validator.iter_errors(instance))


def collect_data_files():
    for dirpath, dirnames, filenames in os.walk(DATA_DIR):
        # Skip bases/ directories (they are resolved via base+override merging,
        # not validated as standalone data files)
        dirnames[:] = [d for d in dirnames if d != "bases"]
        for f in filenames:
            if f.endswith(".json"):
                yield Path(dirpath) / f


# Collections whose keys repeat across files on purpose: an equipment key is unique within its
# category (core:weapon/<key>, core:armor/<key>), so its files are not one keyspace (DE_S02_08).
KEYED_PER_FILE = frozenset({"equipment"})


def _wrapper_or_none(path):
    try:
        return json.loads(path.read_text())
    except ValueError:
        return None


def check_collection_files(data_dir=DATA_DIR):
    """Gate 10 (docs/core/integrity.md): the files of one collection share one keyspace.

    A directory's collection is the array named like the directory; a file of the directory
    counts when it is an object holding that array as a list. Two or more such files are merged
    (collection.merge_collection); each problem is returned as a string (DE_S02_08)."""
    problems = []
    for directory in sorted(Path(data_dir).iterdir()):
        if not directory.is_dir() or directory.name.startswith(".") or directory.name in KEYED_PER_FILE:
            continue
        files = []
        for path in collection.collection_files(directory):
            relative = path.relative_to(directory)
            name = relative.as_posix()
            wrapper = _wrapper_or_none(path)
            if isinstance(wrapper, dict) and isinstance(wrapper.get(directory.name), list):
                rows = wrapper[directory.name]
                if len(relative.parts) > 1:
                    if len(rows) != 1:
                        problems.append(
                            f"{directory.name}: {name} holds {len(rows)} rows, and a file in a folder holds one"
                        )
                    elif isinstance(rows[0], dict) and "key" in rows[0] and rows[0]["key"] != path.stem:
                        key = rows[0]["key"]
                        problems.append(f"{directory.name}: {name} holds the key {key}, so it is named {key}.json")
                files.append((name, wrapper))
        if len(files) < 2:
            continue
        try:
            collection.merge_collection(files, directory.name)
        except collection.CollectionError as error:
            problems.append(str(error))
    return problems


def collect_module_data_files():
    """Yield (file_path, module_dir) for each data file declared in a module manifest."""
    if not MODULES_DIR.exists():
        return
    for entry in sorted(MODULES_DIR.iterdir()):
        if not entry.is_dir() or entry.name.startswith("."):
            continue
        manifest_path = entry / "manifest.json"
        if not manifest_path.exists():
            continue
        try:
            manifest = json.loads(manifest_path.read_text())
        except (json.JSONDecodeError, OSError):
            continue
        for rel in manifest.get("data", []):
            fp = (entry / rel).resolve()
            if fp.exists():
                yield fp, entry


def _equipment_category_for_file(fp):
    """Return the core:<category> prefix for an equipment data file, if known."""
    return EQUIPMENT_FILE_CATEGORIES.get(fp.name)


def _iter_equipment_entries(data_files, module_data_files=None, rel_base=ROOT):
    """Yield (rel_path, category, item) for each equipment entry."""
    file_paths = list(data_files)
    if module_data_files:
        file_paths.extend(fp for fp, _ in module_data_files)

    for fp in file_paths:
        try:
            data = json.loads(fp.read_text())
        except (json.JSONDecodeError, OSError):
            continue
        equipment = equipment_rows(fp, equipment=data.get("equipment"))
        if not isinstance(equipment, list):
            continue
        rel = fp.relative_to(rel_base)
        category = _equipment_category_for_file(fp)
        for item in equipment:
            if isinstance(item, dict):
                yield rel, category, item


def build_equipment_index(data_files, module_data_files=None, rel_base=ROOT):
    """Build lookup sets for equipment referential integrity checks."""
    return {
        "namespaced_keys": _collect_equipment_namespaced_keys(
            data_files, module_data_files, rel_base
        ),
        "bare_keys": _collect_equipment_bare_keys(
            data_files, module_data_files, rel_base
        ),
    }


def build_namespaced_ref_index(data_files, module_data_files=None):
    """Build a set of valid namespaced cross-references across all data files.

    Indexes core:category/key refs only. Module-style refs are accepted at
    validation time without being pre-indexed.
    """
    refs = set()
    for fp in data_files:
        try:
            data = json.loads(fp.read_text())
        except (json.JSONDecodeError, OSError):
            continue
        for k, v in data.items():
            if k.startswith("$") or not isinstance(v, list):
                continue
            cat = COLLECTION_CATEGORIES.get(k)
            if not cat:
                continue
            for item in v:
                if isinstance(item, dict):
                    key = item.get("key")
                    if isinstance(key, str):
                        refs.add(f"core:{cat}/{key}")
    if module_data_files:
        for fp, _ in module_data_files:
            try:
                data = json.loads(fp.read_text())
            except (json.JSONDecodeError, OSError):
                continue
            for k, v in data.items():
                if k.startswith("$") or not isinstance(v, list):
                    continue
                cat = COLLECTION_CATEGORIES.get(k)
                if not cat:
                    continue
                for item in v:
                    if isinstance(item, dict):
                        key = item.get("key")
                        if isinstance(key, str):
                            refs.add(f"core:{cat}/{key}")
    return refs


def build_bare_key_index(data_files, module_data_files=None):
    """Build a dict mapping collection name -> set of bare keys for crafting validation.

    Indexes bare keys for materials, gems, ingredients, and crafted_items
    so recipe/crafted_item cross-references can be validated.
    """
    index = {}
    for fp in data_files:
        try:
            data = json.loads(fp.read_text())
        except (json.JSONDecodeError, OSError):
            continue
        for k, v in data.items():
            if k.startswith("$") or not isinstance(v, list):
                continue
            if k not in COLLECTION_CATEGORIES:
                continue
            keys = set()
            for item in v:
                if isinstance(item, dict):
                    key = item.get("key")
                    if isinstance(key, str):
                        keys.add(key)
            if keys:
                index.setdefault(k, set()).update(keys)
    if module_data_files:
        for fp, _ in module_data_files:
            try:
                data = json.loads(fp.read_text())
            except (json.JSONDecodeError, OSError):
                continue
            for k, v in data.items():
                if k.startswith("$") or not isinstance(v, list):
                    continue
                if k not in COLLECTION_CATEGORIES:
                    continue
                keys = set()
                for item in v:
                    if isinstance(item, dict):
                        key = item.get("key")
                        if isinstance(key, str):
                            keys.add(key)
                if keys:
                    index.setdefault(k, set()).update(keys)
    return index


def resolve_namespaced_ref(ref, namespaced_ref_index):
    """Check if a namespaced string ref exists in the index.

    Only accepts core:category/key and module: prefixed refs.
    Bare keys are rejected. Returns False for non-strings and unresolvable refs.
    """
    if not isinstance(ref, str):
        return False
    if ref.startswith("module:"):
        return True
    if not ref.startswith("core:"):
        return False
    return ref in namespaced_ref_index


def _collect_equipment_namespaced_keys(
    data_files, module_data_files=None, rel_base=ROOT
):
    keys = set()
    for _rel, category, item in _iter_equipment_entries(
        data_files, module_data_files, rel_base
    ):
        key = item.get("key")
        if category and isinstance(key, str):
            keys.add(f"core:{category}/{key}")
    return keys


def _collect_equipment_bare_keys(data_files, module_data_files=None, rel_base=ROOT):
    keys = set()
    for _rel, _category, item in _iter_equipment_entries(
        data_files, module_data_files, rel_base
    ):
        key = item.get("key")
        if isinstance(key, str):
            keys.add(key)
    return keys


def equipment_ref_valid(ref, id_index, equipment_index):
    """Return True if a namespaced equipment reference resolves.
    Only accepts core:category/key and module: prefixed refs. Bare keys rejected.
    """
    if isinstance(ref, str):
        if ref.startswith("core:"):
            return ref in equipment_index["namespaced_keys"]
        if ref.startswith("module:"):
            return True
    return False


def check_equipment_uniqueness(data_files, module_data_files=None, rel_base=ROOT):
    """Ensure equipment ids and keys are unique across split equipment files."""
    seen_ids = {}  # id -> source
    seen_keys = {}  # key -> source
    errors = []

    for rel, _category, item in _iter_equipment_entries(
        data_files, module_data_files, rel_base
    ):
        key = item.get("key", "?")
        source = f"{rel}:{key}"

        eid = item.get("id")
        if isinstance(eid, int):
            if eid in seen_ids:
                errors.append(
                    f"DUPLICATE equipment id {eid}: {seen_ids[eid]} vs {source}"
                )
            else:
                seen_ids[eid] = source

        if isinstance(key, str):
            if key in seen_keys:
                errors.append(
                    f"DUPLICATE equipment key '{key}': {seen_keys[key]} vs {source}"
                )
            else:
                seen_keys[key] = source

    return errors


DAMAGE_TYPE_ALIASES = {
    "cold": "frost",
    "lightning": "shock",
}


def load_canonical_damage_types(data_dir=DATA_DIR):
    """Return the damage-type keys from the combat registry. One vocabulary."""
    path = data_dir / "combat" / "damage_types.json"
    data = json.loads(path.read_text())
    keys = set()
    for item in data.get("damage_types", []):
        if isinstance(item, dict) and isinstance(item.get("key"), str):
            keys.add(item["key"])
    return keys


def _damage_type_error(found, source, canonical):
    alias = DAMAGE_TYPE_ALIASES.get(found)
    if alias:
        return (
            f"damage type '{found}' in {source} is not canonical; use '{alias}'"
        )
    return (
        f"damage type '{found}' in {source} is not in damage_types.json "
        f"(known: {', '.join(sorted(canonical))})"
    )


def check_damage_type_vocabulary(data_files, canonical, rel_base=ROOT):
    """Reject weapon damage types and armor resistance keys outside the registry.

    cold/lightning are aliases, not keys. Bases are included because validate.py
    does not schema-check bases/ on its own.
    """
    errors = []
    if not canonical:
        return ["damage_types.json has no keys; cannot check vocabulary"]

    def consider(found, source):
        if not isinstance(found, str) or found in canonical:
            return
        errors.append(_damage_type_error(found, source, canonical))

    for rel, _category, item in _iter_equipment_entries(data_files, rel_base=rel_base):
        key = item.get("key", "?")
        weapon = (item.get("overrides") or {}).get("weapon") or item.get("weapon") or {}
        damage = weapon.get("damage") or {}
        consider(damage.get("type"), f"{rel}:{key}")
        armor = (item.get("overrides") or {}).get("armor") or item.get("armor") or {}
        resistances = armor.get("resistances") or {}
        if isinstance(resistances, dict):
            for tag in resistances:
                consider(tag, f"{rel}:{key} resistances")

    bases = rel_base / "data" / "equipment" / "bases"
    if bases.exists():
        for fp in sorted(bases.rglob("*.json")):
            try:
                item = json.loads(fp.read_text())
            except (json.JSONDecodeError, OSError):
                continue
            if not isinstance(item, dict):
                continue
            rel = fp.relative_to(rel_base)
            key = item.get("key", fp.stem)
            weapon = item.get("weapon") or {}
            consider((weapon.get("damage") or {}).get("type"), f"{rel}:{key}")
            resistances = (item.get("armor") or {}).get("resistances") or {}
            if isinstance(resistances, dict):
                for tag in resistances:
                    consider(tag, f"{rel}:{key} resistances")
    return errors


NAMESPACED_REF = re.compile(r"^core:[a-z_]+/[a-z0-9_]+$")


def _walk_strings(node):
    if isinstance(node, str):
        yield node
    elif isinstance(node, dict):
        for value in node.values():
            yield from _walk_strings(value)
    elif isinstance(node, list):
        for value in node:
            yield from _walk_strings(value)


def _all_files(data_files, module_data_files=None):
    files = list(data_files)
    if module_data_files:
        files.extend(fp for fp, _ in module_data_files)
    return files


def _load_json_file(fp):
    try:
        return json.loads(fp.read_text())
    except (json.JSONDecodeError, OSError):
        return None


def _rel(fp, rel_base):
    try:
        return fp.relative_to(rel_base).as_posix()
    except ValueError:
        return fp.name


def _base_directories():
    """Each directory of base templates and the category that names its files."""
    return {
        MONSTERS_BASES_DIR: "creature_type",
        DATA_DIR / "equipment" / "bases" / "weapons": "weapon_base",
        DATA_DIR / "equipment" / "bases" / "armor": "armor_base",
        DATA_DIR / "equipment" / "bases" / "accessories": "accessory_base",
    }


def build_base_refs():
    """Every composition base as a reference (docs/core/keys.md): a base file is a row."""
    return {
        f"core:{category}/{path.stem}"
        for directory, category in _base_directories().items()
        if directory.exists()
        for path in directory.glob("*.json")
    }


def _base_files():
    return [path for directory in _base_directories() if directory.exists() for path in sorted(directory.glob("*.json"))]


def check_all_references(data_files, module_data_files=None, rel_base=ROOT):
    """Gate 1 (docs/core/integrity.md): every core:<category>/<key> string in any data or module
    file names an entry that exists. Walks every string, so no field escapes the check."""
    known = build_namespaced_ref_index(data_files, module_data_files)
    known |= build_equipment_index(data_files, module_data_files, rel_base=rel_base)["namespaced_keys"]
    # The base templates are the shipped ones, so a check of another tree leaves them out.
    base_files = _base_files() if rel_base == ROOT else []
    if base_files:
        known |= build_base_refs()
    errors = []
    for fp in [*_all_files(data_files, module_data_files), *base_files]:
        data = _load_json_file(fp)
        if data is None:
            continue
        missing = sorted({s for s in _walk_strings(data) if NAMESPACED_REF.match(s) and s not in known})
        for ref in missing:
            errors.append(f"{_rel(fp, rel_base)}: reference {ref} does not resolve")
    return errors


def _is_effect_registry(data):
    entries = data.get("effects") if isinstance(data, dict) else None
    return (
        isinstance(entries, list)
        and bool(entries)
        and all(isinstance(e, dict) and "channels" in e and "key" in e for e in entries)
    )


def check_effect_parameters(data_files, module_data_files=None):
    """Gate 2 (docs/core/integrity.md): where an effect names a parameter_category, every use of
    that effect has a parameter that references that category."""
    wanted = {}
    files = list(_all_files(data_files, module_data_files))
    loaded = [(fp, _load_json_file(fp)) for fp in files]
    for _, data in loaded:
        if data is not None and _is_effect_registry(data):
            for row in data["effects"]:
                if row.get("parameter_category"):
                    wanted[f"core:effect/{row['key']}"] = row["parameter_category"]
    errors = []

    def walk(node, fp):
        if isinstance(node, dict):
            category = wanted.get(node.get("effect"))
            if category and "parameter" in node:
                value = node["parameter"]
                core = isinstance(value, str) and value.startswith(f"core:{category}/")
                module = isinstance(value, str) and re.match(rf"^module:[a-z0-9_]+/{category}/", value)
                if not core and not module:
                    errors.append(f"{fp}: {node['effect']} needs a {category} reference, got {value!r}")
            for child in node.values():
                walk(child, fp)
        elif isinstance(node, list):
            for child in node:
                walk(child, fp)

    for fp, data in loaded:
        if data is not None:
            walk(data, fp)
    return errors


def check_skill_groups(data_files):
    """The grouped sheet (docs/core/progression.md#the-grouped-sheet-variant): every core skill is a
    member of exactly one core skill group."""
    skills, membership, errors = set(), {}, []
    for fp in data_files:
        data = _load_json_file(fp)
        if not isinstance(data, dict):
            continue
        for row in data.get("skills", []) if isinstance(data.get("skills"), list) else []:
            if isinstance(row, dict) and "key" in row:
                skills.add(row["key"])
        for group in data.get("skill_groups", []) or []:
            for ref in group.get("skills", []):
                key = ref.rsplit("/", 1)[-1]
                if key in membership:
                    errors.append(f"skill {key} is in skill groups {membership[key]} and {group['key']}")
                membership.setdefault(key, group["key"])
    if membership:
        for key in sorted(skills - set(membership)):
            errors.append(f"skill {key} is in no skill group")
    return errors


def check_effect_usage(data_files, module_data_files=None):
    """Gate 3 (docs/core/integrity.md): every core registry effect is referenced from a file outside the
    registry, or is marked reserved; a reserved effect must not be referenced."""
    registry = []
    referenced = set()
    core_files = {fp for fp in data_files}
    for fp in _all_files(data_files, module_data_files):
        data = _load_json_file(fp)
        if data is None:
            continue
        if _is_effect_registry(data):
            if fp in core_files:  # a module's own effects are its author's business
                registry.extend(data["effects"])
        else:
            referenced.update(s for s in _walk_strings(data) if NAMESPACED_REF.match(s))
            # A summon block stands in for the summon effect, and is priced as it (M3-25).
            if any(isinstance(row, dict) and "summon" in row for row in data.get("spells", []) or []):
                referenced.add("core:effect/summon")
    errors = []
    for effect in registry:
        ref = f"core:effect/{effect['key']}"
        if effect.get("reserved") and ref in referenced:
            errors.append(f"effect {effect['key']} is marked reserved but is referenced; remove the flag")
        elif not effect.get("reserved") and ref not in referenced:
            errors.append(f"effect {effect['key']} is referenced nowhere; use it or mark it reserved")
    return errors


# Gate 4 (docs/core/integrity.md, docs/core/modifier.md#target): where a modifier target's row may
# live, keyed by collection. A table's rows are keyed by "key", the abilities by "id".
MODIFIER_TARGET_TABLES = {
    "abilities": ("id", "number"),
    "skills": ("key", "number"),
    "derived": ("key", "number"),
    "actions": ("key", "number"),
    "conditions": ("key", "flag"),
    "damage_types": ("key", "damage_type"),
}
MODIFIER_OPERATIONS = {"add": "number", "multiply": "number", "set": "number", "grant": "flag", "resist": "damage_type"}
def modifier_operation(node):
    """A modifier's operation (docs/core/modifier.md)."""
    return node.get("operation")


def collect_vector_files():
    """The golden vectors: ruleset/tests/vectors/ and each module's tests/."""
    files = sorted((ROOT / "tests" / "vectors").glob("*.json"))
    if MODULES_DIR.exists():
        files.extend(sorted(MODULES_DIR.glob("*/tests/*.json")))
    return files


def _walk_modifiers(node):
    """Yield every modifier: an object with a known operation and a string target."""
    if isinstance(node, dict):
        if modifier_operation(node) in MODIFIER_OPERATIONS and isinstance(node.get("target"), str):
            yield node
        for value in node.values():
            yield from _walk_modifiers(value)
    elif isinstance(node, list):
        for value in node:
            yield from _walk_modifiers(value)


def check_modifier_targets(data_files, module_data_files=None, vector_files=()):
    """Gate 4: every modifier target names one row of the kind its op needs; every modifier_targets
    row is named by a modifier, repeats no other table, and is pending exactly when no vector uses it."""
    errors = []
    loaded = [(fp, _load_json_file(fp)) for fp in _all_files(data_files, module_data_files)]
    meanings = {}  # key -> [(kind, where)]
    target_rows = []  # (row, where)
    for fp, data in loaded:
        if not isinstance(data, dict):
            continue
        for collection, (identity, kind) in MODIFIER_TARGET_TABLES.items():
            for row in data.get(collection) or []:
                if isinstance(row, dict) and isinstance(row.get(identity), str):
                    meanings.setdefault(row[identity], []).append((kind, collection))
        for row in data.get("modifier_targets") or []:
            if isinstance(row, dict) and isinstance(row.get("key"), str):
                target_rows.append((row, _rel(fp, ROOT)))

    rows_by_key = {}
    for row, where in target_rows:
        key = row["key"]
        if key in meanings:
            tables = ", ".join(sorted({collection for _, collection in meanings[key]}))
            errors.append(f"{where}: modifier target {key} repeats a key of {tables}; a modifier names that row")
        elif key in rows_by_key:
            errors.append(f"{where}: modifier target {key} is defined twice")
        else:
            rows_by_key[key] = row
    for key, row in rows_by_key.items():
        meanings.setdefault(key, []).append((row.get("kind"), "modifier_targets"))

    named = set()
    for fp, data in loaded:
        if data is None:
            continue
        for mod in _walk_modifiers(data):
            target, op = mod["target"], modifier_operation(mod)
            named.add(target)
            if target not in meanings:
                errors.append(f"{_rel(fp, ROOT)}: modifier target {target} names no row")
                continue
            fitting = sorted({collection for kind, collection in meanings[target] if kind == MODIFIER_OPERATIONS[op]})
            if not fitting:
                kinds = ", ".join(sorted({kind for kind, _ in meanings[target]}))
                errors.append(f"{_rel(fp, ROOT)}: {op} on {target} needs a {MODIFIER_OPERATIONS[op]}, but {target} is a {kinds}")
            elif len(fitting) > 1:
                errors.append(f"{_rel(fp, ROOT)}: {op} on {target} is ambiguous: it is a key of {', '.join(fitting)}")

    in_vectors = set()
    for fp in vector_files:
        data = _load_json_file(fp)
        if data is not None:
            in_vectors.update(mod["target"] for mod in _walk_modifiers(data))
    for key, row in rows_by_key.items():
        if key not in named:
            errors.append(f"modifier target {key} is named by no modifier; use it or remove the row")
        if row.get("pending") and key in in_vectors:
            errors.append(f"modifier target {key} is pending but a golden vector uses it; remove the flag")
        elif not row.get("pending") and key not in in_vectors:
            errors.append(f"modifier target {key} is used by no golden vector; mark it pending")
    return errors


def collect_all_data_files():
    """Every data file the normal forms cover (gate 7): all of ruleset/data/, bases included, and
    every module's declared data files. Golden vectors are inputs and are left out."""
    files = sorted(DATA_DIR.rglob("*.json"))
    files.extend(fp for fp, _ in collect_module_data_files())
    return files


def _json_type(value):
    if value is None:
        return None
    if isinstance(value, bool):
        return "boolean"
    if isinstance(value, (int, float)):
        return "number"
    return {str: "string", list: "array", dict: "object"}[type(value)]


def check_one_type_per_field(files):
    """Gate 7 (docs/core/integrity.md, first normal form): a field path, read from the collection
    (`features[].prerequisite.skills[].any_of`), holds one JSON type across every row of every file.
    A null is no type; an integer and a float are both a number."""
    seen = {}  # path -> {type: first file}

    def walk(value, path, where):
        kind = _json_type(value)
        if kind is not None and path:
            seen.setdefault(path, {}).setdefault(kind, where)
        if isinstance(value, dict):
            for key, child in value.items():
                if key != "$schema":
                    walk(child, f"{path}.{key}" if path else key, where)
        elif isinstance(value, list):
            for child in value:
                walk(child, f"{path}[]", where)

    for fp in files:
        data = _load_json_file(Path(fp))
        if data is not None:
            walk(data, "", _rel(Path(fp), ROOT))
    errors = []
    for path, kinds in sorted(seen.items()):
        if len(kinds) > 1:
            found = ", ".join(f"{kind} ({where})" for kind, where in sorted(kinds.items()))
            errors.append(f"{path} holds more than one type: {found}")
    return errors


def _rows_by_reference(data_files, module_data_files=None, rel_base=ROOT):
    """Every row a core: reference can name, keyed by the reference: the keyed collections, each
    equipment item after its base, and, for the shipped tree, each base file as a row."""
    rows = {}
    for fp in _all_files(data_files, module_data_files):
        data = _load_json_file(fp)
        if not isinstance(data, dict):
            continue
        for collection, items in data.items():
            category = COLLECTION_CATEGORIES.get(collection)
            if category and isinstance(items, list):
                for item in items:
                    if isinstance(item, dict) and isinstance(item.get("key"), str):
                        rows.setdefault(f"core:{category}/{item['key']}", item)
        category = _equipment_category_for_file(fp)
        if category and isinstance(data.get("equipment"), list):
            composed = {"equipment": copy.deepcopy(equipment_rows(fp, equipment=data["equipment"]))}
            _resolve_equipment_bases(composed, [], fp)
            for item in composed["equipment"]:
                if isinstance(item, dict) and isinstance(item.get("key"), str):
                    rows.setdefault(f"core:{category}/{item['key']}", item)
    if rel_base == ROOT:
        for directory, category in _base_directories().items():
            if directory.exists():
                for path in sorted(directory.glob("*.json")):
                    base = _load_json_file(path)
                    if isinstance(base, dict):
                        rows.setdefault(f"core:{category}/{path.stem}", base)
    return rows


def _same_value(a, b):
    """Equal values, with text compared without case and spaces, so a near copy ("Short Sword"
    next to a row labelled "Shortsword") counts as the copy it is."""
    if isinstance(a, str) and isinstance(b, str):
        return "".join(a.split()).casefold() == "".join(b.split()).casefold()
    return a == b


def check_reference_copies(data_files, module_data_files=None, rel_base=ROOT):
    """Gate 8 (docs/core/integrity.md, second normal form): an object that holds a core: reference
    holds no field with the same name and value as a field of the row it names. The named row's
    `key` is its identity, not a copy; fields about the pair (`min`, `rank`) differ by name."""
    rows = _rows_by_reference(data_files, module_data_files, rel_base)
    base_files = _base_files() if rel_base == ROOT else []
    errors = []

    def walk(node, path, where):
        if isinstance(node, dict):
            for field, value in node.items():
                target = rows.get(value) if isinstance(value, str) and NAMESPACED_REF.match(value) else None
                if target is None or target is node:
                    continue
                for other, copied in node.items():
                    if other not in (field, "key", "$schema") and other in target and _same_value(target[other], copied):
                        errors.append(f"{where}: {path or '(root)'}.{other} repeats the {other} of {value} ({field}); drop it and read the row (DE_S02_02)")
            for field, value in node.items():
                walk(value, f"{path}.{field}" if path else field, where)
        elif isinstance(node, list):
            for index, value in enumerate(node):
                walk(value, f"{path}[{index}]", where)

    for fp in [*_all_files(data_files, module_data_files), *base_files]:
        data = _load_json_file(fp)
        if data is not None:
            walk(data, "", _rel(fp, rel_base))
    return errors


DESCRIPTION_NUMBER = re.compile(r"(?<![\w.])\d+(?:\.\d+)?(?:d\d+)?(?![\w.]*\d)")
DESCRIPTION_ORDINAL = re.compile(r"\b(?:tier|rank)\s+(\d+)\b", re.IGNORECASE)


def _row_values(node, numbers, strings):
    """Every number and string a row holds outside its label and description."""
    if isinstance(node, bool):
        return
    if isinstance(node, (int, float)):
        numbers.add(round(abs(node), 6))
    elif isinstance(node, str):
        strings.add(node)
    elif isinstance(node, dict):
        for field, value in node.items():
            if field not in ("label", "description"):
                _row_values(value, numbers, strings)
    elif isinstance(node, list):
        for value in node:
            _row_values(value, numbers, strings)


def description_numbers_allowed(row):
    """The numbers a row's description may say (docs/core/integrity.md gate 9): each number the row
    holds, an add modifier's value times each rank, a multiply modifier's change as a percent
    (1.2 is 20), and the ranks themselves as tier or rank ordinals. Signs are ignored."""
    numbers, strings = set(), set()
    _row_values(row, numbers, strings)
    ranks = row.get("ranks", 1) if isinstance(row.get("ranks"), int) else 1
    for modifier in row.get("modifiers", []):
        value = modifier.get("value")
        if isinstance(value, bool) or not isinstance(value, (int, float)):
            continue
        operation = modifier.get("operation")
        if operation == "add":
            numbers |= {round(abs(value * rank), 6) for rank in range(2, ranks + 1)}
        elif operation == "multiply":
            numbers |= {round(abs(1 + (value - 1) * rank - 1) * 100, 6) for rank in range(1, ranks + 1)}
    return numbers, strings, ranks


def description_number_errors(row):
    """The numbers in a row's description that are none of its values (gate 9)."""
    text = row.get("description")
    if not isinstance(text, str):
        return []
    numbers, strings, ranks = description_numbers_allowed(row)
    ordinals = {match.start(1) for match in DESCRIPTION_ORDINAL.finditer(text) if 1 <= int(match.group(1)) <= ranks}
    wrong = []
    for match in DESCRIPTION_NUMBER.finditer(text):
        token = match.group(0)
        if "d" in token:
            if token not in strings:
                wrong.append(token)
        elif match.start() not in ordinals and round(float(token), 6) not in numbers:
            wrong.append(token)
    return wrong


# The collections gate 9 covers (DE_S02_04); the decision record lists the ones to reach next.
DESCRIPTION_NUMBER_COLLECTIONS = ("features",)


def check_description_numbers(data_files, module_data_files=None, rel_base=ROOT):
    """Gate 9 (docs/core/integrity.md, third normal form): a number in a description is one of the
    row's own values, so the prose may restate a value but cannot drift from it."""
    errors = []
    for fp in _all_files(data_files, module_data_files):
        data = _load_json_file(fp)
        if not isinstance(data, dict):
            continue
        for collection in DESCRIPTION_NUMBER_COLLECTIONS:
            for row in data.get(collection, []) if isinstance(data.get(collection), list) else []:
                if isinstance(row, dict):
                    wrong = description_number_errors(row)
                    if wrong:
                        errors.append(f"{_rel(fp, rel_base)}: {collection} '{row.get('key')}': the description says {', '.join(wrong)}, which the row does not hold (DE_S02_04)")
    return errors


def check_references(
    data,
    coll_name,
    rel_path="",
    equipment_index=None,
    namespaced_ref_index=None,
    effect_channels=None,
):
    """Return list of referential integrity error messages."""
    errors = []

    if coll_name == "races":
        # A subrace inherits its parent's fields; one equal to the parent's is a copy (M5-73).
        by_key = {r.get("key"): r for r in data.get("races", []) if isinstance(r, dict)}
        for r in data.get("races", []):
            if not isinstance(r, dict) or r.get("lineage", {}).get("role") != "subrace":
                continue
            parent = by_key.get(str(r["lineage"].get("parent_race", "")).rsplit("/", 1)[-1], {})
            for field, value in r.items():
                if field not in ("key", "label", "description", "lineage", "source") and parent.get(field) == value:
                    errors.append(f"subrace '{r.get('key')}': {field} equals its parent's; drop it (M5-73)")
        for r in data.get("races", []):
            if not isinstance(r, dict):
                continue
            lineage = r.get("lineage", {})
            if "parent_race" in lineage:
                pid = lineage["parent_race"]
                if isinstance(pid, str) and not resolve_namespaced_ref(
                    pid, namespaced_ref_index
                ):
                    errors.append(f"parent_race {pid} does not exist in races")
            for t in r.get("traits", []):
                if isinstance(t, dict):
                    tid = t.get("id")
                    if isinstance(tid, str) and not resolve_namespaced_ref(
                        tid, namespaced_ref_index
                    ):
                        errors.append(f"trait {tid} does not exist in features")

    elif coll_name == "features":
        for f in data.get("features", []):
            if not isinstance(f, dict):
                continue
            pr = f.get("prerequisite", {})
            for pid in pr.get("perks", []):
                pid = pid.get("perk") if isinstance(pid, dict) else pid  # a held perk { perk, rank }
                if isinstance(pid, str) and not resolve_namespaced_ref(
                    pid, namespaced_ref_index
                ):
                    errors.append(f"prereq perk {pid} does not exist")
            for s in pr.get("skills", []):
                if isinstance(s, dict):
                    for sid in s.get("any_of", []):
                        if isinstance(sid, str) and not resolve_namespaced_ref(
                            sid, namespaced_ref_index
                        ):
                            errors.append(f"prereq skill {sid} does not exist")
            # A bound weapon's on-hit effects (docs/modules/magic.md#bound-weapons) resolve and
            # declare the enchantment channel.
            for applied in f.get("bound_weapon_effects", []) or []:
                eid = applied.get("effect") if isinstance(applied, dict) else None
                if not isinstance(eid, str):
                    continue
                if not resolve_namespaced_ref(eid, namespaced_ref_index):
                    errors.append(f"feature '{f.get('key', '?')}': bound weapon effect {eid!r} does not resolve")
                elif not validate_effect_channel(eid, "enchantment", effect_channels):
                    declared = effect_channels.get(eid, set()) if effect_channels else set()
                    errors.append(
                        _format_channel_violation(
                            eid, CHANNEL_REQUIREMENTS["enchantment"], declared, f"feature '{f.get('key', '?')}' ({rel_path})"
                        )
                    )

    elif coll_name == "effects":
        for e in data.get("effects", []):
            if not isinstance(e, dict):
                continue
            ekey = e.get("key", "?")
            for sub in e.get("sub_effects", []) or []:
                if isinstance(sub, str) and not resolve_namespaced_ref(
                    sub, namespaced_ref_index
                ):
                    errors.append(
                        f"effect '{ekey}': sub_effect '{sub}' does not resolve"
                    )

    elif coll_name == "spells":
        for s in data.get("spells", []):
            if not isinstance(s, dict):
                continue
            for e in s.get("effects", []):
                if isinstance(e, dict):
                    eid = e.get("effect")
                    if isinstance(eid, int):
                        errors.append(
                            f"effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                        )
                    elif isinstance(eid, str) and not resolve_namespaced_ref(
                        eid, namespaced_ref_index
                    ):
                        errors.append(f"effect {eid!r} does not resolve")
            for rid in (s.get("cost", {}) or {}).get("reagents", []) or []:
                if isinstance(rid, int):
                    errors.append(
                        f"reagent {rid}: numeric refs not allowed (use core:ingredient/<key>)"
                    )
                elif isinstance(rid, str) and not resolve_namespaced_ref(
                    rid, namespaced_ref_index
                ):
                    errors.append(f"reagent {rid!r} does not resolve")
            # Validate spell effect parameter refs (when they are namespaced)
            for eff in s.get("effects", []):
                if isinstance(eff, dict):
                    param = eff.get("parameter")
                    if isinstance(param, str) and (
                        param.startswith("core:") or param.startswith("module:")
                    ):
                        eq_idx = equipment_index or {"namespaced_keys": set(), "bare_keys": set()}
                        if not resolve_namespaced_ref(param, namespaced_ref_index) and not equipment_ref_valid(
                            param, {}, eq_idx
                        ):
                            errors.append(
                                f"spell '{s.get('key', '?')}': effect parameter '{param}' does not resolve"
                            )

    elif coll_name == "backgrounds":
        for b in data.get("backgrounds", []):
            if not isinstance(b, dict):
                continue
            for sb in b.get("skill_bonuses", []) or []:
                if isinstance(sb, dict):
                    sid = sb.get("skill")
                    if isinstance(sid, int):
                        errors.append(
                            f"skill bonus {sid}: numeric refs not allowed (use core:skill/<key>)"
                        )
                    elif isinstance(sid, str) and (
                        namespaced_ref_index is None
                        or not resolve_namespaced_ref(sid, namespaced_ref_index)
                    ):
                        errors.append(f"skill bonus {sid!r} does not resolve")
            for ts in b.get("suggested_tag_skills", []) or []:
                if isinstance(ts, int):
                    errors.append(
                        f"suggested tag skill {ts}: numeric refs not allowed (use core:skill/<key>)"
                    )
                elif (
                    isinstance(ts, str)
                    and namespaced_ref_index
                    and not resolve_namespaced_ref(ts, namespaced_ref_index)
                ):
                    errors.append(f"suggested tag skill {ts!r} does not resolve")
            for ss in b.get("starting_spells", []) or []:
                if isinstance(ss, int):
                    errors.append(
                        f"starting spell {ss}: numeric refs not allowed (use core:spell/<key>)"
                    )
                elif (
                    isinstance(ss, str)
                    and namespaced_ref_index
                    and not resolve_namespaced_ref(ss, namespaced_ref_index)
                ):
                    errors.append(f"starting spell {ss!r} does not resolve")
            for se in b.get("starting_equipment", []) or []:
                if isinstance(se, dict):
                    item_ref = se.get("item")
                    eq_idx = equipment_index or {
                        "namespaced_keys": set(),
                        "bare_keys": set(),
                    }
                    if not equipment_ref_valid(item_ref, {}, eq_idx):
                        errors.append(f"starting equipment {item_ref!r} does not exist")

    elif coll_name == "monsters":
        for m in data.get("monsters", []):
            if not isinstance(m, dict):
                continue
            for a in m.get("effects", []) or []:
                if isinstance(a, dict):
                    eid = a.get("effect")
                    if isinstance(eid, int):
                        errors.append(
                            f"monster effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                        )
                    elif isinstance(eid, str) and not resolve_namespaced_ref(
                        eid, namespaced_ref_index
                    ):
                        errors.append(f"ability effect {eid!r} does not resolve")

    elif coll_name == "ingredients":
        for i in data.get("ingredients", []):
            if not isinstance(i, dict):
                continue
            ikey = i.get("key", "?")
            for eid in i.get("effects", []) or []:
                if isinstance(eid, int):
                    errors.append(
                        f"effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                    )
                elif isinstance(eid, str) and not resolve_namespaced_ref(
                    eid, namespaced_ref_index
                ):
                    errors.append(f"effect {eid!r} does not resolve")
                if isinstance(eid, str) and not validate_effect_channel(
                    eid, "ingredient", effect_channels
                ):
                    declared = (
                        effect_channels.get(eid, set()) if effect_channels else set()
                    )
                    errors.append(
                        _format_channel_violation(
                            eid,
                            CHANNEL_REQUIREMENTS["ingredient"],
                            declared,
                            f"ingredient '{ikey}' ({rel_path})",
                        )
                    )

    elif coll_name == "maneuvers":
        # A maneuver performs an action of actions/core.json; its effects declare the
        # maneuver channel (docs/core/actions.md#maneuvers).
        action_keys = {a["key"] for a in collection.collection_rows(DATA_DIR / "actions", "actions")}
        for m in data.get("maneuvers", []):
            if not isinstance(m, dict):
                continue
            mkey = m.get("key", "?")
            if m.get("modifies") not in action_keys:
                errors.append(f"maneuver '{mkey}': modifies {m.get('modifies')!r}, not an action")
            for applied in m.get("effects", []):
                eid = applied.get("effect") if isinstance(applied, dict) else None
                if isinstance(eid, str) and not validate_effect_channel(eid, "maneuver", effect_channels):
                    declared = effect_channels.get(eid, set()) if effect_channels else set()
                    errors.append(
                        _format_channel_violation(
                            eid, CHANNEL_REQUIREMENTS["maneuver"], declared, f"maneuver '{mkey}' ({rel_path})"
                        )
                    )

    elif coll_name == "conditions":
        for c in data.get("conditions", []):
            if not isinstance(c, dict):
                continue
            ckey = c.get("key", "?")
            for eid in c.get("applied_by", []) or []:
                if isinstance(eid, int):
                    errors.append(
                        f"condition '{ckey}' applied_by effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                    )
                elif isinstance(eid, str) and not resolve_namespaced_ref(
                    eid, namespaced_ref_index
                ):
                    errors.append(
                        f"condition '{ckey}' applied_by effect {eid!r} does not resolve"
                    )
            for eid in c.get("removed_by", []) or []:
                if isinstance(eid, int):
                    errors.append(
                        f"condition '{ckey}' removed_by effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                    )
                elif isinstance(eid, str) and not resolve_namespaced_ref(
                    eid, namespaced_ref_index
                ):
                    errors.append(
                        f"condition '{ckey}' removed_by effect {eid!r} does not resolve"
                    )
            # Validate stacking consistency
            stacking = c.get("stacking", False)
            max_stacks = c.get("max_stacks")
            if stacking and max_stacks is None:
                errors.append(f"condition '{ckey}' has stacking:true but no max_stacks")
            if not stacking and max_stacks is not None:
                errors.append(
                    f"condition '{ckey}' has max_stacks but stacking is not true"
                )
            # Validate that prone has empty removed_by (special case)
            if ckey == "prone" and c.get("removed_by"):
                errors.append(
                    f"condition 'prone' should have empty removed_by (stand action, not effect)"
                )
            # Validate that cure is not in prone's removed_by
            if ckey == "prone" and "core:effect/cure" in c.get("removed_by", []):
                errors.append(
                    f"condition 'prone' must not have cure (core:effect/cure) in removed_by"
                )
            # Check for duplicate effect refs in applied_by and removed_by
            ab = c.get("applied_by", [])
            if len(ab) != len(set(ab)):
                errors.append(
                    f"condition '{ckey}' has duplicate effect refs in applied_by"
                )
            rb = c.get("removed_by", [])
            if len(rb) != len(set(rb)):
                errors.append(
                    f"condition '{ckey}' has duplicate effect refs in removed_by"
                )

    elif coll_name == "equipment":
        for e in data.get("equipment", []) or []:
            if not isinstance(e, dict):
                continue
            ekey = e.get("key", "?")
            cons = e.get("consumable") or {}
            for eff in cons.get("effects", []) or []:
                if isinstance(eff, dict):
                    eid = eff.get("effect")
                    if isinstance(eid, int):
                        errors.append(
                            f"effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                        )
                    elif isinstance(eid, str) and not resolve_namespaced_ref(
                        eid, namespaced_ref_index
                    ):
                        errors.append(f"effect {eid!r} does not resolve")
            # Validate weapon skill reference (after base resolution)
            weapon = e.get("weapon") or {}
            skill = weapon.get("skill")
            if isinstance(skill, str) and not resolve_namespaced_ref(
                skill, namespaced_ref_index
            ):
                errors.append(
                    f"equipment '{ekey}': weapon skill '{skill}' does not resolve"
                )

    elif coll_name == "crafted_items":
        for ci in data.get("crafted_items", []) or []:
            if not isinstance(ci, dict):
                continue
            ckey = ci.get("key", "?")
            bk = ci.get("base_key")
            mk = ci.get("material_key")


            # Check base_key resolves as namespaced equipment ref
            if isinstance(bk, str) and not equipment_ref_valid(
                bk,
                {},
                equipment_index or {"namespaced_keys": set(), "bare_keys": set()},
            ):
                errors.append(
                    f"crafted item '{ckey}': base_key '{bk}' does not resolve to any equipment"
                )

            # Check material_key resolves as namespaced material ref
            if isinstance(mk, str) and not resolve_namespaced_ref(
                mk, namespaced_ref_index
            ):
                errors.append(
                    f"crafted item '{ckey}': material_key '{mk}' does not resolve to any material"
                )

            # Any material may be crafted onto any base (a granite bow is fine);
            # default_materials only names what a base is found or sold in.
            gj = ci.get("engraving_jewel")
            if isinstance(gj, dict):
                gk = gj.get("gem_key")
                if isinstance(gk, str) and not resolve_namespaced_ref(
                    gk, namespaced_ref_index
                ):
                    errors.append(
                        f"crafted item '{ckey}': engraving gem_key '{gk}' does not resolve to any gem"
                    )
            for ench in ci.get("enchantments", []) or []:
                if isinstance(ench, dict):
                    eid = ench.get("effect")
                    if isinstance(eid, int):
                        errors.append(
                            f"crafted item '{ckey}' enchantment effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                        )
                    elif isinstance(eid, str) and not resolve_namespaced_ref(
                        eid, namespaced_ref_index
                    ):
                        errors.append(
                            f"crafted item '{ckey}' enchantment effect {eid!r} does not resolve"
                        )
                    if isinstance(eid, str) and not validate_effect_channel(
                        eid, "enchantment", effect_channels
                    ):
                        declared = (
                            effect_channels.get(eid, set())
                            if effect_channels
                            else set()
                        )
                        errors.append(
                            _format_channel_violation(
                                eid,
                                CHANNEL_REQUIREMENTS["enchantment"],
                                declared,
                                f"enchantment on crafted item '{ckey}' ({rel_path})",
                            )
                        )
            for coat in ci.get("coatings", []) or []:
                if isinstance(coat, dict):
                    eid = coat.get("effect")
                    if isinstance(eid, int):
                        errors.append(
                            f"crafted item '{ckey}' coating effect {eid}: numeric refs not allowed (use core:effect/<key>)"
                        )
                    elif isinstance(eid, str) and not resolve_namespaced_ref(
                        eid, namespaced_ref_index
                    ):
                        errors.append(
                            f"crafted item '{ckey}' coating effect {eid!r} does not resolve"
                        )

    elif coll_name == "recipes":
        eq = equipment_index or {"namespaced_keys": set(), "bare_keys": set()}
        for r in data.get("recipes", []) or []:
            if not isinstance(r, dict):
                continue
            rkey = r.get("key", "?")
            for inp in r.get("inputs", []) or []:
                if not isinstance(inp, dict):
                    continue
                itype = inp.get("type")
                ikey = inp.get("key")
                if not isinstance(ikey, str):
                    continue
                if itype == "base_item":
                    if not equipment_ref_valid(ikey, {}, eq):
                        errors.append(
                            f"recipe '{rkey}': input base_item '{ikey}' does not resolve to any equipment"
                        )
                elif itype == "material":
                    if not resolve_namespaced_ref(ikey, namespaced_ref_index):
                        errors.append(
                            f"recipe '{rkey}': input material '{ikey}' does not resolve to any material"
                        )
                elif itype == "gem":
                    if not resolve_namespaced_ref(ikey, namespaced_ref_index):
                        errors.append(
                            f"recipe '{rkey}': input gem '{ikey}' does not resolve to any gem"
                        )
                elif itype == "ingredient":
                    if not resolve_namespaced_ref(ikey, namespaced_ref_index):
                        errors.append(
                            f"recipe '{rkey}': input ingredient '{ikey}' does not resolve to any ingredient"
                        )
                elif itype == "reagent":
                    if not resolve_namespaced_ref(ikey, namespaced_ref_index):
                        errors.append(
                            f"recipe '{rkey}': input reagent '{ikey}' does not resolve to any crafted item"
                        )
            output = r.get("output", {})
            if isinstance(output, dict):
                okey = output.get("crafted_item_key")
                if isinstance(okey, str) and not resolve_namespaced_ref(
                    okey, namespaced_ref_index
                ):
                    errors.append(
                        f"recipe '{rkey}': output crafted_item_key '{okey}' does not resolve to any crafted item"
                    )
            # Validate recipe skill reference
            skill = r.get("skill")
            if isinstance(skill, str) and not resolve_namespaced_ref(
                skill, namespaced_ref_index
            ):
                errors.append(f"recipe '{rkey}': skill '{skill}' does not resolve")

    return errors


def _base_cache():
    """Lazy-load and cache monster base templates.
    Returns dict mapping base key -> merged base data dict.
    """
    cache = {}
    if not MONSTERS_BASES_DIR.exists():
        return cache
    for f in sorted(MONSTERS_BASES_DIR.glob("*.json")):
        try:
            base_key = f.stem
            cache[base_key] = json.loads(f.read_text())
        except (json.JSONDecodeError, OSError):
            pass
    return cache


_BASE_CACHE = None


def _apply_growth(base, level):
    """Compute expected attribute values for a monster at a given level using
    the base template's growth rules.

    Growth is defined per ability as a per_level rate. The formula:
      attr = round(base_attr + per_level * (level - base_level)), at least 1 and with no maximum
      (docs/modules/monsters.md#attribute-growth--level-scaling)

    Returns a dict of ability -> int, or None if base has no growth section.
    """
    growth = base.get("growth")
    if not growth:
        return None
    attr_growth = growth.get("attributes", {})
    if not attr_growth:
        return None
    base_level = base.get("level", 1)
    base_attrs = base.get("attributes", {})
    delta = level - base_level
    computed = {}
    for ability in attr_growth:
        base_val = base_attrs.get(ability, 1)
        per = attr_growth[ability].get("per_level", 0)
        computed[ability] = max(1, round(base_val + per * delta))
    return computed


def _merge_field(base_val, override_val):
    """Merge a single field from override into base (docs/core/overrides.md#how-an-override-merges).

    An object merges field by field into the base's object, each field by this same rule, so
    an override names only the sub-fields that differ (M5-73). A dict with an `$extend` key
    appends its array to the base array; one with a `$replace` key replaces the base's value
    whole, for an object that drops some of the base's fields. Any other value replaces the base's (or is added if
    the base lacks the field).
    """
    if isinstance(override_val, dict) and "$extend" in override_val:
        items = override_val["$extend"]
        if isinstance(base_val, list) and isinstance(items, list):
            return base_val + items
        if isinstance(items, list):
            return list(items)
        return base_val
    if isinstance(override_val, dict) and "$replace" in override_val:
        return override_val["$replace"]
    if isinstance(override_val, dict) and isinstance(base_val, dict):
        merged = dict(base_val)
        for field, value in override_val.items():
            merged[field] = _merge_field(base_val.get(field), value)
        return merged
    return override_val


MONSTER_REF_PREFIX = "core:monster/"
CREATURE_TYPE_REF_PREFIX = "core:creature_type/"
MONSTER_TEMPLATES_FILE = DATA_DIR / "monsters" / "templates.json"
_MONSTER_TEMPLATES = None
# The order the slots apply in, whatever order a row lists its templates (docs/modules/monsters.md#templates).
TEMPLATE_SLOTS = ("element", "power", "nature", "minion")
# The damage effects an element template turns into its own element.
ELEMENT_DAMAGE_EFFECTS = {f"core:effect/damage_{kind}" for kind in ("fire", "frost", "shock", "acid", "poison")}


def _monster_templates():
    """Monster templates by key (monsters/templates.json), loaded once."""
    global _MONSTER_TEMPLATES
    if _MONSTER_TEMPLATES is None:
        _MONSTER_TEMPLATES = {}
        if MONSTER_TEMPLATES_FILE.exists():
            for template in json.loads(MONSTER_TEMPLATES_FILE.read_text()).get("monster_templates", []):
                _MONSTER_TEMPLATES[template["key"]] = template
    return _MONSTER_TEMPLATES


def _grow_damage(merged, step):
    """Add a damage growth step to every attack's bonus and every damage_* ability's magnitude."""
    if not step:
        return
    attacks = []
    for attack in merged.get("attacks", []) or []:
        attack = json.loads(json.dumps(attack))
        damage = attack.setdefault("damage", {})
        damage["bonus"] = damage.get("bonus", 0) + step
        attacks.append(attack)
    if attacks:
        merged["attacks"] = attacks
    effects = []
    for effect in merged.get("effects", []) or []:
        effect = dict(effect)
        if str(effect.get("effect", "")).rsplit("/", 1)[-1].startswith("damage_") and "magnitude" in effect:
            effect["magnitude"] += step
        effects.append(effect)
    if effects:
        merged["effects"] = effects


def override_copies(inherited, override, path=""):
    """The paths in an override whose value equals what the row inherits, so removing them
    changes nothing: a copy of a fact about the base (M5-73, docs/core/integrity.md#normal-forms).
    An object is searched field by field; `$extend` is never a copy, and `$replace` is one only
    when it replaces the base's value with that same value."""
    if isinstance(override, dict) and "$extend" in override:
        return []
    if isinstance(override, dict) and "$replace" in override:
        return [path] if override["$replace"] == inherited else []
    if isinstance(override, dict) and isinstance(inherited, dict):
        found = []
        for field, value in override.items():
            if field in inherited:
                found += override_copies(inherited[field], value, f"{path}.{field}" if path else field)
        return found
    return [path] if override == inherited else []


def compose_row(base, overrides, layers=(), entry=None, copies=None):
    """One row from a base, layers, and overrides (docs/core/composition.md). With `copies`, a
    list, the override paths that equal what the row inherits are appended to it."""
    merged = json.loads(json.dumps(base))
    for apply_layer in layers:
        apply_layer(merged)
    if copies is not None:
        copies += override_copies(merged, overrides)
    for field, value in overrides.items():
        merged[field] = _merge_field(merged.get(field), value)
    if entry is not None:
        merged.pop("id", None)
        if entry.get("id") is not None:
            merged["id"] = entry["id"]
        merged["key"] = entry.get("key")
        if entry.get("source"):
            merged["source"] = entry["source"]
    return merged


SPELL_REF_PREFIX = "core:spell/"
SPELL_IDENTITY = ("label", "description", "source")  # key comes from compose_row


def resolve_spell_bases(data, errors):
    """Mutate data in place: a spell with `base` and `overrides` becomes its flat row
    (docs/core/composition.md#a-spell-built-on-a-spell). An object field of the overrides merges
    per field into the base's; the row keeps its own key, label, description, and source. One
    level: a base may not itself name a base."""
    spells = data.get("spells")
    if not isinstance(spells, list):
        return
    rows = {row.get("key"): row for row in spells if isinstance(row, dict)}
    for index, entry in enumerate(spells):
        if not isinstance(entry, dict) or "base" not in entry:
            continue
        key, base_ref = entry.get("key"), entry["base"]
        base = rows.get(base_ref.removeprefix(SPELL_REF_PREFIX)) if base_ref.startswith(SPELL_REF_PREFIX) else None
        if base is None:
            errors.append(f"spell '{key}': base spell '{base_ref}' does not exist")
            continue
        if "base" in base:
            errors.append(f"spell '{key}': base spell '{base_ref}' names a base itself; a spell composes one level")
            continue
        overrides = {}
        for field, value in (entry.get("overrides") or {}).items():
            if isinstance(value, dict) and isinstance(base.get(field), dict):
                value = {**base[field], **value}
            overrides[field] = value
        merged = compose_row(base, overrides, entry=entry)
        for field in SPELL_IDENTITY:
            merged.pop(field, None)
            if field in entry:
                merged[field] = entry[field]
        spells[index] = merged


def load_spells(path):
    """spells/core.json (or a module's spell file, or a spells directory) with its spell bases
    resolved. The core file of the data's spells directory reads every file of that directory."""
    path = Path(path)
    if path.is_dir():
        data = {"spells": collection.collection_rows(path, "spells")}
    else:
        data = json.loads(path.read_text())
        if path.name == "core.json" and path.parent.parent == DATA_DIR:
            data["spells"] = collection.collection_rows(path.parent, "spells")
    errors = []
    resolve_spell_bases(data, errors)
    if errors:
        raise ValueError(f"{path}: {errors}")
    return data


def _apply_monster_template(merged, template):
    """Apply one template (docs/modules/monsters.md#templates) to a merged entry in place."""
    if "phase" in template:
        merged["phase"] = template["phase"]
    attacks = []
    for attack in merged.get("attacks", []) or []:
        attack = json.loads(json.dumps(attack))
        if "damage_type" in template and "type" not in attack.get("damage", {}):
            attack.setdefault("damage", {})["type"] = template["damage_type"]
        if "phase" in template:
            attack["phase"] = template["phase"]
        attacks.append(attack)
    if attacks:
        merged["attacks"] = attacks
    if "damage_type" in template:
        element = f"core:effect/damage_{template['damage_type']}"
        effects = []
        for effect in merged.get("effects", []) or []:
            if effect.get("effect") in ELEMENT_DAMAGE_EFFECTS:
                effect = {**effect, "effect": element}
            effects.append(effect)
        if effects:
            merged["effects"] = effects
    if template.get("attributes"):
        attributes = dict(merged.get("attributes") or {})
        for ability, add in template["attributes"].items():
            attributes[ability] = max(1, attributes.get(ability, 0) + add)
        merged["attributes"] = attributes
    if "role" in template:
        # The role sets the HP multiplier the sheet applies (DE_S02_03); HP is never stored.
        merged["role"] = template["role"]
    if template.get("resist"):
        resist = dict(merged.get("resist") or {})
        for kind, amount in template["resist"].items():
            resist[kind] = resist.get(kind, 0) + amount
        merged["resist"] = resist
    if template.get("spells"):
        spells = list(merged.get("spells") or [])
        merged["spells"] = spells + [spell for spell in template["spells"] if spell not in spells]
    if template.get("loot"):
        merged["loot"] = list(merged.get("loot") or []) + template["loot"]
    if template.get("maneuvers"):
        maneuvers = list(merged.get("maneuvers") or [])
        merged["maneuvers"] = maneuvers + [ref for ref in template["maneuvers"] if ref not in maneuvers]
    if template.get("perks"):
        # A template's perk adds to the monster's; when both name one, the higher rank is kept (M3-15).
        perks = [dict(held) for held in merged.get("perks") or []]
        for held in template["perks"]:
            same = next((mine for mine in perks if mine["perk"] == held["perk"]), None)
            if same is None:
                perks.append(dict(held))
            elif held.get("rank", 1) > same.get("rank", 1):
                same["rank"] = held["rank"]
        merged["perks"] = perks
    tags = list(merged.get("tags") or [])
    tags += [tag for tag in template.get("tags", []) if tag not in tags]
    if tags:
        merged["tags"] = tags
    if merged.get("label") and template.get("label_prefix"):  # a summon bonus has no prefix
        merged["label"] = f"{template['label_prefix']} {merged['label']}"


def _template_layers(key, template_keys, filled, errors):
    """The layers for a row's templates in slot order, and the slots they fill; None after an error.

    `filled` maps each slot the row's base monster already fills to its template key."""
    templates = _monster_templates()
    by_slot = {}
    for template_key in template_keys or []:
        if template_key not in templates:
            errors.append(f"monster '{key}': template '{template_key}' not found in monsters/templates.json")
            return None
        slot = templates[template_key].get("slot", "element")
        if slot in by_slot or slot in filled:
            other = by_slot.get(slot) or filled[slot]
            errors.append(f"monster '{key}': templates '{other}' and '{template_key}' are both in the {slot} slot")
            return None
        by_slot[slot] = template_key
    layers = [partial(_apply_monster_template, template=templates[by_slot[slot]]) for slot in TEMPLATE_SLOTS if slot in by_slot]
    return layers, {**filled, **by_slot}


def _resolve_monster_bases(data, errors):
    """Mutate data in-place: replace base+override entries with merged flat entries.

    The base is a creature type (bases/<name>.json) or another monster in the same
    file (core:monster/<key>), resolved first (docs/modules/monsters.md#derived-monsters).
    Then the row's templates apply in order, then its overrides:
      - $extend convention for array fields (effects, tags)
      - growth-based attribute and HP scaling from the creature type, on the type's
        level for a type base and on the level difference for a base monster
      - full override of any field (replaces base)
    """
    global _BASE_CACHE
    if _BASE_CACHE is None:
        _BASE_CACHE = _base_cache()

    monsters = data.get("monsters")
    if not isinstance(monsters, list):
        return

    rows = {entry.get("key"): entry for entry in monsters if isinstance(entry, dict)}
    resolved = {}

    def resolve(entry, chain):
        """Return (merged entry, creature type data) or None after recording an error."""
        key = entry.get("key")
        if key in resolved:
            return resolved[key]
        base_key = entry.get("base")
        if not base_key:
            resolved[key] = (entry, None, {})
            return resolved[key]
        overrides = entry.get("overrides")
        if not isinstance(overrides, dict):
            errors.append(f"monster '{key}': base '{base_key}' has no overrides object")
            return None

        if base_key.startswith(MONSTER_REF_PREFIX):
            parent_key = base_key[len(MONSTER_REF_PREFIX):]
            if parent_key in chain:
                errors.append(f"monster '{key}': base monster cycle {' -> '.join(chain + [parent_key])}")
                return None
            if parent_key not in rows:
                errors.append(f"monster '{key}': base monster '{base_key}' does not exist")
                return None
            if "level" not in overrides:
                errors.append(f"monster '{key}': a derived monster states its level in overrides")
                return None
            parent = resolve(rows[parent_key], chain + [parent_key])
            if parent is None:
                return None
            parent_entry, type_data, filled = parent
            merged = json.loads(json.dumps(parent_entry))
            for field in ("id", "key", "source"):
                merged.pop(field, None)
            growth = (type_data or {}).get("growth") or {}
            delta = overrides["level"] - parent_entry.get("level", overrides["level"])
            if delta and growth:
                attributes = dict(merged.get("attributes") or {})
                for ability, rule in (growth.get("attributes") or {}).items():
                    if ability in attributes:
                        attributes[ability] = max(1, round(attributes[ability] + rule.get("per_level", 0) * delta))
                merged["attributes"] = attributes
                if delta > 0:
                    _grow_damage(merged, round(growth.get("damage_per_level", 0) * delta))
        else:
            type_name = base_key.removeprefix(CREATURE_TYPE_REF_PREFIX)
            if not base_key.startswith(CREATURE_TYPE_REF_PREFIX) or type_name not in _BASE_CACHE:
                errors.append(f"monster '{key}': base '{base_key}' not found in bases/")
                return None
            type_data = _BASE_CACHE[type_name]
            filled = {}
            merged = dict(type_data)
            merged.pop("growth", None)
            level = overrides.get("level") or type_data.get("level", 1)
            computed_attrs = _apply_growth(type_data, level)
            if computed_attrs is not None:
                merged["attributes"] = computed_attrs

        planned = _template_layers(key, entry.get("templates"), filled, errors)
        if planned is None:
            return None
        layers, filled = planned

        copies = []
        merged = compose_row(merged, overrides, layers=layers, entry=entry, copies=copies)
        if base_key.startswith(MONSTER_REF_PREFIX):
            copies = [path for path in copies if path != "level"]  # a derived monster states its level
        errors.extend(f"monster '{key}': overrides.{path} equals what it inherits; drop it (M5-73)" for path in copies)
        resolved[key] = (merged, type_data, filled)
        return resolved[key]

    for i, entry in enumerate(monsters):
        if not isinstance(entry, dict) or not entry.get("base"):
            continue
        result = resolve(entry, [entry.get("key")])
        if result is not None:
            monsters[i] = result[0]


# The reference category of each equipment file's bases (docs/core/keys.md).
EQUIPMENT_BASE_CATEGORIES = {"weapons.json": "weapon_base", "armor.json": "armor_base", "accessories.json": "accessory_base"}

# Maps equipment data files to their bases/ subdirectories.
EQUIPMENT_BASES_DIRS = {
    "weapons.json": DATA_DIR / "equipment" / "bases" / "weapons",
    "armor.json": DATA_DIR / "equipment" / "bases" / "armor",
    "accessories.json": DATA_DIR / "equipment" / "bases" / "accessories",
}


def equipment_rows(fp, errors=None, equipment=None):
    """An equipment file's rows: each base beside it with `is_item: true` as a row of its own key
    with no overrides, in file-name order, then the file's own rows
    (docs/core/composition.md#a-base-that-is-an-item).

    `equipment` is the file's row list when the caller has read it already. A base that does not
    state `is_item`, or a row that repeats an item base's key, is reported in `errors`.
    """
    if equipment is None:
        equipment = json.loads(fp.read_text()).get("equipment")
    if not isinstance(equipment, list):
        return equipment
    category = EQUIPMENT_BASE_CATEGORIES.get(fp.name)
    base_dir = fp.parent / "bases" / fp.stem
    if not category or not base_dir.is_dir():
        return equipment
    report = errors.append if errors is not None else (lambda _message: None)
    items = []
    for path in sorted(base_dir.glob("*.json")):
        try:
            base = json.loads(path.read_text())
        except (json.JSONDecodeError, OSError):
            continue
        is_item = base.get("is_item") if isinstance(base, dict) else None
        if not isinstance(is_item, bool):
            report(f"bases/{fp.stem}/{path.name}: is_item must be true or false")
        elif is_item:
            items.append({"key": path.stem, "base": f"core:{category}/{path.stem}", "overrides": {}})
    item_keys = {row["key"] for row in items}
    for row in equipment:
        if isinstance(row, dict) and row.get("key") in item_keys:
            report(f"{fp.name}: '{row['key']}' is a duplicate: bases/{fp.stem}/{row['key']}.json is already that item")
    return items + equipment


def _resolve_equipment_bases(data, errors, fp):
    """Mutate data in-place: replace base+override equipment entries with merged flat entries.

    Supports $extend convention for array fields, similar to monster bases.
    Base templates live in equipment/bases/<category>/<key>.json.
    """
    equipment = data.get("equipment")
    if not isinstance(equipment, list):
        return

    base_dir = EQUIPMENT_BASES_DIRS.get(fp.name)
    if not base_dir or not base_dir.exists():
        return

    bases = {}
    for f in sorted(base_dir.glob("*.json")):
        try:
            bases[f.stem] = json.loads(f.read_text())
        except (json.JSONDecodeError, OSError):
            pass

    for i, entry in enumerate(equipment):
        if not isinstance(entry, dict):
            continue
        base_key = entry.get("base")
        if not base_key:
            continue
        overrides = entry.get("overrides")
        if not isinstance(overrides, dict):
            errors.append(f"equipment[{i}]: base '{base_key}' has no overrides object")
            continue
        base_name = base_key.rsplit("/", 1)[-1]
        if not base_key.startswith(f"core:{EQUIPMENT_BASE_CATEGORIES[fp.name]}/") or base_name not in bases:
            cat = fp.name.replace(".json", "")
            errors.append(
                f"equipment[{i}]: base '{base_key}' not found in bases/{cat}/"
            )
            continue

        copies = []
        merged = compose_row(bases[base_name], overrides, entry=entry, copies=copies)
        errors.extend(f"equipment '{entry.get('key')}': overrides.{path} equals its base; drop it (M5-73)" for path in copies)
        # default_materials names what a base (or a row's overrides) is found and sold in
        # (docs/core/loot.md#what-lands-on-an-item); loot reads it, the item schema does not.
        merged.pop("default_materials", None)
        # is_item says whether the base is also an item (docs/core/composition.md#a-base-that-is-an-item).
        merged.pop("is_item", None)

        # Validate merged enchantment_slots is an integer
        es = merged.get("enchantment_slots")
        if es is not None and not isinstance(es, int):
            errors.append(
                f"equipment[{i}]: enchantment_slots must be an integer, got {type(es).__name__}"
            )

        # Replace the entry in-place for validation
        equipment[i] = merged


def _resolve_in_collection(fp, data, array, resolve, errors):
    """Resolve the bases of a collection file against every file of its directory (DE_S02_08):
    a base may name a row of another file of the same collection. The file keeps its own rows."""
    own = data.get(array)
    # the collection's directory, however many folders down the file is
    directory = next((parent for parent in fp.parents if parent.parent == DATA_DIR), None)
    if not isinstance(own, list) or directory is None or directory.name != array:
        resolve(data, errors)
        return
    try:
        whole = {array: collection.collection_rows(directory, array)}
    except collection.CollectionError as error:
        errors.append(str(error))
        return
    resolve(whole, errors)
    resolved = {row.get("key"): row for row in whole[array] if isinstance(row, dict)}
    data[array] = [resolved.get(row.get("key"), row) if isinstance(row, dict) else row for row in own]


def _validate_single_data_file(
    fp,
    store,
    rel_base,
    equipment_index=None,
    namespaced_ref_index=None,
    effect_channels=None,
):
    """Validate one data file against its $schema and check cross-references.

    Returns (passed, errors, rel_path) where:
      passed  — True on success, False on failure, None if skipped (no $schema)
      errors  — list of error message strings
      rel_path — file path relative to rel_base for display
    """
    rel = fp.relative_to(rel_base)

    try:
        data = json.loads(fp.read_text())
    except json.JSONDecodeError as e:
        return False, [f"JSON {e}"], rel

    # Resolve monster and equipment base+override entries before validation.
    # This merges base templates with override data and replaces
    # base+override entries with flat entries in-place.
    errors = []
    if isinstance(data, dict) and isinstance(data.get("equipment"), list):
        data["equipment"] = equipment_rows(fp, errors, data["equipment"])
    if isinstance(data, dict):
        _resolve_in_collection(fp, data, "monsters", _resolve_monster_bases, errors)
    _resolve_equipment_bases(data, errors, fp)
    if isinstance(data, dict):
        _resolve_in_collection(fp, data, "spells", resolve_spell_bases, errors)
    if errors:
        return False, errors, rel

    schema_ref = data.get("$schema")
    if not schema_ref:
        return None, [], rel

    schema_path = (fp.parent / schema_ref).resolve()
    schema_uri = schema_path.as_uri()

    if schema_uri not in store:
        return False, [f"SCHEMA '{schema_path.name}' not in store"], rel

    schema = store[schema_uri]
    e = first_schema_error(schema_validator(schema, schema_uri, store), data)
    if e is not None:
        path = (
            "/" + "/".join(str(p) for p in e.absolute_path) if e.absolute_path else "/"
        )
        errors.append(f"SCHEMA {path} {e.message}")

    coll_name = None
    for k, v in data.items():
        if not k.startswith("$") and isinstance(v, list):
            coll_name = k
            break

    if coll_name:
        ref_errors = check_references(
            data,
            coll_name,
            rel_path=str(rel),
            equipment_index=equipment_index,
            namespaced_ref_index=namespaced_ref_index,
            effect_channels=effect_channels,
        )
        errors.extend(f"REF: {e}" for e in ref_errors)

    if errors:
        return False, errors, rel
    return True, [], rel


def validate_modules(store, equipment_index=None, effect_channels=None, namespaced_ref_index=None):
    """Discover and validate modules.
    Returns (module_passed, module_failed, module_total, module_conflicts).
    """
    try:
        from module_loader import (
            discover_modules,
            load_module,
            load_manifest_schema,
            ModuleLoadError,
        )
    except ImportError:
        return 0, 0, 0, []

    if not MODULES_DIR.exists():
        return 0, 0, 0, []

    manifest_schema = load_manifest_schema()
    discovered = discover_modules()
    if not discovered:
        return 0, 0, 0, []

    total = passed = failed = 0
    conflicts = []

    for module_dir, manifest in discovered:
        try:
            mod = load_module(module_dir, manifest, manifest_schema, store)
        except ModuleLoadError as e:
            rel = module_dir.relative_to(ROOT.parent)
            print(f"  \u2717  {rel}/manifest.json")
            print(f"       MANIFEST {e}")
            failed += 1
            # Count each data file as failed too
            for rel_path in manifest.get("data", []):
                fp = (module_dir / rel_path).resolve()
                if fp.exists():
                    rel_fp = fp.relative_to(ROOT.parent)
                    print(f"  \u2717  {rel_fp}")
                    print(f"       MANIFEST (parent module failed)")
                    failed += 1
            continue

        # Validate each data file in the module
        for rel_path in manifest.get("data", []):
            total += 1
            fp = (module_dir / rel_path).resolve()
            if not fp.exists():
                rel = fp.relative_to(ROOT.parent)
                print(f"  \u2717  {rel}")
                print(f"       DATA FILE NOT FOUND: {rel_path}")
                failed += 1
                continue

            p, errs, rel = _validate_single_data_file(
                fp,
                store,
                ROOT.parent,
                equipment_index=equipment_index,
                effect_channels=effect_channels,
                # A module row's refs resolve against the same index as core rows (APP-10: a
                # module spell's effects crashed here when the index was not passed).
                namespaced_ref_index=namespaced_ref_index,
            )
            if p is None:
                print(f"  \u26a0  {rel}: no $schema field, skipping")
                total -= 1
                continue
            if p:
                print(f"  \u2713  {rel}")
                passed += 1
            else:
                print(f"  \u2717  {rel}")
                for e in errs:
                    print(f"       {e}")
                failed += 1

    return passed, failed, total, conflicts


# A monster's HP is computed by its sheet (DE_S02_03), so no row, base, template or module states it.
STORED_HP_FIELDS = ("hitPoints", "hitPointsPerLevel", "hit_points_multiplier")


def _stored_hp_paths(value, path=""):
    """The paths under `value` whose key is one of STORED_HP_FIELDS."""
    if isinstance(value, dict):
        for key, child in value.items():
            here = f"{path}.{key}" if path else key
            if key in STORED_HP_FIELDS:
                yield here
            yield from _stored_hp_paths(child, here)
    elif isinstance(value, list):
        for index, child in enumerate(value):
            yield from _stored_hp_paths(child, f"{path}[{index}]")


AMMUNITION_PROPERTY = "ammunition"


def ammunition_problems(bases, rows):
    """GD_S17_02 (docs/core/combat.md#ammunition): every weapon base with the ammunition property
    names the kind it fires (weapon.ammo), and every ammunition row's kind is one a weapon loads."""
    problems = []
    loaded = set()
    for base in bases:
        weapon = base.get("weapon") or {}
        if AMMUNITION_PROPERTY not in weapon.get("properties", []):
            continue
        if "ammo" not in weapon:
            problems.append(f"weapon base {base['key']} has the ammunition property and no weapon.ammo")
        else:
            loaded.add(weapon["ammo"])
    for row in rows:
        kind = (row.get("ammunition") or {}).get("kind")
        if kind is not None and kind not in loaded:
            problems.append(f"ammunition {row['key']} is {kind}, which no weapon loads")
    return problems


INNATE_ORIGIN = "core:origin/innate"


def character_template_problems(rows, skills):
    """GD_S20_05 (docs/core/templates.md): a template's skills resolve (they are object keys, which
    the reference walk does not see), and every modifier it emits has the innate origin."""
    problems = []
    for row in rows:
        for skill in row.get("skills", {}):
            if skill not in skills:
                problems.append(f"character template {row['key']}: skill {skill} does not resolve")
        for modifier in row.get("modifiers", []):
            if modifier.get("origin") != INNATE_ORIGIN:
                problems.append(f"character template {row['key']}: modifier on {modifier['target']} is {modifier.get('origin')}, not {INNATE_ORIGIN}")
    return problems


def template_key_problems(character_rows, monster_rows):
    """GD_S20_13 (docs/core/templates.md#the-names): a template ref is core:template/<key> for both
    tables, so a key two tables share would name two rows."""
    shared = sorted({row["key"] for row in character_rows} & {row["key"] for row in monster_rows})
    return [f"template {key} is a key of both the character and the monster templates" for key in shared]


def check_character_templates():
    """The character template gate on the core rows."""
    rows = collection.collection_rows(DATA_DIR / "character_templates", "character_templates")
    skills = {"core:skill/" + row["key"] for row in collection.collection_rows(DATA_DIR / "skills", "skills")}
    monsters = json.loads(MONSTER_TEMPLATES_FILE.read_text())["monster_templates"]
    return character_template_problems(rows, skills) + template_key_problems(rows, monsters)


GRENADE_TYPE = "grenade"
THROWN = "throw"


def grenade_problems(rows, effect_channels):
    """GD_S17_03 (docs/core/combat.md#grenades): a grenade is thrown, and each of its riders is an
    effect with the grenade channel (CHANNEL_REQUIREMENTS)."""
    problems = []
    for row in rows:
        if row.get("type") != GRENADE_TYPE:
            continue
        consumable = row.get("consumable") or {}
        if consumable.get("delivery") != THROWN:
            problems.append(f"grenade {row['key']} is not thrown (delivery {THROWN})")
            continue
        for applied in consumable.get("effects", []):
            ref = applied.get("effect")
            if not validate_effect_channel(ref, GRENADE_TYPE, effect_channels):
                problems.append(f"grenade {row['key']}: effect {ref} lacks the {CHANNEL_REQUIREMENTS[GRENADE_TYPE]} channel")
    return problems


BURSTING_KINDS = ("bolt", "bullet")


def burst_problems(rows, effect_channels):
    """GD_S17_04 (docs/core/combat.md#elemental-rounds): only bolts and bullets burst, and a
    bursting round's riders, like a grenade's, need the grenade channel."""
    problems = []
    for row in rows:
        ammunition = row.get("ammunition") or {}
        if "burst_radius" not in ammunition:
            continue
        if ammunition.get("kind") not in BURSTING_KINDS:
            problems.append(f"ammunition {row['key']} bursts, but only bolts and bullets do (docs/core/combat.md#elemental-rounds)")
        for applied in ammunition.get("effects", []):
            ref = applied.get("effect")
            if not validate_effect_channel(ref, GRENADE_TYPE, effect_channels):
                problems.append(f"ammunition {row['key']}: effect {ref} lacks the {CHANNEL_REQUIREMENTS[GRENADE_TYPE]} channel")
    return problems


def check_grenades():
    """The grenade gate on the core consumables, and the burst gate on the ammunition rows."""
    channels = build_effect_channels([DATA_DIR / "effects" / "core.json"])
    rows = json.loads((DATA_DIR / "equipment" / "consumables.json").read_text())["equipment"]
    rounds = json.loads((DATA_DIR / "equipment" / "ammunition.json").read_text())["equipment"]
    return grenade_problems(rows, channels) + burst_problems(rounds, channels)


CAMPAIGNS_COLLECTION = "campaigns"
CAMPAIGN_KEY = "key"
CAMPAIGN_ACTS = "acts"
CAMPAIGN_CHAPTERS = "chapters"
CHAPTER_EXITS = "exits"
CHAPTER_LOOT = "loot"
EXIT_TO = "to"
LOOT_TABLES_FILE = ("loot", "core.json")
LOOT_TABLES_COLLECTION = "tables"
CAMPAIGN_DUPLICATE_CHAPTER = "campaign {campaign}: chapter {chapter} is defined twice"
CAMPAIGN_NO_SUCH_EXIT = "campaign {campaign}: chapter {chapter} exit to {to}: no such chapter"
CAMPAIGN_UNREACHABLE = "campaign {campaign}: chapter {chapter} is not reachable from {start}"
CAMPAIGN_MISSING_LOOT = "campaign {campaign}: chapter {chapter}: loot table {table} is not defined"


def campaign_problems(campaigns, loot_tables):
    """GD_S29_02 (docs/modules/campaigns.md): the words for every campaign fault the schema cannot see.

    `campaigns` are the rows of a `campaigns` collection and `loot_tables` the keys of the tables in
    loot/core.json. A chapter key used twice, an exit to a chapter that is not in the campaign, a
    chapter that cannot be reached from the first by following exits, and a loot table that is not
    defined each give one line. Returns [] when every campaign is sound.
    """
    problems = []
    for campaign in campaigns:
        name = campaign[CAMPAIGN_KEY]
        chapters = [chapter for act in campaign[CAMPAIGN_ACTS] for chapter in act[CAMPAIGN_CHAPTERS]]
        if not chapters:
            continue
        keys = {chapter[CAMPAIGN_KEY] for chapter in chapters}
        seen = set()
        successors = {}
        for chapter in chapters:
            key = chapter[CAMPAIGN_KEY]
            if key in seen:
                problems.append(CAMPAIGN_DUPLICATE_CHAPTER.format(campaign=name, chapter=key))
            seen.add(key)
            targets = [exit_[EXIT_TO] for exit_ in chapter.get(CHAPTER_EXITS, [])]
            successors.setdefault(key, []).extend(targets)
            for target in targets:
                if target not in keys:
                    problems.append(CAMPAIGN_NO_SUCH_EXIT.format(campaign=name, chapter=key, to=target))
            for table in chapter.get(CHAPTER_LOOT, []):
                if table not in loot_tables:
                    problems.append(CAMPAIGN_MISSING_LOOT.format(campaign=name, chapter=key, table=table))
        start = chapters[0][CAMPAIGN_KEY]
        reached = {start}
        frontier = [start]
        while frontier:
            for target in successors[frontier.pop()]:
                if target in keys and target not in reached:
                    reached.add(target)
                    frontier.append(target)
        problems.extend(CAMPAIGN_UNREACHABLE.format(campaign=name, chapter=key, start=start) for key in dict.fromkeys(c[CAMPAIGN_KEY] for c in chapters) if key not in reached)
    return problems


def check_campaigns():
    """The campaign gate on every module's `campaigns` rows and the core loot tables."""
    loot = json.loads((DATA_DIR.joinpath(*LOOT_TABLES_FILE)).read_text())
    loot_tables = {table[CAMPAIGN_KEY] for table in loot[LOOT_TABLES_COLLECTION]}
    campaigns = []
    for fp, _ in collect_module_data_files():
        rows = json.loads(fp.read_text()).get(CAMPAIGNS_COLLECTION)
        if isinstance(rows, list):
            campaigns.extend(rows)
    return campaign_problems(campaigns, loot_tables)


def check_ammunition():
    """The ammunition gates on the core weapon bases and ammunition rows."""
    bases = [json.loads(path.read_text()) for path in sorted(EQUIPMENT_BASES_DIRS["weapons.json"].glob("*.json"))]
    rows = json.loads((DATA_DIR / "equipment" / "ammunition.json").read_text())["equipment"]
    return ammunition_problems(bases, rows)


def check_monster_hit_points(monsters=None, bases=None, templates=None, module_files=None):
    """No monster row, creature-type base, template or module monster writes hitPoints,
    hitPointsPerLevel or hit_points_multiplier: HP is the player formula times the role's
    monster_hp_multiplier (docs/modules/monsters.md#hit-points, DE_S02_03). Each argument
    defaults to the core data; returns the error list."""
    if monsters is None:
        monsters = collection.monster_rows(DATA_DIR)
    if bases is None:
        bases = _base_cache()
    if templates is None:
        templates = json.loads(MONSTER_TEMPLATES_FILE.read_text())["monster_templates"]
    if module_files is None:
        module_files = [path for path, _module in collect_module_data_files()]
    sources = [("monster", row.get("key", "?"), row) for row in monsters]
    sources += [("base", key, row) for key, row in sorted(bases.items())]
    sources += [("template", row.get("key", "?"), row) for row in templates]
    for path in module_files:
        try:
            content = json.loads(Path(path).read_text())
        except (json.JSONDecodeError, OSError):
            continue
        rows = content.get("monsters", []) if isinstance(content, dict) else []
        sources += [(f"module {Path(path).name} monster", row.get("key", "?"), row) for row in rows]
    return [f"{kind} '{key}': {where} is stored; HP is computed (docs/modules/monsters.md#hit-points)"
            for kind, key, row in sources for where in _stored_hp_paths(row)]


# A perk of these categories means little on a monster, so naming one warns (M3-15).
MONSTER_PERK_WARN_CATEGORIES = ("social", "utility")


def check_monster_perks(monsters, templates):
    """Each monster's and template's perks (M3-15): a rank at most the perk's ranks (an error),
    and a social or utility perk (a warning). Returns (errors, warnings)."""
    features = {row["key"]: row for row in collection.collection_rows(DATA_DIR / "features", "features")}
    errors, warnings = [], []
    for kind, rows in (("monster", monsters), ("template", templates)):
        for row in rows:
            for held in row.get("perks") or []:
                key = held["perk"].rsplit("/", 1)[-1]
                feature = features.get(key)
                if feature is None:
                    continue  # the reference check reports it
                rank, ranks = held.get("rank", 1), feature.get("ranks") or 1
                if rank > ranks:
                    errors.append(f"{kind} '{row.get('key')}': perk {key} at rank {rank}, past its {ranks}")
                if feature.get("category") in MONSTER_PERK_WARN_CATEGORIES:
                    warnings.append(f"{kind} '{row.get('key')}': perk {key} is {feature['category']}, which means little on a monster")
            # No two perks that exclude each other, as a player holds (GD_S05_04): the trip line
            # and the disarm line, or two summon natures.
            keys = [held["perk"].rsplit("/", 1)[-1] for held in row.get("perks") or []]
            for first, second in excluded_pairs(keys, features):
                errors.append(f"{kind} '{row.get('key')}': holds {first} and {second}, which exclude each other")
    return errors, warnings


def excluded_pairs(keys, features):
    """The pairs of held perk keys that exclude each other (`excludes`, either way), in order."""
    pairs = []
    for index, first in enumerate(keys):
        for second in keys[index + 1:]:
            listed = {ref.rsplit("/", 1)[-1] for ref in (features.get(first, {}).get("excludes") or [])}
            back = {ref.rsplit("/", 1)[-1] for ref in (features.get(second, {}).get("excludes") or [])}
            if second in listed or first in back:
                pairs.append((first, second))
    return pairs


def check_rider_perks(features):
    """A rider perk (GD_S05_04) names a maneuver and needs a perk that unlocks it; a perk's
    `excludes` name perks that list it back, so a line blocks a line both ways
    (docs/core/actions.md#rider-perks)."""
    rows = {row.get("key"): row for row in features}
    errors = []
    for row in features:
        rider = row.get("rider")
        if rider:
            needed = [rows.get(item["perk"].rsplit("/", 1)[-1], {}) for item in (row.get("prerequisite") or {}).get("perks", [])]
            if not any(rider in (perk.get("unlocks") or []) for perk in needed):
                errors.append(f"perk '{row['key']}': rides {rider} but needs no perk that unlocks it")
        for ref in row.get("excludes") or []:
            other = rows.get(ref.rsplit("/", 1)[-1])
            if other is None:
                continue  # the reference check reports it
            if f"core:feature/{row['key']}" not in (other.get("excludes") or []):
                errors.append(f"perk '{row['key']}': excludes {other['key']}, which does not exclude it back")
    return errors


def collect_weapons():
    """The weapon object of every weapon base (equipment/bases/weapons): its skill and properties."""
    base_dir = DATA_DIR / "equipment" / "bases" / "weapons"
    return [json.loads(path.read_text())["weapon"] for path in sorted(base_dir.glob("*.json"))]


def collect_weapon_families():
    """The rows of weapon_families/core.json by key."""
    return {row["key"]: row for row in collection.collection_rows(DATA_DIR / "weapon_families", "weapon_families")}


def check_weapon_prerequisites(features, weapons, families=None):
    """A held-weapon prerequisite (GD_S17_07) names a skill some weapon uses and properties in
    use: every `allow_properties` entry is carried by one weapon of the skill that carries them all,
    and some weapon of the skill carries none of `deny_properties`, so the perk can be taken."""
    errors = []
    for row in features:
        need = (row.get("prerequisite") or {}).get("weapon")
        if not need:
            continue
        key = row.get("key")
        if "family" in need:
            named = need["family"].rsplit("/", 1)[-1]
            if named not in (families or {}):
                errors.append(f"perk '{key}': needs the weapon family '{named}', which is not defined")
                continue
            need = families[named]
        skill = need["skill"]
        of_skill = [w for w in weapons if w.get("skill") == skill]
        if not of_skill:
            errors.append(f"perk '{key}': needs a weapon of {skill}, which no weapon uses")
            continue
        fits = [
            w
            for w in of_skill
            if set(need.get("allow_properties", [])) <= set(w.get("properties", []))
            and not set(need.get("deny_properties", [])) & set(w.get("properties", []))
        ]
        if not fits:
            wanted = ", ".join(need.get("allow_properties", []) + ["not " + p for p in need.get("deny_properties", [])])
            errors.append(f"perk '{key}': needs a {skill} weapon that is {wanted}, and no weapon is")
    return errors


def check_maneuver_unlocks(maneuvers, features):
    """Every maneuver needs a perk (docs/core/actions.md#maneuvers): a maneuver no perk lists in
    `unlocks` is an error, because nobody could learn it. Monsters list theirs directly."""
    unlocked = {ref for row in features for ref in row.get("unlocks") or []}
    return [
        f"maneuver '{row.get('key')}': no perk unlocks it (add core:maneuver/{row.get('key')} to a perk's unlocks)"
        for row in maneuvers
        if f"core:maneuver/{row.get('key')}" not in unlocked
    ]


def check_stances(stances, features):
    """Fighting stances (docs/core/combat.md#fighting-stances): a perk unlocks each, and every
    modifier a stance emits carries origin core:origin/martial, source stance:<key>, and
    duration while_applied, so a stance's bonus stacks as martial and ends with the stance."""
    unlocked = {ref for row in features for ref in row.get("unlocks") or []}
    errors = []
    for row in stances:
        key = row.get("key")
        if f"core:stance/{key}" not in unlocked:
            errors.append(f"stance '{key}': no perk unlocks it (add core:stance/{key} to a perk's unlocks)")
        for mod in row.get("modifiers", []):
            target = mod.get("target")
            if mod.get("origin") != "core:origin/martial":
                errors.append(f"stance '{key}': modifier {target} needs origin core:origin/martial")
            if mod.get("source") != f"stance:{key}":
                errors.append(f"stance '{key}': modifier {target} needs source stance:{key}")
            if mod.get("duration") != "while_applied":
                errors.append(f"stance '{key}': modifier {target} needs duration while_applied")
    return errors


RANK_LEVEL_STEPS = (3, 6)


TEMPLATE_ONLY_FLAG = "template_only"
PERK_TYPE = "perk"


def check_template_only_perks(features, templates):
    """GD_S20_16: the problems with `template_only` rows, as a list of words. A flagged feature
    must be a perk, and some character template's `perks` must grant it (core:feature/<key>)."""
    granted = {item.get("perk") for template in templates for item in template.get("perks", [])}
    errors = []
    for row in features:
        if not row.get(TEMPLATE_ONLY_FLAG):
            continue
        key = row.get("key")
        if row.get("type") != PERK_TYPE:
            errors.append(f"feature '{key}': template_only needs type {PERK_TYPE}, not {row.get('type')}")
        if f"core:feature/{key}" not in granted:
            errors.append(f"feature '{key}': template_only but no character template grants it (add core:feature/{key} to a template's perks)")
    return errors


def check_rank_levels(features):
    """Tiered perks (GD_S05_03): rank_levels has one gate per rank, the first at the
    prerequisite level (1 without one), each next 3 to 6 levels later; rank_values has one value
    per rank for a target the perk emits."""
    errors = []
    for row in features:
        key, ranks = row.get("key"), row.get("ranks") or 1
        levels = row.get("rank_levels")
        if levels is not None:
            if len(levels) != ranks:
                errors.append(f"perk '{key}': rank_levels has {len(levels)} gates for {ranks} ranks")
            first = (row.get("prerequisite") or {}).get("level", 1)
            if levels and levels[0] != first:
                errors.append(f"perk '{key}': the first tier's gate {levels[0]} is not its prerequisite level {first}")
            low, high = RANK_LEVEL_STEPS
            for before, after in zip(levels, levels[1:]):
                if not low <= after - before <= high:
                    errors.append(f"perk '{key}': tiers at {before} and {after} are not {low} to {high} levels apart")
        targets = {m.get("target") for m in row.get("modifiers") or []}
        for target, values in (row.get("rank_values") or {}).items():
            if target not in targets:
                errors.append(f"perk '{key}': rank_values names {target}, which no modifier of the perk targets")
            if len(values) != ranks:
                errors.append(f"perk '{key}': rank_values for {target} has {len(values)} values for {ranks} ranks")
    return errors


def check_build_tiers(builds, features):
    """A build takes each tier of a tiered perk at its rank_levels gate or later (GD_S05_03)."""
    gates = {f"core:feature/{row['key']}": row["rank_levels"] for row in features if row.get("rank_levels")}
    errors = []
    for build in builds:
        held = {}
        for level, ref in sorted(((int(level), ref) for level, ref in (build.get("perks_by_level") or {}).items())):
            held[ref] = held.get(ref, 0) + 1
            levels = gates.get(ref)
            if levels and held[ref] <= len(levels) and level < levels[held[ref] - 1]:
                errors.append(f"build '{build.get('key')}': {ref} tier {held[ref]} at level {level}, before its gate {levels[held[ref] - 1]}")
    return errors


def check_spell_ward_table(pipeline):
    """combat/pipeline.json's spell_ward_table is what spell_ward_percent and the cap give, one
    row per END from 1 and one column per tier from 1 (GD_S05_03)."""
    from kernel_reference import evaluate_formula

    errors = []
    for end, row in enumerate(pipeline.get("spell_ward_table", []), start=1):
        for tier, percent in enumerate(row, start=1):
            want = min(evaluate_formula(pipeline["spell_ward_percent"], {}, {"end": end, "tier": tier}), pipeline["spell_ward_max_percent"])
            if percent != want:
                errors.append(f"spell_ward_table: END {end} tier {tier} reads {percent}, the formula gives {want}")
    return errors


OFF_HAND_WEAPONS = ("light_weapon", "weapon", "hand_gun", "light_thrown")


def check_attack_sequences(rows):
    """attack_sequences/core.json (docs/core/combat.md#attacks-by-loadout): each loadout is
    covered by at most one row, an off-hand strike or a jab needs an off-hand weapon, and a
    row with an off-hand weapon has a jab and an off-hand strike."""
    errors, covered = [], {}
    for row in rows:
        key = row.get("key")
        for main in row.get("main", []):
            for off in row.get("off", []):
                if (main, off) in covered:
                    errors.append(f"attack sequence '{key}': {main} main hand and {off} off hand are already covered by '{covered[(main, off)]}'")
                covered.setdefault((main, off), key)
        armed = [off in OFF_HAND_WEAPONS for off in row.get("off", [])]
        if any(armed) and not all(armed):
            errors.append(f"attack sequence '{key}': mixes off-hand weapons with an off hand that holds none")
        strikes_off = any(strike.get("hand") == "off" for strike in row.get("strikes", []))
        if all(armed) and armed:
            if not strikes_off or "jab" not in row:
                errors.append(f"attack sequence '{key}': an off-hand weapon needs an off-hand strike and a jab")
        elif strikes_off or "jab" in row:
            errors.append(f"attack sequence '{key}': an off-hand strike or a jab needs an off-hand weapon")
    return errors


def check_racial_trait_refs(data_files):
    """Racial traits live only in features, as type racial_trait (M1-06).

    A race's traits[].id must be a core:feature/<key> ref (module: refs pass)
    to a racial_trait feature, and every core racial_trait must be listed by
    at least one race.
    """
    feature_types = {}
    race_refs = []
    for fp in data_files:
        try:
            data = json.loads(fp.read_text())
        except (json.JSONDecodeError, OSError):
            continue
        if not isinstance(data, dict):
            continue
        for f in data.get("features", []):
            if isinstance(f, dict) and isinstance(f.get("key"), str):
                feature_types[f"core:feature/{f['key']}"] = f.get("type")
        for r in data.get("races", []):
            if not isinstance(r, dict):
                continue
            for t in r.get("traits", []):
                if isinstance(t, dict) and isinstance(t.get("id"), str):
                    race_refs.append((r.get("key", "?"), t["id"]))

    errors = []
    used = set()
    for race_key, ref in race_refs:
        if ref.startswith("module:"):
            continue
        if not ref.startswith("core:feature/"):
            errors.append(
                f"race '{race_key}': trait '{ref}' must be a core:feature/<key> ref"
            )
            continue
        if ref not in feature_types:
            errors.append(f"race '{race_key}': trait '{ref}' does not exist in features")
            continue
        if feature_types[ref] != "racial_trait":
            errors.append(
                f"race '{race_key}': trait '{ref}' has type "
                f"'{feature_types[ref]}', not 'racial_trait'"
            )
            continue
        used.add(ref)
    for ref, ftype in sorted(feature_types.items()):
        if ftype == "racial_trait" and ref not in used:
            errors.append(f"racial_trait '{ref}' is not listed by any race")
    return errors


# Property names are snake_case (CONTRIBUTING.md#naming, DE_S02_01). DE_S02_03 removed the stored
# monster HP, the last camelCase properties, so there is no exception left.


def _is_camel_case(name):
    return any(a.islower() and b.isupper() for a, b in zip(name, name[1:]))


def _camel_keys(value, path=""):
    """(path, key) for every object key under `value` that is camelCase."""
    if isinstance(value, dict):
        for key, child in value.items():
            here = f"{path}.{key}" if path else key
            if _is_camel_case(key):
                yield here, key
            yield from _camel_keys(child, here)
    elif isinstance(value, list):
        for index, child in enumerate(value):
            yield from _camel_keys(child, f"{path}[{index}]")


def _schema_property_names(schema, path=""):
    """(path, name) for every property a schema declares or requires; JSON Schema's own
    keywords (additionalProperties, oneOf, ...) are not properties."""
    if isinstance(schema, dict):
        for key, child in schema.items():
            here = f"{path}.{key}" if path else key
            if key in ("properties", "patternProperties") and isinstance(child, dict):
                for name in child:
                    yield f"{here}.{name}", name
            if key == "required" and isinstance(child, list):
                for name in child:
                    if isinstance(name, str):
                        yield here, name
            yield from _schema_property_names(child, here)
    elif isinstance(schema, list):
        for index, child in enumerate(schema):
            yield from _schema_property_names(child, f"{path}[{index}]")


def check_property_casing(schema_files=None, data_files=None):
    """Every property in a schema and every key in a data file (core, bases, and modules with
    their manifests) is snake_case (CONTRIBUTING.md#naming, DE_S02_01). Returns the errors."""
    if schema_files is None:
        schema_files = sorted(SCHEMA_DIR.glob("*.json"))
    if data_files is None:
        data_files = sorted(DATA_DIR.rglob("*.json")) + sorted(MODULES_DIR.rglob("*.json"))
    errors = []
    for path in schema_files:
        for where, name in _schema_property_names(json.loads(Path(path).read_text())):
            if _is_camel_case(name):
                errors.append(f"{Path(path).name}: property '{name}' at {where} is camelCase; use snake_case")
    for path in data_files:
        for where, key in _camel_keys(json.loads(Path(path).read_text())):
            errors.append(f"{Path(path).name}: key '{key}' at {where} is camelCase; use snake_case")
    return errors


SUMMONS_FILE = DATA_DIR / "summons" / "core.json"
SUMMON_GROUP_PREFIX = "core:summon/"
SUMMON_ACTOR = "actor"
SUMMONS_FIELD = "summons"
PARTY_FIELD = "party"
ARENA_FIELD = "arena"
COMBATANTS_FIELD = "combatants"
RECORD_ID_FIELD = "id"
RECORD_OWNER_FIELD = "owner"
RECORD_GROUP_FIELD = "group"
RECORD_MONSTER_FIELD = "monster"


def summon_record_errors(session, groups=None):
    """The words for every summon record of a session that is not well formed (DE_S06_07).

    A record is refused for a group the ruleset does not define, a monster its group does not list,
    and an owner that is not a fighter of the session (docs/core/casting.md#the-summon-record).
    `groups` maps a group ref to the monster refs it lists; by default it is read from the data.
    Returns [] when every record is well formed.
    """
    records = session.get(SUMMONS_FIELD) or []
    if not records:
        return []
    if groups is None:
        groups = summon_groups()
    fighters = {SUMMON_ACTOR}
    for member in session.get(PARTY_FIELD) or []:
        fighters.update((member["character"]["id"], member["character"]["name"]))
    arena = session.get(ARENA_FIELD) or {}
    fighters.update(each["id"] for each in arena.get(COMBATANTS_FIELD) or [])
    errors = []
    for record in records:
        record_id = record.get(RECORD_ID_FIELD)
        owner = record.get(RECORD_OWNER_FIELD)
        group = record.get(RECORD_GROUP_FIELD)
        monster = record.get(RECORD_MONSTER_FIELD)
        if not owner:
            errors.append(f'summon "{record_id}": has no owner')
        elif group not in groups:
            errors.append(f'summon "{record_id}": group "{group}" is not defined')
        elif monster not in groups[group]:
            errors.append(f'summon "{record_id}": monster "{monster}" is not a variant of "{group}"')
        elif owner not in fighters:
            errors.append(f'summon "{record_id}": owner "{owner}" is not a fighter of this session')
    return errors


def summon_groups():
    """Each summon group ref (core:summon/<key>) to the monster refs it lists, from the data."""
    rows = json.loads(SUMMONS_FILE.read_text())[SUMMONS_FIELD]
    return {SUMMON_GROUP_PREFIX + row["key"]: row["variants"] for row in rows}


def main():
    store = load_store()
    data_files = list(collect_data_files())

    # Collect module data files for index builds
    module_data_files = list(collect_module_data_files())

    equipment_index = build_equipment_index(
        data_files, module_data_files, rel_base=ROOT
    )
    namespaced_ref_index = build_namespaced_ref_index(data_files, module_data_files)
    effect_channels = build_effect_channels(data_files, module_data_files)
    total = passed = failed = 0

    equip_errors = check_equipment_uniqueness(
        data_files, module_data_files, rel_base=ROOT
    )
    if equip_errors:
        print("  \u2717  equipment (cross-file id/key uniqueness)")
        for e in equip_errors:
            print(f"       {e}")
        failed += 1

    damage_errors = check_damage_type_vocabulary(
        data_files, load_canonical_damage_types(), rel_base=ROOT
    )
    if damage_errors:
        print("  ✗  damage type vocabulary")
        for e in damage_errors:
            print(f"       {e}")
        failed += 1

    for label, errors in (
        ("references (every core: ref resolves)", check_all_references(data_files, module_data_files)),
        ("effects (used or reserved)", check_effect_usage(data_files, module_data_files)),
        ("skill groups (every skill in one)", check_skill_groups(data_files)),
        ("effect parameters", check_effect_parameters(data_files, module_data_files)),
        ("modifier targets (each names one row)", check_modifier_targets(data_files, module_data_files, collect_vector_files())),
        ("one type per field (first normal form)", check_one_type_per_field(collect_all_data_files())),
        ("a reference is the key alone (second normal form)", check_reference_copies(data_files, module_data_files)),
        ("a description says only its row's numbers (third normal form)", check_description_numbers(data_files, module_data_files)),
    ):
        if errors:
            print(f"  \u2717  {label}")
            for e in errors:
                print(f"       {e}")
            failed += 1

    composed = {"monsters": collection.monster_rows(DATA_DIR)}
    _resolve_monster_bases(composed, [])
    template_rows = json.loads((DATA_DIR / "monsters" / "templates.json").read_text())["monster_templates"]
    perk_errors, perk_warnings = check_monster_perks(composed["monsters"], template_rows)
    for warning in perk_warnings:
        print(f"  \u26a0  {warning}")
    if perk_errors:
        print("  \u2717  monster perks (rank at most the perk's ranks, no excluded pair)")
        for e in perk_errors:
            print(f"       {e}")
        failed += 1

    grenade_errors = check_grenades()
    if grenade_errors:
        print("  \u2717  grenades (each is thrown, each rider has the grenade channel)")
        for e in grenade_errors:
            print(f"       {e}")
        failed += 1

    template_errors = check_character_templates()
    if template_errors:
        print("  \u2717  character templates (skills resolve, modifiers innate)")
        for e in template_errors:
            print(f"       {e}")
        failed += 1

    campaign_errors = check_campaigns()
    if campaign_errors:
        print("  \u2717  campaigns (exits resolve, every chapter reachable, loot tables defined)")
        for e in campaign_errors:
            print(f"       {e}")
        failed += 1

    ammunition_errors = check_ammunition()
    if ammunition_errors:
        print("  \u2717  ammunition (each firing weapon names its kind, each kind is loaded)")
        for e in ammunition_errors:
            print(f"       {e}")
        failed += 1

    hp_errors = check_monster_hit_points()
    if hp_errors:
        print("  \u2717  monster hit points (computed, never stored)")
        for e in hp_errors:
            print(f"       {e}")
        failed += 1

    unlock_errors = check_maneuver_unlocks(
        collection.collection_rows(DATA_DIR / "maneuvers", "maneuvers"),
        collection.collection_rows(DATA_DIR / "features", "features"),
    )
    if unlock_errors:
        print("  \u2717  maneuvers (each unlocked by a perk)")
        for e in unlock_errors:
            print(f"       {e}")
        failed += 1

    rider_errors = check_rider_perks(collection.collection_rows(DATA_DIR / "features", "features"))
    if rider_errors:
        print("  \u2717  rider perks and exclusions (the unlock perk, excludes both ways)")
        for e in rider_errors:
            print(f"       {e}")
        failed += 1

    stance_errors = check_stances(
        collection.collection_rows(DATA_DIR / "stances", "stances"),
        collection.collection_rows(DATA_DIR / "features", "features"),
    )
    if stance_errors:
        print("  \u2717  stances (each unlocked by a perk, martial and while applied)")
        for e in stance_errors:
            print(f"       {e}")
        failed += 1

    template_only_errors = check_template_only_perks(
        collection.collection_rows(DATA_DIR / "features", "features"),
        collection.collection_rows(DATA_DIR / "character_templates", "character_templates"),
    )
    if template_only_errors:
        print("  \u2717  template-only perks (a perk, granted by a character template)")
        for e in template_only_errors:
            print(f"       {e}")
        failed += 1

    casing_errors = check_property_casing()
    if casing_errors:
        print("  \u2717  property casing (snake_case only)")
        for e in casing_errors:
            print(f"       {e}")
        failed += 1

    feature_rows = collection.collection_rows(DATA_DIR / "features", "features")
    tier_errors = check_rank_levels(feature_rows) + check_build_tiers(
        collection.collection_rows(DATA_DIR / "builds", "builds"), feature_rows
    ) + check_spell_ward_table(json.loads((DATA_DIR / "combat" / "pipeline.json").read_text())["pipeline"])
    if tier_errors:
        print("  \u2717  tiered perks (rank_levels, rank_values, builds, the spell ward table)")
        for e in tier_errors:
            print(f"       {e}")
        failed += 1

    weapon_errors = check_weapon_prerequisites(feature_rows, collect_weapons(), collect_weapon_families())
    if weapon_errors:
        print("  \u2717  held-weapon prerequisites (a weapon property in use)")
        for e in weapon_errors:
            print(f"       {e}")
        failed += 1

    sequence_errors = check_attack_sequences(
        collection.collection_rows(DATA_DIR / "attack_sequences", "attack_sequences")
    )
    if sequence_errors:
        print("  \u2717  attack sequences (one row per loadout)")
        for e in sequence_errors:
            print(f"       {e}")
        failed += 1

    collection_errors = check_collection_files()
    if collection_errors:
        print("  \u2717  collection files (the files of one collection share one keyspace)")
        for e in collection_errors:
            print(f"       {e}")
        failed += 1

    trait_errors = check_racial_trait_refs(data_files)
    if trait_errors:
        print("  \u2717  racial traits (features of type racial_trait)")
        for e in trait_errors:
            print(f"       {e}")
        failed += 1

    for fp in data_files:
        p, errs, rel = _validate_single_data_file(
            fp,
            store,
            ROOT,
            equipment_index=equipment_index,
            namespaced_ref_index=namespaced_ref_index,
            effect_channels=effect_channels,
        )
        if p is None:
            print(f"  \u26a0  {rel}: no $schema field, skipping")
            continue
        if not p and errs and "not in store" in errs[0]:
            # Schema not found — fail but don't count in total
            print(f"  \u2717  {rel}: {errs[0]}")
            failed += 1
            continue
        total += 1
        if p:
            print(f"  \u2713  {rel}")
            passed += 1
        else:
            print(f"  \u2717  {rel}")
            for e in errs:
                print(f"       {e}")
            failed += 1

    # Module validation pass
    mod_passed, mod_failed, mod_total, mod_conflicts = validate_modules(
        store, equipment_index=equipment_index, effect_channels=effect_channels,
        namespaced_ref_index=namespaced_ref_index,
    )

    combined_passed = passed + mod_passed
    combined_failed = failed + mod_failed
    combined_total = total + mod_total

    print()
    if mod_total > 0:
        print(
            f"  Modules: {mod_passed} passed, {mod_failed} failed (of {mod_total} module data files)"
        )
    print(
        f"{combined_total} file(s): {combined_passed} passed, {combined_failed} failed"
    )

    return 1 if combined_failed else 0


if __name__ == "__main__":
    with warnings.catch_warnings():
        warnings.filterwarnings("ignore", category=DeprecationWarning)
        sys.exit(main())
