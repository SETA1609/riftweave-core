#!/usr/bin/env python3
"""The level 1 driver plays the rules (QA_S01_07): AP by the loadout table, casts through the
pipeline, monsters as written, characters as made, two encounters against the pass band.

Run with:
    python -m unittest ruleset/scripts/test_driver_plays_the_rules.py
"""

import json
import sys
import tempfile
import unittest
from enum import StrEnum
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import level_one  # noqa: E402
from level_one import Encounter, Role  # noqa: E402

ROOT = _SCRIPTS.parent.parent
DATA = _SCRIPTS.parent / "data"
BINARY = ROOT / "cache" / "riftweave"
RECORD = ROOT / "docs" / "decisions" / "QA_S01_07_driver-plays-the-rules.md"
README = ROOT / "docs" / "playtests" / "README.md"
DAMAGE_FORCE = ("core:effect/damage_force", 6)


class Loadout(StrEnum):
    LIGHT = "light"
    ONE_HANDED = "one_handed"
    TWO_HANDED = "two_handed"
    EMPTY = "empty"
    LIGHT_WEAPON = "light_weapon"
    ONE_HANDED_WEAPON = "one_handed_weapon"


class Group(StrEnum):
    MELEE = "melee"
    RANGED = "ranged"
    MAGIC = "magic"


def builds():
    return {row["key"]: row for row in json.loads((DATA / "builds" / "core.json").read_text())["builds"]}


class TestApAndLoadout(unittest.TestCase):
    def test_a_light_weapon_alone_is_the_light_weapon_row(self):
        row = level_one.loadout_row([Loadout.LIGHT], [Loadout.EMPTY])
        self.assertEqual((row["key"], row["ap"]), (Loadout.LIGHT_WEAPON, 2))

    def test_a_one_handed_weapon_costs_three(self):
        row = level_one.loadout_row([Loadout.ONE_HANDED], [Loadout.EMPTY])
        self.assertEqual((row["key"], row["ap"]), (Loadout.ONE_HANDED_WEAPON, 3))

    def test_a_loadout_no_row_names_is_refused(self):
        with self.assertRaises(ValueError):
            level_one.loadout_row(["nonsense"], [])

    def test_the_full_ap_is_spent_in_whole_uses_of_the_sequence(self):
        light = level_one.loadout_row([Loadout.LIGHT], [Loadout.EMPTY])
        one_handed = level_one.loadout_row([Loadout.ONE_HANDED], [Loadout.EMPTY])
        self.assertEqual([level_one.strikes_in_turn(ap, light) for ap in (1, 2, 4, 5)], [0, 1, 2, 2])
        self.assertEqual([level_one.strikes_in_turn(ap, one_handed) for ap in (2, 3, 5, 6)], [0, 1, 1, 2])


class TestCastsGoThroughThePipeline(unittest.TestCase):
    SPELL = {"key": "fire_bolt", "color": "red", "effects": [{"effect": "core:effect/damage_fire", "magnitude": 6}]}
    FOE = {"evasion": 20, "resist": {"fire": 2}, "lck": 0, "hp": 12}

    def test_the_damage_is_a_combat_input_not_a_subtraction(self):
        strike = level_one.cast_strike(self.SPELL, {"red_magic": 60}, self.FOE, roll=33)
        self.assertEqual(strike["attacker"]["skill"], 60)
        self.assertEqual(strike["attacker"]["roll"], 33)
        self.assertEqual(strike["damage"]["roll"], 6)
        self.assertEqual(strike["damage"]["type"], "fire")
        self.assertEqual(strike["defender"]["evasion_skill"], 20)
        self.assertEqual(strike["defender"]["resist"], {"fire": 2})
        self.assertEqual(strike["defender"]["hp"], 12)


class TestMonstersFightAsWritten(unittest.TestCase):
    def test_bandit_and_skeleton_carry_their_damage_effect(self):
        for key in ("bandit", "skeleton"):
            attack = level_one.monster_attack(key)
            with self.subTest(monster=key):
                self.assertIn(DAMAGE_FORCE, [(e["effect"], e["magnitude"]) for e in attack["effects"]])

    def test_an_attack_names_its_dice_type_and_ability(self):
        attack = level_one.monster_attack("bandit")
        self.assertRegex(attack["dice"], r"^\d+d\d+$")
        self.assertTrue(attack["type"])
        self.assertIn(attack["ability"], ("str", "per", "end", "int", "wil", "agi", "cha", "lck"))


