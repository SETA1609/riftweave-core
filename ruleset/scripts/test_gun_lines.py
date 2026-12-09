#!/usr/bin/env python3
"""The three gun lines and the scatter property (GD_S17_08, docs/core/combat.md#scatter-weapons).

Run with:
    python -m unittest ruleset/scripts/test_gun_lines.py
"""

import json
import unittest
from pathlib import Path

DATA = Path(__file__).resolve().parent.parent / "data"
GUNS = "core:skill/guns"
LINE_MIN = 4
PISTOL, LONG_GUN, BLUNDERBUSS = "pistol", "long_gun", "blunderbuss"


def features():
    return {row["key"]: row for row in json.loads((DATA / "features" / "core.json").read_text())["features"]}


def weapon_of(row):
    return (row.get("prerequisite") or {}).get("weapon") or {}


def line(name):
    """A line's perks: those whose held-weapon prerequisite names it."""
    wanted = {
        PISTOL: lambda w: "light" in w.get("with_properties", []),
        LONG_GUN: lambda w: "two_handed" in w.get("with_properties", []) and "scatter" in w.get("without_properties", []),
        BLUNDERBUSS: lambda w: "scatter" in w.get("with_properties", []),
    }[name]
    return [row for row in features().values() if weapon_of(row).get("skill") == GUNS and wanted(weapon_of(row))]


class TestGunLines(unittest.TestCase):
    def test_each_gun_line_has_four_perks(self):
        rows = features()
        for name in (PISTOL, LONG_GUN, BLUNDERBUSS):
            with self.subTest(line=name):
                count = len(line(name)) + (1 if name == LONG_GUN and "still_hunter" in rows else 0)
                self.assertGreaterEqual(count, LINE_MIN)

    def test_the_named_perks_exist(self):
        keys = set(features())
        for key in ("brace_of_pistols", "barrel_to_the_ribs", "reversed_grip", "practiced_ramrod", "shoulder_brace", "ball_through_plate",
                    "through_and_through", "tight_choke", "powder_kick", "wide_mouth", "breach_load", "hot_loads"):
            self.assertIn(key, keys)

    def test_hip_shot_is_for_pistols_and_hot_loads_for_every_gun(self):
        rows = features()
        self.assertEqual(weapon_of(rows["hip_shot"]), {"skill": GUNS, "with_properties": ["light"]})
        self.assertEqual(weapon_of(rows["hot_loads"]), {})

    def test_ball_through_plate_has_three_tiers(self):
        self.assertEqual(features()["ball_through_plate"]["rank_levels"], [10, 16, 22])

    def test_only_the_blunderbuss_scatters(self):
        scatter = []
        for path in sorted((DATA / "equipment" / "bases" / "weapons").glob("*.json")):
            weapon = json.loads(path.read_text())["weapon"]
            if "scatter" in weapon.get("properties", []):
                scatter.append(path.stem)
        self.assertEqual(scatter, ["blunderbuss"])


if __name__ == "__main__":
    unittest.main()
