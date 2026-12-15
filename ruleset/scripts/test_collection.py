#!/usr/bin/env python3
"""A collection in many files (DE_S02_08, docs/core/data-model.md#a-collection-in-many-files).

Unit: the merge rule, on the cases in ruleset/tests/fixtures/collections/cases.json (the Go loader
runs the same cases, BE_S02_09). Integration: the directory reader and the gate on the real data
and on temporary ones. End to end: validate.py run on a copy of the ruleset with a collection split
in two, and with a repeated key.

Run with:
    python -m unittest ruleset/scripts/test_collection.py
"""

import json
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

import collection
import validate

RULESET = Path(__file__).resolve().parent.parent
DATA = RULESET / "data"
CASES = json.loads((RULESET / "tests" / "fixtures" / "collections" / "cases.json").read_text())

SCHEMA = "../../schemas/maneuver.schema.json"


def write(path, wrapper):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(wrapper, indent=2) + "\n")


class TestTheMergeRule(unittest.TestCase):
    def test_every_case_of_the_fixture(self):
        self.assertGreaterEqual(len(CASES), 15)
        for case in CASES:
            with self.subTest(case["name"]):
                files = [(f["name"], f["wrapper"]) for f in case["files"]]
                arguments = {"identity": case.get("identity", "key"), "replaces": frozenset(case.get("replaces", []))}
                expect = case["expect"]
                if "error" in expect:
                    with self.assertRaises(collection.CollectionError) as caught:
                        collection.merge_collection(files, case["array"], **arguments)
                    self.assertEqual(str(caught.exception), expect["error"])
                    continue
                rows = collection.merge_collection(files, case["array"], **arguments)
                self.assertEqual([row[arguments["identity"]] for row in rows], expect["keys"])
                if "labels" in expect:
                    self.assertEqual([row["label"] for row in rows], expect["labels"])

    def test_the_rows_are_the_rows_of_the_files_not_copies_of_a_new_shape(self):
        row = {"key": "goblin", "label": "Goblin", "nested": {"a": [1, 2]}}
        rows = collection.merge_collection([("a.json", {"monsters": [row]})], "monsters")
        self.assertEqual(rows, [row])

    def test_the_error_is_a_value_error(self):
        self.assertTrue(issubclass(collection.CollectionError, ValueError))