class TestCharactersFightAsMade(unittest.TestCase):
    def test_each_build_takes_its_background_and_its_starting_equipment(self):
        for key in level_one.FIGHTERS:
            kit = level_one.character_kit(key)
            with self.subTest(build=key):
                self.assertEqual("core:background/" + kit["background"], builds()[key]["background"])
                self.assertTrue(kit["equipment"])

    def test_a_weapon_build_wields_a_weapon_of_a_tagged_skill(self):
        for key in level_one.FIGHTERS:
            if level_one.group(key) == Group.MAGIC:
                continue
            tagged = {level_one.key_of(ref) for ref in builds()[key]["suggested_tag_skills"]}
            with self.subTest(build=key):
                self.assertIn(level_one.character_kit(key)["weapon"]["skill"], tagged | {level_one.key_of(s["skill"]) for s in builds()[key]["skill_priorities"]})

    def test_a_melee_or_ranged_build_wears_armor(self):
        for key in level_one.FIGHTERS:
            if level_one.group(key) != Group.MAGIC:
                with self.subTest(build=key):
                    self.assertTrue(level_one.character_kit(key)["armor"])


class TestTheEncounters(unittest.TestCase):
    def test_a_boss_and_two_standard_mobs_at_level_one(self):
        self.assertEqual(level_one.ENCOUNTERS, (Encounter(Role.BOSS, 1), Encounter(Role.STANDARD, 2)))

    def total(self, fights=100, won=75, lost=10, rounds=6.0):
        return {"fights": fights, "won": won, "lost": lost, "fled": fights - won - lost, "mean_rounds": rounds}

    def test_a_tally_inside_the_band_passes(self):
        got = level_one.verdict(self.total())
        self.assertTrue(got["in_band"])
        self.assertEqual((got["won"], got["lost"], got["mean_rounds"]), (0.75, 0.10, 6.0))

    def test_each_edge_of_the_band_is_named(self):
        cases = {
            "won_ok": self.total(won=60, lost=10),
            "lost_ok": self.total(won=75, lost=2),
            "rounds_ok": self.total(rounds=8.5),
        }
        for field, total in cases.items():
            with self.subTest(field=field):
                got = level_one.verdict(total)
                self.assertFalse(got[field])
                self.assertFalse(got["in_band"])

    def test_the_band_edges_are_inclusive(self):
        self.assertTrue(level_one.verdict(self.total(won=65, lost=5, rounds=8))["in_band"])
        self.assertTrue(level_one.verdict(self.total(won=85, lost=20, rounds=8))["in_band"])


class TestTheDriver(unittest.TestCase):
    def test_the_level_one_options_pick_the_encounter(self):
        import playtest_driver

        args = playtest_driver.build_parser().parse_args(["--binary", "b", "--out", "o", "--level-one", "--role", "boss", "--count", "1"])
        self.assertEqual((args.role, args.count), (Role.BOSS, 1))

    def test_left_out_they_run_both_encounters(self):
        import playtest_driver

        args = playtest_driver.build_parser().parse_args(["--binary", "b", "--out", "o", "--level-one"])
        self.assertIsNone(args.role)
        self.assertIsNone(args.count)

    @unittest.skipUnless(BINARY.exists(), "build the agent CLI first: (cd backend && go build -o ../cache/riftweave ./cmd/riftweave)")
    def test_a_rerun_with_the_same_seed_writes_the_same_bytes(self):
        import playtest_driver

        cli = playtest_driver.Binary(str(BINARY))
        with tempfile.TemporaryDirectory() as first, tempfile.TemporaryDirectory() as second:
            for out in (first, second):
                level_one.run(cli, out, "test", 2, only=["fencer"], encounters=level_one.ENCOUNTERS)
            saved = sorted(p.name for p in (Path(first) / "level-one").glob("*.json"))
            self.assertEqual(len(saved), len(level_one.ENCOUNTERS))
            for name in saved:
                self.assertEqual((Path(first) / "level-one" / name).read_text(), (Path(second) / "level-one" / name).read_text())


class TestTheDocs(unittest.TestCase):
    def test_the_readme_reports_both_encounters_against_the_band(self):
        text = README.read_text()
        for needle in ("boss", "two standard", "65 to 85", "5 to 20", "8 rounds"):
            with self.subTest(needle=needle):
                self.assertIn(needle, text)

    def test_the_record_says_whether_the_core_applies_a_monsters_effects(self):
        self.assertTrue(RECORD.is_file(), f"{RECORD.relative_to(ROOT)} is missing")
        self.assertIn("**Decision:**", RECORD.read_text())


if __name__ == "__main__":
    unittest.main()
