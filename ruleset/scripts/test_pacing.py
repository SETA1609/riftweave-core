#!/usr/bin/env python3
"""Skill pacing (GD_S01_04): a main skill does not reach the cap before level 15.

Run with:
    python -m unittest ruleset/scripts/test_pacing.py
"""

import json
import sys
import unittest
from enum import StrEnum
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import pacing  # noqa: E402

ROOT = _SCRIPTS.parent.parent
PROGRESSION = ROOT / "ruleset" / "data" / "progression" / "core.json"
REPORT = ROOT / "docs" / "playtests" / "report.json"
RECORD = ROOT / "docs" / "decisions" / "GD_S01_04_skill-damage-pacing.md"
PROGRESSION_DOC = ROOT / "docs" / "core" / "progression.md"
LATEST_CAP_LEVEL = 15
MAX_FLED_SHARE = 0.25
MAX_ROUNDS = 12


class Build(StrEnum):
    BLACK_ORANGE = "caster_black_orange"
    BLUE_GREEN = "caster_blue_green"
    RED = "caster_red"
    WHITE_VIOLET = "caster_white_violet"
    YELLOW_INDIGO = "caster_yellow_indigo"
    SPELLBLADE = "hybrid_blades_red"
    BLADES = "melee_blades"
    BOWS = "ranged_bows"


class Skill(StrEnum):
    BLACK_MAGIC = "black_magic"
    ORANGE_MAGIC = "orange_magic"
    BLUE_MAGIC = "blue_magic"
    GREEN_MAGIC = "green_magic"
    RED_MAGIC = "red_magic"
    WHITE_MAGIC = "white_magic"
    VIOLET_MAGIC = "violet_magic"
    YELLOW_MAGIC = "yellow_magic"
    INDIGO_MAGIC = "indigo_magic"
    BLADES = "blades"
    BOWS = "bows"


MAIN_SKILLS = {
    Build.BLACK_ORANGE: (Skill.BLACK_MAGIC, Skill.ORANGE_MAGIC),
    Build.BLUE_GREEN: (Skill.BLUE_MAGIC, Skill.GREEN_MAGIC),
    Build.RED: (Skill.RED_MAGIC,),
    Build.WHITE_VIOLET: (Skill.WHITE_MAGIC, Skill.VIOLET_MAGIC),
    Build.YELLOW_INDIGO: (Skill.YELLOW_MAGIC, Skill.INDIGO_MAGIC),
    Build.SPELLBLADE: (Skill.BLADES, Skill.RED_MAGIC),
    Build.BLADES: (Skill.BLADES,),
    Build.BOWS: (Skill.BOWS,),
}
WEAPON_BUILDS = (Build.BLADES, Build.BOWS)


def formula(operation, *arguments):
    return {"operation": operation, "arguments": list(arguments)}


def literal(value):
    return {"literal": value}


# start 5 + 2 x attribute, pool 5 + 2 x INT + luck, a tag rating costs 1, a normal rating 2.
SYNTHETIC = {
    "start_level": 1,
    "max_level": 30,
    "skill_cap": 100,
    "skill_start": formula("add", literal(5), formula("multiply", literal(2), {"variable": "attribute"})),
    "skill_points": formula("add", literal(5), formula("multiply", {"attribute": "int"}, literal(2)), {"variable": "luck_roll"}),
    "skill_cost": {"normal": 2, "tag": 1},
}
BUYER = {"attribute": 5, "intelligence": 5, "luck": 2}  # start 15, pool 17


def real_progression():
    return json.loads(PROGRESSION.read_text())["progression"]


class TestModel(unittest.TestCase):
    def test_level_one_is_the_start(self):
        self.assertEqual(pacing.skill_at_level(SYNTHETIC, 1, tag=True, **BUYER), 15)

    def test_a_tag_level_up_buys_one_rating_a_point(self):
        self.assertEqual(pacing.skill_at_level(SYNTHETIC, 2, tag=True, **BUYER), 32)
        self.assertEqual(pacing.skill_at_level(SYNTHETIC, 5, tag=True, **BUYER), 83)

    def test_a_normal_level_up_buys_one_rating_for_two_points(self):
        self.assertEqual(pacing.skill_at_level(SYNTHETIC, 2, tag=False, **BUYER), 23)

    def test_the_cap_stops_it(self):
        self.assertEqual(pacing.skill_at_level(SYNTHETIC, 6, tag=True, **BUYER), 100)
        self.assertEqual(pacing.skill_at_level(SYNTHETIC, 30, tag=True, **BUYER), 100)

    def test_cap_level(self):
        self.assertEqual(pacing.cap_level(SYNTHETIC, tag=True, **BUYER), 6)
        self.assertEqual(pacing.cap_level(SYNTHETIC, tag=False, **BUYER), 11)  # 17 points a level, 2 a rating, the odd point carried

    def test_a_skill_that_never_gets_there_has_no_cap_level(self):
        slow = {**SYNTHETIC, "skill_cap": 10000}
        self.assertIsNone(pacing.cap_level(slow, tag=True, **BUYER))


class TestData(unittest.TestCase):
    def test_a_tag_skill_is_not_capped_before_level_15(self):
        got = pacing.cap_level(real_progression(), attribute=6, intelligence=6, luck=2, tag=True)
        self.assertTrue(got is None or got >= LATEST_CAP_LEVEL, f"capped at level {got}")


class TestReport(unittest.TestCase):
    def setUp(self):
        self.builds = json.loads(REPORT.read_text())["builds"]

    def test_no_main_skill_is_capped_before_level_15(self):
        for build, skills in MAIN_SKILLS.items():
            for skill in skills:
                with self.subTest(build=build, skill=skill):
                    capped = self.builds[build]["capped_at"].get(skill)
                    self.assertTrue(capped is None or capped >= LATEST_CAP_LEVEL, f"capped at level {capped}")

    def test_a_weapon_build_ends_its_fights_within_the_rounds(self):
        """A fled fight is one past 12 rounds (docs/playtests/README.md); a quarter at most."""
        for build in WEAPON_BUILDS:
            fights = self.builds[build]["fights"]
            share = fights["fled"] / (fights["won"] + fights["lost"] + fights["fled"])
            with self.subTest(build=build, max_rounds=MAX_ROUNDS):
                self.assertLessEqual(share, MAX_FLED_SHARE)


class TestDocs(unittest.TestCase):
    def test_the_decision_record_says_what_changed(self):
        self.assertTrue(RECORD.is_file(), f"{RECORD.relative_to(ROOT)} is missing")
        self.assertIn("**Decision:**", RECORD.read_text())

    def test_progression_says_the_pacing(self):
        self.assertIn("## Pacing", PROGRESSION_DOC.read_text())


if __name__ == "__main__":
    unittest.main()