class TestTheDirectoryReader(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.dir = Path(self.tmp.name) / "monsters"
        self.addCleanup(self.tmp.cleanup)

    def test_files_are_the_json_files_in_name_order(self):
        for name in ("b.json", "a.json", "c.json"):
            write(self.dir / name, {"monsters": []})
        (self.dir / "notes.txt").write_text("x")
        (self.dir / "bases").mkdir()
        write(self.dir / "bases" / "dragon.json", {"monsters": []})
        self.assertEqual([p.name for p in collection.collection_files(self.dir)], ["a.json", "b.json", "c.json"])

    def test_a_missing_directory_has_no_files(self):
        self.assertEqual(collection.collection_files(self.dir / "nowhere"), [])

    def test_rows_across_files_in_name_order(self):
        write(self.dir / "b.json", {"monsters": [{"key": "orc"}]})
        write(self.dir / "a.json", {"monsters": [{"key": "goblin"}]})
        self.assertEqual([r["key"] for r in collection.collection_rows(self.dir, "monsters")], ["goblin", "orc"])

    def test_the_error_names_the_files_not_the_paths(self):
        write(self.dir / "a.json", {"monsters": [{"key": "goblin"}]})
        write(self.dir / "b.json", {"monsters": [{"key": "goblin"}]})
        with self.assertRaises(collection.CollectionError) as caught:
            collection.collection_rows(self.dir, "monsters")
        self.assertEqual(str(caught.exception), "monsters: key goblin is in both a.json and b.json")

    def test_a_file_that_is_not_json_is_an_error_naming_it(self):
        (self.dir).mkdir(parents=True)
        (self.dir / "a.json").write_text("{not json")
        with self.assertRaises(collection.CollectionError) as caught:
            collection.collection_rows(self.dir, "monsters")
        self.assertTrue(str(caught.exception).startswith("a.json: "))

    def test_one_core_file_reads_as_before(self):
        for name in ("monsters", "features", "spells", "effects", "maneuvers", "builds", "stances"):
            with self.subTest(name):
                core = json.loads((DATA / name / "core.json").read_text())[name]
                self.assertEqual(collection.collection_rows(DATA / name, name), core)


class TestTheGate(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.data = Path(self.tmp.name)
        self.addCleanup(self.tmp.cleanup)

    def test_the_real_data_passes(self):
        self.assertEqual(validate.check_collection_files(DATA), [])

    def test_a_key_in_two_files_of_one_collection_fails_once(self):
        write(self.data / "monsters" / "a.json", {"monsters": [{"key": "goblin"}]})
        write(self.data / "monsters" / "b.json", {"monsters": [{"key": "goblin"}]})
        self.assertEqual(validate.check_collection_files(self.data), ["monsters: key goblin is in both a.json and b.json"])

    def test_two_arrays_in_one_directory_are_two_collections(self):
        write(self.data / "monsters" / "core.json", {"monsters": [{"key": "goblin"}]})
        write(self.data / "monsters" / "templates.json", {"monster_templates": [{"key": "goblin"}]})
        self.assertEqual(validate.check_collection_files(self.data), [])

    def test_equipment_keys_are_per_file(self):
        write(self.data / "equipment" / "weapons.json", {"equipment": [{"key": "shield"}]})
        write(self.data / "equipment" / "armor.json", {"equipment": [{"key": "shield"}]})
        self.assertEqual(validate.check_collection_files(self.data), [])
        self.assertIn("equipment", validate.KEYED_PER_FILE)

    def test_a_bases_directory_is_not_a_collection_file(self):
        write(self.data / "monsters" / "core.json", {"monsters": [{"key": "goblin"}]})
        write(self.data / "monsters" / "bases" / "undead.json", {"monsters": [{"key": "goblin"}]})
        self.assertEqual(validate.check_collection_files(self.data), [])

    def test_one_problem_for_each_collection(self):
        for name in ("monsters", "spells"):
            write(self.data / name / "a.json", {name: [{"key": "x"}]})
            write(self.data / name / "b.json", {name: [{"key": "x"}]})
        self.assertEqual(
            sorted(validate.check_collection_files(self.data)),
            ["monsters: key x is in both a.json and b.json", "spells: key x is in both a.json and b.json"],
        )

    def test_a_file_that_is_not_an_object_is_left_to_the_schema_check(self):
        write(self.data / "monsters" / "a.json", [1, 2])
        write(self.data / "monsters" / "b.json", {"monsters": [{"key": "orc"}]})
        self.assertEqual(validate.check_collection_files(self.data), [])


class TestValidateOnACopyOfTheRuleset(unittest.TestCase):
    """End to end: validate.py as the CI runs it, on a copy of ruleset/ with the data changed."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.copy = Path(self.tmp.name) / "ruleset"
        shutil.copytree(RULESET, self.copy, ignore=shutil.ignore_patterns("__pycache__", "*.pyc"))

    def run_validate(self):
        return subprocess.run(
            [sys.executable, str(self.copy / "scripts" / "validate.py")], capture_output=True, text=True, cwd=self.tmp.name
        )

    def split(self, collection_name):
        path = self.copy / "data" / collection_name / "core.json"
        wrapper = json.loads(path.read_text())
        rows = wrapper[collection_name]
        half = len(rows) // 2
        self.assertTrue(0 < half < len(rows))
        write(self.copy / "data" / collection_name / "a.json", {**wrapper, collection_name: rows[:half]})
        write(self.copy / "data" / collection_name / "b.json", {**wrapper, collection_name: rows[half:]})
        path.unlink()

    def test_the_copy_passes_before_any_change(self):
        result = self.run_validate()
        self.assertEqual(result.returncode, 0, result.stdout[-800:] + result.stderr[-800:])

    def test_a_collection_split_in_two_files_still_validates(self):
        for name in ("maneuvers", "builds"):
            with self.subTest(name):
                self.setUp()
                self.split(name)
                result = self.run_validate()
                self.assertEqual(result.returncode, 0, result.stdout[-1200:] + result.stderr[-1200:])

    def test_a_repeated_key_across_files_fails_and_names_both(self):
        path = self.copy / "data" / "maneuvers" / "core.json"
        wrapper = json.loads(path.read_text())
        row = wrapper["maneuvers"][0]
        write(self.copy / "data" / "maneuvers" / "extra.json", {"$schema": wrapper["$schema"], "maneuvers": [row]})
        result = self.run_validate()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(f"maneuvers: key {row['key']} is in both core.json and extra.json", result.stdout + result.stderr)



class MonsterRowsTest(unittest.TestCase):
    """DE_S02_13: one helper reads the monsters, and no script names the file."""

    def test_monster_rows_are_the_rows_of_the_monsters_directory(self):
        rows = collection.monster_rows(DATA)
        merged = collection.collection_rows(DATA / "monsters", "monsters")
        self.assertEqual(rows, merged)
        self.assertGreater(len(rows), 50)
        self.assertEqual(len({row["key"] for row in rows}), len(rows))

    def test_monster_rows_merge_every_file_of_a_split_directory(self):
        with tempfile.TemporaryDirectory() as directory:
            monsters = Path(directory) / "monsters"
            monsters.mkdir()
            for name, keys in (("b.json", ["c", "d"]), ("a.json", ["a", "b"])):
                (monsters / name).write_text(json.dumps({"$schema": "x", "monsters": [{"key": key} for key in keys]}))
            (monsters / "templates.json").write_text(json.dumps({"monster_templates": [{"key": "t"}]}))
            self.assertEqual([row["key"] for row in collection.monster_rows(Path(directory))], ["a", "b", "c", "d"])

    def test_no_script_names_the_one_monsters_file(self):
        needle_path = "monsters" + "/" + "core.json"
        needle_join = '"monsters" / "core.json"'
        for path in sorted(Path(__file__).resolve().parent.glob("*.py")):
            if path.name == Path(__file__).name:  # this file writes a core.json into a temporary copy
                continue
            text = path.read_text()
            with self.subTest(path.name):
                self.assertNotIn(needle_path, text)
                self.assertNotIn(needle_join, text)


if __name__ == "__main__":
    unittest.main()
