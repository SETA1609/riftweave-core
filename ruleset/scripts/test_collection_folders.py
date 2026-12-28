#!/usr/bin/env python3
"""A collection's rows may sit in folders inside its directory, one row per file (DE_S00_67,
docs/core/data-model.md#a-collection-in-many-files).

Run with:
    python -m unittest ruleset/scripts/test_collection_folders.py
"""

import json
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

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


class TestTheSchemaOfADeeperFile(Temporary):
    def put(self, relative, schema, key):
        path = self.data / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps({"$schema": schema, "monsters": [{"key": key}]}) + "\n")

    def test_a_longer_path_to_the_same_schema_is_the_same_schema(self):
        self.put("monsters/templates_one.json", "../../schemas/monster.schema.json", "goblin")
        self.put("monsters/undead/skeleton.json", "../../../schemas/monster.schema.json", "skeleton")
        self.assertEqual(self.keys(), ["goblin", "skeleton"])

    def test_another_schema_is_still_refused(self):
        self.put("monsters/beast/wolf.json", "../../../schemas/monster.schema.json", "wolf")
        self.put("monsters/undead/skeleton.json", "../../../schemas/spell.schema.json", "skeleton")
        with self.assertRaises(collection.CollectionError) as caught:
            self.keys()
        self.assertEqual(str(caught.exception), "undead/skeleton.json: $schema differs from beast/wolf.json")


class TestABaseInAnotherFolder(Temporary):
    def test_a_file_in_a_folder_resolves_against_the_whole_collection(self):
        write(self.data, "monsters/beast/dog.json", "monsters", "dog")
        write(self.data, "monsters/undead/hound.json", "monsters", "hound")
        fp = self.data / "monsters" / "undead" / "hound.json"
        data = json.loads(fp.read_text())
        seen = []
        with mock.patch.object(validate, "DATA_DIR", self.data):
            validate._resolve_in_collection(fp, data, "monsters", lambda whole, errors: seen.append([row["key"] for row in whole["monsters"]]), [])
        self.assertEqual(seen, [["dog", "hound"]])
        self.assertEqual([row["key"] for row in data["monsters"]], ["hound"])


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
        write(self.data, "monsters/many.json", "monsters", "goblin", "orc")
        self.assertEqual(validate.check_collection_files(self.data), [])

    def test_equipment_keeps_its_own_layout(self):
        write(self.data, "equipment/weapons/shield.json", "equipment", "a", "b")
        self.assertEqual(validate.check_collection_files(self.data), [])

class TestTheRulesetWithOneMonsterPerFile(unittest.TestCase):
    def test_validate_passes_with_two_families_split_into_folders(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder) / "ruleset"
            shutil.copytree(Path(__file__).resolve().parent.parent, root, ignore=shutil.ignore_patterns("__pycache__"))
            monsters = root / "data" / "monsters"
            for family in ("undead", "beast"):
                whole = monsters / f"{family}.json"
                if not whole.exists():
                    continue
                (monsters / family).mkdir(exist_ok=True)
                for row in json.loads(whole.read_text())["monsters"]:
                    wrapper = {"$schema": "../../../schemas/monster.schema.json", "monsters": [row]}
                    (monsters / family / f"{row['key']}.json").write_text(json.dumps(wrapper) + "\n")
                whole.unlink()
            done = subprocess.run([sys.executable, str(root / "scripts" / "validate.py")], capture_output=True, text=True)
            self.assertEqual(done.returncode, 0, done.stdout[-3000:] + done.stderr[-3000:])


if __name__ == "__main__":
    unittest.main()
