#!/usr/bin/env python3
"""A collection's rows may sit in folders inside its directory, one row per file (DE_S00_67,
docs/core/data-model.md#a-collection-in-many-files).

Run with:
    python -m unittest ruleset/scripts/test_collection_folders.py
"""

import json
import tempfile
import unittest
from pathlib import Path

import collection
import validate


def write(data, relative, array, *keys):
    path = data / relative
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps({"$schema": "x.schema.json", array: [{"key": key} for key in keys]}) + "\n")


class Temporary(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.data = Path(folder.name)
        self.monsters = self.data / "monsters"

    def keys(self):
        return [row["key"] for row in collection.collection_rows(self.monsters, "monsters")]


class TestFoldersAreRead(Temporary):
    def test_rows_come_from_every_folder_in_the_order_of_their_paths(self):
        write(self.data, "monsters/undead/skeleton.json", "monsters", "skeleton")
        write(self.data, "monsters/beast/wolf.json", "monsters", "wolf")
        write(self.data, "monsters/beast/bear.json", "monsters", "bear")
        write(self.data, "monsters/cat.json", "monsters", "cat")
        self.assertEqual(self.keys(), ["bear", "wolf", "cat", "skeleton"])

    def test_bases_and_hidden_folders_and_files_are_not_rows(self):
        write(self.data, "monsters/bases/undead.json", "monsters", "base")
        write(self.data, "monsters/undead/bases/deep.json", "monsters", "deep_base")
        write(self.data, "monsters/.drafts/x.json", "monsters", "draft")
        write(self.data, "monsters/undead/.x.json", "monsters", "hidden")
        write(self.data, "monsters/undead/skeleton.json", "monsters", "skeleton")
        self.assertEqual(self.keys(), ["skeleton"])

    def test_a_file_with_another_array_is_left_alone(self):
        write(self.data, "monsters/templates.json", "templates", "giant")
        write(self.data, "monsters/undead/skeleton.json", "monsters", "skeleton")
        self.assertEqual(self.keys(), ["skeleton"])
        self.assertEqual(validate.check_collection_files(self.data), [])

    def test_a_key_in_two_folders_names_both_paths(self):
        write(self.data, "monsters/beast/goblin.json", "monsters", "goblin")
        write(self.data, "monsters/humanoid/goblin.json", "monsters", "goblin")
        expected = "monsters: key goblin is in both beast/goblin.json and humanoid/goblin.json"
        with self.assertRaises(collection.CollectionError) as caught:
            self.keys()
        self.assertEqual(str(caught.exception), expected)
        self.assertEqual(validate.check_collection_files(self.data), [expected])


class TestOneRowPerFileInAFolder(Temporary):
    def test_a_file_in_a_folder_is_named_after_its_key(self):
        write(self.data, "monsters/undead/bones.json", "monsters", "skeleton")
        self.assertEqual(
            validate.check_collection_files(self.data),
            ["monsters: undead/bones.json holds the key skeleton, so it is named skeleton.json"],
        )

    def test_a_file_in_a_folder_holds_one_row(self):
        write(self.data, "monsters/undead/skeleton.json", "monsters", "skeleton", "zombie")
        self.assertEqual(
            validate.check_collection_files(self.data),
            ["monsters: undead/skeleton.json holds 2 rows, and a file in a folder holds one"],
        )

    def test_an_empty_file_in_a_folder_is_reported(self):
        write(self.data, "monsters/undead/skeleton.json", "monsters")
        self.assertEqual(
            validate.check_collection_files(self.data),
            ["monsters: undead/skeleton.json holds 0 rows, and a file in a folder holds one"],
        )

    def test_a_file_directly_in_the_directory_may_hold_many_rows(self):
        write(self.data, "monsters/core.json", "monsters", "goblin", "orc")
        self.assertEqual(validate.check_collection_files(self.data), [])

    def test_equipment_keeps_its_own_layout(self):
        write(self.data, "equipment/weapons/shield.json", "equipment", "a", "b")
        self.assertEqual(validate.check_collection_files(self.data), [])


if __name__ == "__main__":
    unittest.main()
