#!/usr/bin/env python3
"""A collection in many files (DE_S02_08, docs/core/data-model.md): contract stub.

Not implemented yet. The tests in test_collection.py fix the behaviour.
"""

from pathlib import Path

IDENTITY_KEY = "key"


class CollectionError(ValueError):
    """A collection's files cannot be merged into one array."""


def collection_files(directory):
    """The *.json files directly in a collection's directory, in file-name order."""
    raise NotImplementedError


def merge_collection(files, array, identity=IDENTITY_KEY, replaces=frozenset()):
    """The rows of `array` across `files`, a list of (file name, wrapper object), in order."""
    raise NotImplementedError


def collection_rows(directory, array, identity=IDENTITY_KEY, replaces=frozenset()):
    """The rows of `array` across every file of `directory`, merged as merge_collection does."""
    raise NotImplementedError
