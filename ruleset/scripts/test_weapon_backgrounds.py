"""A background for every weapon skill (GD_S01_16, docs/modules/backgrounds.md#flat-bonuses): with no
trained skill, a player who wants a weapon takes a background that raises it."""

import json
import subprocess
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import creation_reference  # noqa: E402

DATA = _SCRIPTS.parent / "data"
SKILL = "core:skill/"
LEAST_BONUSES = 3
WEAPON_SKILLS = ("blades", "blunt", "piercing", "unarmed", "shields", "bows", "crossbows", "guns", "throwing_weapons")

# key: (category, [(skill, bonus), ...]); the main weapon skill comes first (docs/modules/backgrounds.md).
NEW = {
    "pit_fighter": ("military", [("unarmed", 12), ("athletics", 10), ("intimidation", 8)]),
    "town_watch": ("military", [("blunt", 12), ("shields", 10), ("investigation", 8)]),
    "gunner": ("military", [("guns", 12), ("engineering", 10), ("repair", 8)]),
    "caravan_guard": ("military", [("crossbows", 12), ("animal_handling", 10), ("survival", 8)]),
    "knife_thrower": ("criminal", [("throwing_weapons", 12), ("sleight_of_hand", 10), ("athletics", 8)]),
    "duellist": ("military", [("piercing", 12), ("deception", 10), ("insight", 8)]),
}
FIELDS = ("key", "label", "description", "category", "skill_bonuses", "starting_equipment", "suggested_tag_skills", "source", "starting_spells")
BASELINE = "noble_scion"  # raises no weapon skill, so the difference is the new background's bonus
DRAFT = {"name": "Brunna", "sex": "female", "race": "core:race/hill_dwarf",
         "points": {"str": 2, "per": 1, "end": 2, "int": 3, "wil": 0, "agi": 3, "cha": -3, "lck": 2},
         "background": "core:background/scout", "creation_perks": ["core:feature/small_frame"],
         "tag_skills": ["core:skill/survival", "core:skill/stealth", "core:skill/bows"]}


def _rows(rel, collection):
    return {row["key"]: row for row in json.loads((DATA / rel).read_text())[collection]}


BACKGROUNDS = _rows("backgrounds/core.json", "backgrounds")
SKILLS = _rows("skills/core.json", "skills")


def _weapon_skills():
    """The skill of every weapon item: the bases that are items (and their key), by key."""
    skills = {}
    for path in (DATA / "equipment/bases/weapons").glob("*.json"):
        row = json.loads(path.read_text())
        if row.get("is_item") and "weapon" in row:
            skills[row["key"]] = row["weapon"]["skill"]
    return skills


class TestNewBackgrounds(unittest.TestCase):
    def test_each_new_background_has_its_category_and_its_three_bonuses(self):
        for key, (category, bonuses) in NEW.items():
            with self.subTest(key=key):
                row = BACKGROUNDS[key]
                self.assertEqual(row["category"], category)
                self.assertEqual([(b["skill"], b["bonus"]) for b in row["skill_bonuses"]], [(SKILL + s, n) for s, n in bonuses])

    def test_each_has_a_label_a_description_a_source_and_the_fields_of_the_others(self):
        for key in NEW:
            with self.subTest(key=key):
                row = BACKGROUNDS[key]
                self.assertTrue(row["label"] and len(row["description"]) > 30)
                self.assertLessEqual(set(FIELDS), set(row), "the fields every background has")

    def test_the_suggested_tag_skills_are_its_bonus_skills_and_there_are_three(self):
        for key, (_, bonuses) in NEW.items():
            with self.subTest(key=key):
                self.assertEqual(BACKGROUNDS[key]["suggested_tag_skills"], [SKILL + s for s, _ in bonuses])

    def test_the_starting_equipment_holds_a_weapon_of_the_main_skill(self):
        skills = _weapon_skills()
        for key, (_, bonuses) in NEW.items():
            with self.subTest(key=key):
                items = [e["item"].split("/")[1] for e in BACKGROUNDS[key]["starting_equipment"] if e["item"].startswith("core:weapon/")]
                self.assertTrue(items, "a weapon")
                self.assertIn(SKILL + bonuses[0][0], {skills.get(item) for item in items})

    def test_a_new_background_gives_what_a_draft_reads_over_one_that_raises_no_weapon(self):
        for key, (_, bonuses) in NEW.items():
            plain = creation_reference.run_check({"draft": {**DRAFT, "background": "core:background/" + BASELINE}})["skills"]
            made = creation_reference.run_check({"draft": {**DRAFT, "background": "core:background/" + key}})["skills"]
            with self.subTest(key=key):
                skill, bonus = bonuses[0]
                self.assertEqual(made[skill] - plain[skill], bonus)


class TestEveryWeaponSkillHasABackground(unittest.TestCase):
    def test_every_combat_weapon_skill_is_raised_by_at_least_one_background(self):
        raised = {b["skill"].split("/")[1] for row in BACKGROUNDS.values() for b in row["skill_bonuses"]}
        for skill in WEAPON_SKILLS:
            with self.subTest(skill=skill):
                self.assertIn(skill, raised)
                self.assertIn(skill, SKILLS)

    def test_every_background_has_at_least_three_bonuses_and_no_bonus_repeats_a_skill(self):
        for key, row in BACKGROUNDS.items():
            with self.subTest(key=key):
                skills = [b["skill"] for b in row["skill_bonuses"]]
                self.assertGreaterEqual(len(skills), LEAST_BONUSES)
                self.assertEqual(len(skills), len(set(skills)))

    def test_the_new_keys_are_new_and_the_old_eight_are_kept(self):
        self.assertEqual(len(BACKGROUNDS), 8 + len(NEW))
        for key in ("scout", "former_soldier", "hedge_witch", "street_urchin", "noble_scion", "arcane_apprentice", "wilderness_hunter", "itinerant_priest"):
            self.assertIn(key, BACKGROUNDS)

    def test_the_whole_ruleset_validates_with_them(self):
        done = subprocess.run([sys.executable, str(_SCRIPTS / "validate.py")], capture_output=True, text=True)
        self.assertEqual(done.returncode, 0, done.stdout[-800:] + done.stderr[-400:])


if __name__ == "__main__":
    unittest.main()
