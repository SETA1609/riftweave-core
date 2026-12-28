#!/usr/bin/env python3
"""A collection in many files (DE_S02_08, docs/core/data-model.md#a-collection-in-many-files)."""

import json
from pathlib import Path

IDENTITY_KEY = "key"
SCHEMA_KEY = "$schema"


class CollectionError(ValueError):
    """A collection's files cannot be merged into one array."""


def collection_files(directory):
    """The *.json files at any depth below a collection's directory, skipping bases and hidden
    files and folders, ordered by their path parts relative to the directory."""
    directory = Path(directory)
    if not directory.is_dir():
        return []
    files = []
    for path in directory.rglob("*.json"):
        relative = path.relative_to(directory)
        if any(part == "bases" or part.startswith(".") for part in relative.parts):
            continue
        if path.is_file():
            files.append(path)
    return sorted(files, key=lambda path: path.relative_to(directory).parts)


def _schema_file(reference):
    """The schema file a `$schema` points at: a file in a folder needs a longer path to the same one."""
    return str(reference).rsplit("/", 1)[-1]


def merge_collection(files, array, identity=IDENTITY_KEY, replaces=frozenset()):
    """The rows of `array` across `files`, a list of (file name, wrapper object), in order."""
    rows, owners, positions = [], {}, {}
    first_schema = None
    for name, wrapper in files:
        if not isinstance(wrapper, dict) or array not in wrapper:
            raise CollectionError(f"{name}: has no {array} array")
        file_rows = wrapper[array]
        if not isinstance(file_rows, list):
            raise CollectionError(f"{name}: {array} is not an array")
        if first_schema and SCHEMA_KEY in wrapper and _schema_file(wrapper[SCHEMA_KEY]) != _schema_file(first_schema[1]):
            raise CollectionError(f"{name}: {SCHEMA_KEY} differs from {first_schema[0]}")
        if first_schema is None and SCHEMA_KEY in wrapper:
            first_schema = (name, wrapper[SCHEMA_KEY])
        for row in file_rows:
            if not isinstance(row, dict) or identity not in row:
                raise CollectionError(f"{name}: a row of {array} has no {identity}")
            key = row[identity]
            if key not in owners:
                owners[key] = name
                positions[key] = len(rows)
                rows.append(row)
                continue
            if owners[key] == name:
                raise CollectionError(f"{array}: key {key} is twice in {name}")
            if key not in replaces:
                raise CollectionError(f"{array}: key {key} is in both {owners[key]} and {name}")
            rows[positions[key]] = row
            owners[key] = name
    return rows


def _parse(path, name=None):
    try:
        return json.loads(path.read_text())
    except ValueError as error:
        raise CollectionError(f"{name or path.name}: {error}") from error


def collection_rows(directory, array, identity=IDENTITY_KEY, replaces=frozenset()):
    """The rows of `array` across every file of `directory`, merged as merge_collection does."""
    directory = Path(directory)
    files = []
    for path in collection_files(directory):
        name = path.relative_to(directory).as_posix()
        wrapper = _parse(path, name)
        if isinstance(wrapper, dict) and array in wrapper:
            files.append((name, wrapper))
    return merge_collection(files, array, identity, replaces)


def monster_rows(data_directory):
    """The rows of the monsters collection: every file of `monsters/` that holds `monsters`, merged
    (DE_S02_13, so the monsters can be split into several files by family)."""
    return collection_rows(Path(data_directory) / "monsters", "monsters")
