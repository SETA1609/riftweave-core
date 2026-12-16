#!/usr/bin/env python3
"""GD_S20_11: the balance verdict of a custom monster says, and never limits.

Run with:
    python -m unittest ruleset/scripts/test_monster_balance.py
"""

import copy
import unittest

import balance_report
import monster_balance
from monster_balance import Side, Stat, Verdict

BANDS, _WEAPONS, _ARMOR, MONSTERS = balance_report.load_all()
ACCEPTED = {item["subject"] for item in BANDS["accepted"] if item["check"].startswith("monster_")}
PLAIN = [row for row in MONSTERS if row["key"] not in ACCEPTED and row.get("role", "standard") == "standard"]
HUGE_HIT = {"effect": "core:effect/damage_fire", "magnitude": 60}


def standard_monster():
    return copy.deepcopy(next(row for row in PLAIN if 1 <= row["level"] <= 30))


def tier_band(level):
    return balance_report._tier(BANDS, min(level, 30))["expected_damage"]


class MonsterBalance(unittest.TestCase):
    def test_every_core_monster_the_balance_gate_accepts_reads_balanced(self):
        self.assertTrue(PLAIN)
        for row in MONSTERS:
            if row["key"] in ACCEPTED:
                continue
            result = monster_balance.verdict(row)
            self.assertEqual(result["verdict"], Verdict.BALANCED, (row["key"], result["findings"]))
            self.assertEqual(result["findings"], [], row["key"])

    def test_a_standard_monster_held_to_the_minion_band_is_over_on_hits_to_kill(self):
        row = standard_monster() | {"role": "minion"}
        result = monster_balance.verdict(row)
        self.assertEqual(result["verdict"], Verdict.OVER)
        finding = next(item for item in result["findings"] if item["stat"] == Stat.HITS_TO_KILL)
        self.assertEqual(finding["side"], Side.OVER)
        self.assertEqual(finding["band"], BANDS["hits_to_kill"]["minion"])
        self.assertGreater(finding["by"], 0)
        self.assertAlmostEqual(finding["by"], finding["value"] - finding["band"][1], places=1)

    def test_a_standard_monster_held_to_the_boss_band_is_under_on_hits_to_kill(self):
        row = standard_monster() | {"role": "boss"}
        result = monster_balance.verdict(row)
        self.assertEqual(result["verdict"], Verdict.UNDER)
        finding = next(item for item in result["findings"] if item["stat"] == Stat.HITS_TO_KILL)
        self.assertEqual(finding["side"], Side.UNDER)
        self.assertAlmostEqual(finding["by"], finding["band"][0] - finding["value"], places=1)

    def test_a_far_stronger_hit_is_over_on_damage_and_names_how_far(self):
        row = standard_monster()
        row["effects"] = list(row.get("effects", [])) + [HUGE_HIT]
        result = monster_balance.verdict(row)
        self.assertEqual(result["verdict"], Verdict.OVER)
        finding = next(item for item in result["findings"] if item["stat"] == Stat.DAMAGE)
        self.assertEqual(finding["side"], Side.OVER)
        self.assertEqual(finding["value"], balance_report._damage(row))
        self.assertAlmostEqual(finding["by"], finding["value"] - tier_band(row["level"])[1], places=1)

    def test_over_on_any_stat_makes_the_verdict_over_even_when_another_is_under(self):
        row = standard_monster() | {"role": "boss"}
        row["effects"] = list(row.get("effects", [])) + [HUGE_HIT]
        result = monster_balance.verdict(row)
        sides = {item["stat"]: item["side"] for item in result["findings"]}
        self.assertEqual(sides[Stat.HITS_TO_KILL], Side.UNDER)
        self.assertEqual(sides[Stat.DAMAGE], Side.OVER)
        self.assertEqual(result["verdict"], Verdict.OVER)

    def test_the_words_are_plain_text_a_gm_can_read(self):
        row = standard_monster() | {"role": "minion"}
        result = monster_balance.verdict(row)
        self.assertIsInstance(result["words"], str)
        self.assertIn(Stat.HITS_TO_KILL.replace("_", " "), result["words"].lower())
        for item in result["findings"]:
            self.assertIsInstance(item["words"], str)
            self.assertTrue(item["words"])

    def test_a_balanced_monster_has_words_too(self):
        result = monster_balance.verdict(standard_monster())
        self.assertEqual(result["verdict"], Verdict.BALANCED)
        self.assertIn(Verdict.BALANCED, result["words"])

    def test_it_never_refuses_a_monster(self):
        far = standard_monster() | {"level": 40}
        unknown_role = standard_monster() | {"role": "legend"}
        for row in (far, unknown_role):
            result = monster_balance.verdict(row)
            self.assertIn(result["verdict"], list(Verdict))

    def test_a_level_past_the_top_tier_is_read_against_the_top_tier(self):
        row = standard_monster() | {"level": 40}
        row["effects"] = [{"effect": "core:effect/damage_fire", "magnitude": 14}]
        row["attacks"] = []
        damage = [item for item in monster_balance.verdict(row)["findings"] if item["stat"] == Stat.DAMAGE]
        self.assertEqual(damage, [], "14 sits inside the endgame band 14 to 22")

    def test_the_verdict_changes_nothing_in_the_row(self):
        row = standard_monster() | {"role": "minion"}
        before = copy.deepcopy(row)
        monster_balance.verdict(row)
        self.assertEqual(row, before)


if __name__ == "__main__":
    unittest.main()
