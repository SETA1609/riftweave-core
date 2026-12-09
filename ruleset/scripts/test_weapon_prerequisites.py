#!/usr/bin/env python3
"""The held-weapon prerequisite (GD_S17_07, docs/core/progression.md#perks) and the bow lines.

Run with:
    python -m unittest ruleset/scripts/test_weapon_prerequisites.py
"""

import json
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import validate  # noqa: E402

FEATURES = _SCRIPTS.parent / "data" / "features" / "core.json"
BOWS = "core:skill/bows"
HEAVY = "heavy"
FIRST_LEVEL, LAST_LEVEL, LINE_MIN = 4, 24, 5

BOW = {"skill": BOWS, "properties": ["ammunition", "two_handed"]}
LONGBOW = {"skill": BOWS, "properties": ["ammunition", HEAVY, "two_handed"]}


def perk(key, weapon):
    return {"key": key, "type": "perk", "prerequisite": {"weapon": weapon}}


def features():
    return json.loads(FEATURES.read_text())["features"]


def weapon_of(row):
    return (row.get("prerequisite") or {}).get("weapon") or {}


def line(wanted_with):
    """The bow perks of one line: those that need heavy (the longbow) or need it absent."""
    rows = []
    for row in features():
        weapon = weapon_of(row)
        if weapon.get("skill") != BOWS:
            continue
        if wanted_with and HEAVY in weapon.get("with_properties", []):
            rows.append(row)
        if not wanted_with and HEAVY in weapon.get("without_properties", []):
            rows.append(row)
    return rows


class TestWeaponPrerequisiteCheck(unittest.TestCase):
    def test_a_property_a_weapon_of_the_skill_carries_passes(self):
        rows = [perk("a", {"skill": BOWS, "with_properties": [HEAVY]}), perk("b", {"skill": BOWS, "without_properties": [HEAVY]})]
        self.assertEqual(validate.check_weapon_prerequisites(rows, [BOW, LONGBOW]), [])

    def test_a_property_no_weapon_of_the_skill_carries_is_reported(self):
        rows = [perk("a", {"skill": BOWS, "with_properties": [HEAVY]})]
        errors = validate.check_weapon_prerequisites(rows, [BOW])
        self.assertEqual(len(errors), 1, errors)
        self.assertIn("'a'", errors[0])
        self.assertIn(HEAVY, errors[0])

    def test_a_skill_no_weapon_uses_is_reported(self):
        rows = [perk("a", {"skill": "core:skill/guns", "with_properties": [HEAVY]})]
        self.assertEqual(len(validate.check_weapon_prerequisites(rows, [BOW, LONGBOW])), 1)

    def test_without_every_weapon_carrying_it_is_reported(self):
        rows = [perk("a", {"skill": BOWS, "without_properties": [HEAVY]})]
        self.assertEqual(len(validate.check_weapon_prerequisites(rows, [LONGBOW])), 1)

    def test_the_real_data_passes(self):
        self.assertEqual(validate.check_weapon_prerequisites(features(), validate.collect_weapons(), validate.collect_weapon_families()), [])


class TestBowLines(unittest.TestCase):
    def test_each_bow_line_has_five_perks_from_level_4_to_24(self):
        for name, wanted in (("longbow", True), ("shortbow", False)):
            with self.subTest(line=name):
                rows = line(wanted)
                levels = [(row.get("rank_levels") or [row["prerequisite"].get("level", 1)])[0] for row in rows]
                self.assertGreaterEqual(len(rows), LINE_MIN)
                self.assertEqual(min(levels), FIRST_LEVEL)
                self.assertEqual(max(levels), LAST_LEVEL)

    def test_the_named_perks_exist(self):
        keys = {row["key"] for row in features()}
        for key in ("full_draw", "bodkin_point", "arrow_storm", "far_mark", "heart_seeker", "loose_and_step", "quick_nock", "parting_shot", "running_archer", "three_on_the_string"):
            self.assertIn(key, keys)

    def test_bodkin_point_has_three_tiers_and_two_on_the_string_two(self):
        rows = {row["key"]: row for row in features()}
        self.assertEqual(rows["bodkin_point"]["rank_levels"], [8, 14, 20])
        self.assertEqual(rows["two_on_the_string"]["rank_levels"], [6, 12])

    def test_the_shared_bow_perks_need_no_weapon(self):
        rows = {row["key"]: row for row in features()}
        for key in ("gap_finder", "steady_aim", "sniper", "still_hunter"):
            self.assertEqual(weapon_of(rows[key]), {})


if __name__ == "__main__":
    unittest.main()
