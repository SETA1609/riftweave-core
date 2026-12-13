#!/usr/bin/env python3
"""The crossbow and thrown-weapon perk lines (GD_S17_09): a hand crossbow line, a heavy crossbow line,
and a thrower's line, with the weapon families the crossbow lines name.

Run with:
    python -m unittest ruleset/scripts/test_crossbow_thrown_lines.py
"""

import json
import unittest
from pathlib import Path

DATA = Path(__file__).resolve().parent.parent / "data"
HAND, HEAVY = "core:weapon_family/hand_crossbow", "core:weapon_family/heavy_crossbow"
HAND_LINE = ["lever_cock", "shield_rest", "bolt_and_board"]
HEAVY_LINE = ["windlass_draw", "quarrel_through_mail", "wide_burst", "magazine_drill"]
THROWN_LINE = ["hand_to_throw", "knife_fan", "thrown_mastery", "skipping_edge", "lobbing_arm", "short_fuse", "long_throw"]


def features():
    return {row["key"]: row for row in json.loads((DATA / "features" / "core.json").read_text())["features"]}


def families():
    return {row["key"]: row for row in json.loads((DATA / "weapon_families" / "core.json").read_text())["weapon_families"]}


def need(key):
    return features()[key]["prerequisite"]


def requires_perk(key, other):
    return any(entry["perk"].endswith("/" + other) for entry in need(key)["perks"])


class TestTheCrossbowFamilies(unittest.TestCase):
    def test_the_two_crossbow_families_exist(self):
        rows = families()
        self.assertEqual((rows["hand_crossbow"]["skill"], rows["hand_crossbow"]["allow_properties"]), ("core:skill/crossbows", ["light"]))
        self.assertEqual((rows["heavy_crossbow"]["skill"], rows["heavy_crossbow"]["allow_properties"]), ("core:skill/crossbows", ["two_handed"]))

    def test_every_crossbow_is_in_exactly_one_family(self):
        rows = families()
        for path in sorted((DATA / "equipment" / "bases" / "weapons").glob("*.json")):
            weapon = json.loads(path.read_text())["weapon"]
            if weapon["skill"] != "core:skill/crossbows":
                continue
            carried = set(weapon["properties"])
            fitting = [key for key, row in rows.items() if row["skill"] == weapon["skill"] and set(row.get("allow_properties", [])) <= carried and not set(row.get("deny_properties", [])) & carried]
            with self.subTest(weapon=path.stem):
                self.assertEqual(len(fitting), 1)


class TestTheLines(unittest.TestCase):
    def test_the_named_perks_exist(self):
        rows = features()
        for key in HAND_LINE + HEAVY_LINE + THROWN_LINE:
            self.assertIn(key, rows)

    def test_each_crossbow_line_has_three_perks_and_the_thrown_line_six(self):
        self.assertGreaterEqual(len(HAND_LINE), 3)
        self.assertGreaterEqual(len(HEAVY_LINE), 3)
        self.assertGreaterEqual(len(THROWN_LINE), 6)

    def test_the_crossbow_perks_name_their_family_and_repeat_no_predicate(self):
        for key in HAND_LINE:
            self.assertEqual(need(key)["weapon"], {"family": HAND}, key)
        for key in HEAVY_LINE:
            self.assertEqual(need(key)["weapon"], {"family": HEAVY}, key)

    def test_the_levels_are_the_issues(self):
        levels = {"lever_cock": 4, "shield_rest": 10, "bolt_and_board": 16, "windlass_draw": 6, "wide_burst": 14, "magazine_drill": 12,
                  "hand_to_throw": 4, "knife_fan": 8, "thrown_mastery": 12, "skipping_edge": 14, "lobbing_arm": 6, "long_throw": 18}
        for key, level in levels.items():
            with self.subTest(perk=key):
                self.assertEqual(need(key)["level"], level)

    def test_the_tiered_perks_have_their_ranks_and_levels(self):
        rows = features()
        self.assertEqual((rows["quarrel_through_mail"]["ranks"], rows["quarrel_through_mail"]["rank_levels"]), (3, [10, 16, 22]))
        self.assertEqual((rows["short_fuse"]["ranks"], rows["short_fuse"]["rank_levels"]), (2, [10, 16]))
        self.assertEqual(rows["quarrel_through_mail"]["rank_values"]["crossbow_armor_ignore"], [25, 50, 75])

    def test_the_chains_need_their_first_perk(self):
        for key, first in (("bolt_and_board", "lever_cock"), ("wide_burst", "windlass_draw"), ("knife_fan", "hand_to_throw"),
                           ("skipping_edge", "knife_fan"), ("short_fuse", "lobbing_arm")):
            with self.subTest(perk=key):
                self.assertTrue(requires_perk(key, first))

    def test_knife_fan_is_unlocked_by_its_perk(self):
        self.assertEqual(features()["knife_fan"]["unlocks"], ["core:maneuver/knife_fan"])
        maneuver = {row["key"]: row for row in json.loads((DATA / "maneuvers" / "core.json").read_text())["maneuvers"]}["knife_fan"]
        self.assertEqual((maneuver["ap"], maneuver["attack"], maneuver["strikes"], maneuver["rounds"]), (1, -20, 3, 3))
        self.assertEqual(maneuver["loadouts"], ["light_thrown"])

    def test_lobbing_arm_and_windlass_draw_grant_the_flags_the_core_reads(self):
        rows = features()
        self.assertIn("lobbing_arm", {m["target"] for m in rows["lobbing_arm"]["modifiers"]})
        self.assertIn("windlass_draw", {m["target"] for m in rows["windlass_draw"]["modifiers"]})


if __name__ == "__main__":
    unittest.main()
