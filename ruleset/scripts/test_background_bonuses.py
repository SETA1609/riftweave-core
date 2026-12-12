"""Flat background bonuses (GD_S01_15, docs/modules/backgrounds.md#flat-bonuses): a background gives
flat bonuses to at least three skills, and there is no trained-skill choice anywhere."""

import json
import sys
import unittest
from pathlib import Path

import jsonschema

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import creation_reference  # noqa: E402
import kernel_reference  # noqa: E402
import validate  # noqa: E402

DATA = _SCRIPTS.parent / "data"
SCHEMAS = _SCRIPTS.parent / "schemas"
LEAST_BONUSES = 3
RETIRED = ("trained_skills", "trained_skill", "trained_skill_bonus")

DRAFT = {"name": "Brunna", "sex": "female", "race": "core:race/hill_dwarf",
         "points": {"str": 2, "per": 1, "end": 2, "int": 3, "wil": 0, "agi": 3, "cha": -3, "lck": 2},
         "background": "core:background/scout", "creation_perks": ["core:feature/small_frame"],
         "tag_skills": ["core:skill/survival", "core:skill/stealth", "core:skill/bows"]}


def _load(rel):
    return json.loads((DATA / rel).read_text())


def _words(value):
    """Every key of a JSON value, however deep."""
    if isinstance(value, dict):
        for key, inner in value.items():
            yield key
            yield from _words(inner)
    elif isinstance(value, list):
        for inner in value:
            yield from _words(inner)


class TestBackgrounds(unittest.TestCase):
    def test_every_background_gives_at_least_three_flat_bonuses(self):
        for row in _load("backgrounds/core.json")["backgrounds"]:
            self.assertGreaterEqual(len(row["skill_bonuses"]), LEAST_BONUSES, row["key"])

    def test_the_schema_refuses_fewer_than_three(self):
        store = validate.load_store()
        path = SCHEMAS / "background.schema.json"
        validator = validate.schema_validator(store[path.as_uri()], path.as_uri(), store)
        data = _load("backgrounds/core.json")
        self.assertIsNone(validate.first_schema_error(validator, data))
        data["backgrounds"][0]["skill_bonuses"] = data["backgrounds"][0]["skill_bonuses"][:2]
        error = validate.first_schema_error(validator, data)
        self.assertIsNotNone(error)
        self.assertIn("skill_bonuses", "/".join(map(str, error.absolute_path)))

    def test_no_data_or_schema_names_a_trained_skill(self):
        for rel in ("backgrounds/core.json", "builds/core.json", "progression/core.json"):
            self.assertFalse(set(RETIRED) & set(_words(_load(rel))), rel)
        for name in ("background", "build", "progression"):
            schema = json.loads((SCHEMAS / f"{name}.schema.json").read_text())
            self.assertFalse(set(RETIRED) & set(_words(schema)), name)


class TestCreation(unittest.TestCase):
    def test_a_background_gives_its_bonuses_and_nothing_else(self):
        result = creation_reference.run_check({"operation": "check", "draft": DRAFT})
        self.assertTrue(result["complete"], result["problems"])
        bonuses = {b["skill"].rsplit("/", 1)[-1]: b["bonus"] for b in _load("backgrounds/core.json")["backgrounds"][0]["skill_bonuses"]}
        bare = creation_reference.run_check({"operation": "check", "draft": {k: v for k, v in DRAFT.items() if k != "background"}})
        for skill, bonus in bonuses.items():
            self.assertEqual(result["skills"][skill], bare["skills"][skill] + bonus, skill)

    def test_a_draft_that_still_names_a_trained_skill_changes_nothing(self):
        plain = creation_reference.run_check({"operation": "check", "draft": DRAFT})
        named = creation_reference.run_check({"operation": "check", "draft": {**DRAFT, "trained_skill": "core:skill/bows"}})
        self.assertEqual(named["skills"], plain["skills"])
        self.assertEqual(named["problems"], plain["problems"])


class TestMonster(unittest.TestCase):
    ROW = {"attributes": {"str": 5, "agi": 5}, "level": 1}

    def test_a_monster_has_no_trained_skill(self):
        plain = kernel_reference.run_monster_sheet({"monster": self.ROW, "read_skills": ["blades"]})["skills"]
        named = kernel_reference.run_monster_sheet({"monster": {**self.ROW, "trained_skill": "core:skill/blades"}, "read_skills": ["blades"]})["skills"]
        self.assertEqual(named, plain)

    def test_the_validator_has_no_trained_skill_gate(self):
        self.assertFalse(hasattr(validate, "check_trained_skills"))


if __name__ == "__main__":
    unittest.main()
