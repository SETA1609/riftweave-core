#!/usr/bin/env python3
"""GD_S04_05: a build names the race it was made for, and is checked with that race.

Run with:
    python -m unittest ruleset/scripts/test_build_races.py
"""

import copy
import json
import sys
import unittest
from enum import StrEnum
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import ancestry_reference  # noqa: E402
import build_reference  # noqa: E402

DATA = _SCRIPTS.parent / "data"
SCHEMAS = _SCRIPTS.parent / "schemas"


class Role(StrEnum):
    STANDALONE = "standalone"
    SUBRACE = "subrace"
    KIN = "kin"


PLAYABLE = {Role.STANDALONE, Role.SUBRACE, Role.KIN}
HUMAN = "human"
RACE_REF = "core:race/"


def builds():
    return json.loads((DATA / "builds" / "core.json").read_text())["builds"]


def races():
    return {row["key"]: row for row in json.loads((DATA / "races" / "core.json").read_text())["races"]}


def raced():
    return [build for build in builds() if build.get("race")]


def key(ref):
    return ref.rsplit("/", 1)[-1]


class BuildRaces(unittest.TestCase):
    def test_the_schema_has_an_optional_race_ref(self):
        schema = json.loads((SCHEMAS / "build.schema.json").read_text())
        text = json.dumps(schema)
        self.assertIn('"race"', text)
        definition = next(iter(schema["definitions"].values())) if "definitions" in schema else {}
        self.assertNotIn("race", definition.get("required", []))

    def test_at_least_four_builds_name_four_different_non_human_races(self):
        chosen = {key(build["race"]) for build in raced()}
        self.assertGreaterEqual(len(raced()), 4)
        self.assertGreaterEqual(len(chosen), 4)
        self.assertNotIn(HUMAN, chosen)

    def test_each_named_race_is_a_playable_race(self):
        rows = races()
        for build in raced():
            with self.subTest(build=build["key"]):
                self.assertTrue(build["race"].startswith(RACE_REF))
                self.assertIn(key(build["race"]), rows)
                self.assertIn(rows[key(build["race"])]["lineage"]["role"], PLAYABLE)

    def test_each_raced_build_reaches_level_30_with_its_race(self):
        for build in raced():
            with self.subTest(build=build["key"], race=build["race"]):
                problems, sheet = build_reference.play(build)
                self.assertEqual(problems, [])
                self.assertEqual(sheet["level"], 30)

    def test_a_build_with_no_race_is_unchanged(self):
        for build in builds():
            if build.get("race"):
                continue
            with self.subTest(build=build["key"]):
                self.assertEqual(build_reference.attributes_with_race(build), build_reference.attributes_after_creation(build))

    def test_the_race_adds_its_attribute_modifiers_and_its_parents(self):
        for build in raced():
            with self.subTest(build=build["key"]):
                expected = build_reference.attributes_after_creation(build)
                for modifier in ancestry_reference.race_modifiers(key(build["race"])):
                    if modifier["target"] in build_reference.ABILITIES and modifier["operation"] == "add":
                        expected[modifier["target"]] += modifier["value"]
                self.assertEqual(build_reference.attributes_with_race(build), expected)

    def test_a_race_that_breaks_a_build_is_reported_with_that_race(self):
        # A hill dwarf two-handed fighter stops early: follow_up needs AGI 5 (the BE_S07_05 prototype).
        base = next(build for build in builds() if build["key"] == "two_handed")
        broken = copy.deepcopy(base) | {"race": RACE_REF + "hill_dwarf"}
        problems, _sheet = build_reference.play(broken)
        self.assertTrue(problems)

    def test_an_unknown_or_template_race_is_a_problem_not_a_crash(self):
        base = next(build for build in builds() if build["key"] == "two_handed")
        for name in ("no_such_race", "beastman", "elf"):
            with self.subTest(race=name):
                problems, _sheet = build_reference.play(copy.deepcopy(base) | {"race": RACE_REF + name})
                self.assertTrue(any(name in problem for problem in problems), problems)


if __name__ == "__main__":
    unittest.main()
