#!/usr/bin/env python3
"""Weapon families (GD_S17_14, docs/modules/weapons.md#weapon-families): a perk names a pistol, a
long gun, or a blunderbuss once, and a weapon's family is computed, never stored.

Run with:
    python -m unittest ruleset/scripts/test_weapon_families.py
"""

import json
import unittest
from pathlib import Path

DATA = Path(__file__).resolve().parent.parent / "data"
GUNS = "core:skill/guns"
FAMILY_PERKS = {
    "pistol": ["brace_of_pistols", "barrel_to_the_ribs", "hip_shot", "reversed_grip", "practiced_ramrod"],
    "long_gun": ["shoulder_brace", "ball_through_plate", "through_and_through"],
    "blunderbuss": ["tight_choke", "powder_kick", "wide_mouth", "breach_load"],
}


def families():
    path = DATA / "weapon_families" / "core.json"
    return {row["key"]: row for row in json.loads(path.read_text())["weapon_families"]} if path.exists() else {}


def features():
    return {row["key"]: row for row in json.loads((DATA / "features" / "core.json").read_text())["features"]}


def weapon_bases():
    return [json.loads(p.read_text()) for p in sorted((DATA / "equipment" / "bases" / "weapons").glob("*.json"))]


def family_of(weapon, rows):
    """The families a weapon belongs to, computed from its skill and properties."""
    carried = set(weapon.get("properties", []))
    return [
        key for key, row in rows.items()
        if weapon.get("skill") == row["skill"]
        and set(row.get("allow_properties", [])) <= carried
        and not set(row.get("deny_properties", [])) & carried
    ]


class TestWeaponFamilies(unittest.TestCase):
    def test_the_three_gun_families_exist(self):
        rows = families()
        self.assertEqual(sorted(rows), ["blunderbuss", "hand_crossbow", "heavy_crossbow", "long_gun", "pistol"])
        for key in ("blunderbuss", "long_gun", "pistol"):
            self.assertEqual(rows[key]["skill"], GUNS)

    def test_each_gun_perk_names_its_family_and_repeats_no_predicate(self):
        for family, perks in FAMILY_PERKS.items():
            for key in perks:
                with self.subTest(perk=key):
                    need = features()[key]["prerequisite"]["weapon"]
                    self.assertEqual(need, {"family": f"core:weapon_family/{family}"})

    def test_every_gun_is_in_exactly_one_family(self):
        rows = families()
        for base in weapon_bases():
            weapon = base["weapon"]
            if weapon.get("skill") == GUNS:
                with self.subTest(weapon=base["key"]):
                    self.assertEqual(len(family_of(weapon, rows)), 1)

    def test_the_flintlock_is_a_pistol_the_arquebus_a_long_gun_the_blunderbuss_a_blunderbuss(self):
        rows = families()
        by_key = {base["key"]: base["weapon"] for base in weapon_bases()}
        self.assertEqual(family_of(by_key["flintlock_pistol"], rows), ["pistol"])
        self.assertEqual(family_of(by_key["arquebus"], rows), ["long_gun"])
        self.assertEqual(family_of(by_key["blunderbuss"], rows), ["blunderbuss"])

    def test_no_weapon_row_stores_its_family(self):
        for base in weapon_bases():
            with self.subTest(weapon=base["key"]):
                self.assertNotIn("family", base)
                self.assertNotIn("family", base["weapon"])

    def test_the_bow_lines_keep_naming_a_skill(self):
        need = features()["full_draw"]["prerequisite"]["weapon"]
        self.assertIn("skill", need)
        self.assertNotIn("family", need)


if __name__ == "__main__":
    unittest.main()
