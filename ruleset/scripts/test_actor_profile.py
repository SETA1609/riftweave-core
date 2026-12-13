"""A stored actor keeps its race and its background (BE_S25_14, docs/core/state.md#the-stored-actor):
two optional typed refs, written by the creation flow and by build, kept by every command."""

import json
import re
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import creation_reference  # noqa: E402
import kernel_reference  # noqa: E402

CONTRACT = _SCRIPTS.parent.parent / "backend" / "contract" / "common.json"
FIELDS = {"race": "race", "background": "background"}
DRAFT = {"name": "Brunna", "sex": "female", "race": "core:race/hill_dwarf",
         "points": {"str": 2, "per": 1, "end": 2, "int": 3, "wil": 0, "agi": 3, "cha": -3, "lck": 2},
         "background": "core:background/scout", "creation_perks": ["core:feature/small_frame"],
         "tag_skills": ["core:skill/survival", "core:skill/stealth", "core:skill/bows"]}


def _stored_actor():
    return json.loads(CONTRACT.read_text())["definitions"]["stored_actor"]


class TestActorProfile(unittest.TestCase):
    def test_the_contract_gives_the_actor_both_fields_as_optional_refs(self):
        schema = _stored_actor()
        for field, category in FIELDS.items():
            with self.subTest(field=field):
                self.assertIn(field, schema["properties"])
                self.assertNotIn(field, schema.get("required", []), "a character made before has neither")
                self.assertIn(f"core:{category}/", schema["properties"][field]["pattern"])

    def test_each_pattern_takes_its_own_category_and_nothing_else(self):
        schema = _stored_actor()["properties"]
        race, background = (re.compile(schema[field]["pattern"]) for field in FIELDS)
        self.assertTrue(race.match("core:race/hill_dwarf"))
        self.assertTrue(background.match("core:background/scout"))
        for refused in ("hill_dwarf", "core:background/scout", "core:race/", "core:race/Hill Dwarf"):
            with self.subTest(refused=refused):
                self.assertFalse(race.match(refused))
        self.assertFalse(background.match("core:race/hill_dwarf"))

    def test_a_finished_draft_names_the_race_and_the_background_it_used(self):
        made = creation_reference.run_finish({"draft": DRAFT})["actor"]
        self.assertEqual(made["race"], DRAFT["race"])
        self.assertEqual(made["background"], DRAFT["background"])

    def test_a_stored_actor_keeps_both_through_the_command(self):
        actor = json.loads(json.dumps(
            next(v for v in json.loads((_SCRIPTS.parent / "tests/vectors/stored_actor.json").read_text())
                 if v["name"].startswith("round trip: an actor keeps the race"))["actor"]))
        self.assertEqual(kernel_reference.run_stored_actor({"actor": actor})["actor"], actor)
        del actor["race"], actor["background"]
        again = kernel_reference.run_stored_actor({"actor": actor})["actor"]
        self.assertNotIn("race", again)
        self.assertNotIn("background", again)

    def test_the_fields_come_after_sex_in_a_made_actor(self):
        keys = list(creation_reference.run_finish({"draft": DRAFT})["actor"])
        self.assertEqual(keys[:3], ["sex", "race", "background"])


if __name__ == "__main__":
    unittest.main()
