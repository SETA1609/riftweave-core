#!/usr/bin/env python3
"""Worn armor against the damage bands (GD_S01_19): a set at its band floor does not stop every
hit of its tier.

Run with:
    python -m unittest ruleset/scripts/test_worn_armor_bands.py
"""

import sys
import unittest
from enum import StrEnum
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import balance_report  # noqa: E402
from balance_report import gate_failures, load_all, report, worn_set_stops_every_hit  # noqa: E402

ROOT = _SCRIPTS.parent.parent
RECORD = ROOT / "docs" / "decisions" / "GD_S01_19_worn-armor-against-the-damage-bands.md"
CHECK = "worn_set_vs_damage"
SET_CHECK = "worn_set_dr"


class Tier(StrEnum):
    EARLY = "early"
    MID = "mid"
    HIGH = "high"
    ENDGAME = "endgame"


class Category(StrEnum):
    LIGHT = "light"
    MEDIUM = "medium"
    HEAVY = "heavy"


FLAT = {Category.LIGHT: [3, 8], Category.MEDIUM: [8, 18], Category.HEAVY: [14, 28]}
SCALED = {
    Tier.EARLY: {Category.LIGHT: [1, 3], Category.MEDIUM: [2, 5], Category.HEAVY: [3, 6]},
    Tier.MID: {Category.LIGHT: [2, 5], Category.MEDIUM: [4, 9], Category.HEAVY: [6, 11]},
}
HITS = {Tier.EARLY: [4, 7], Tier.MID: [7, 12]}


def bands(worn_by_tier, mode="gate"):
    return {
        "tiers": [
            {"key": tier, "levels": levels, "expected_damage": HITS[tier], "worn_dr": worn_by_tier[tier]}
            for tier, levels in ((Tier.EARLY, [1, 5]), (Tier.MID, [6, 14]))
        ],
        "weapon_dice": [3.5, 11],
        "hits_to_kill": {"standard": [4, 6], "boss": [8, 12], "minion": [1, 2]},
        "checks": [{"key": CHECK, "mode": mode, "description": "d"}],
        "accepted": [],
    }


FLAT_BANDS = bands({Tier.EARLY: FLAT, Tier.MID: FLAT})
SCALED_BANDS = bands(SCALED)


def subjects(findings):
    return sorted(f["subject"] for f in findings)


class TestCheck(unittest.TestCase):
    def test_flat_bands_stop_every_early_hit_with_a_medium_or_heavy_set(self):
        found = worn_set_stops_every_hit(FLAT_BANDS)
        self.assertEqual(subjects(found), ["early/heavy", "early/medium", "mid/heavy"])

    def test_a_finding_names_the_floor_and_the_hit_it_reaches(self):
        found = {f["subject"]: f for f in worn_set_stops_every_hit(FLAT_BANDS)}
        self.assertEqual(found["early/heavy"]["value"], 14)
        self.assertEqual(found["early/heavy"]["band"], [0, 6])

    def test_scaled_bands_leave_a_hit_through_at_every_tier(self):
        self.assertEqual(worn_set_stops_every_hit(SCALED_BANDS), [])

    def test_a_floor_one_under_the_top_hit_passes_and_at_it_fails(self):
        under = bands({Tier.EARLY: {**SCALED[Tier.EARLY], Category.HEAVY: [6, 9]}, Tier.MID: SCALED[Tier.MID]})
        at = bands({Tier.EARLY: {**SCALED[Tier.EARLY], Category.HEAVY: [7, 9]}, Tier.MID: SCALED[Tier.MID]})
        self.assertEqual(worn_set_stops_every_hit(under), [])
        self.assertEqual(subjects(worn_set_stops_every_hit(at)), ["early/heavy"])

    def test_the_report_runs_it_as_a_gate(self):
        findings = report(FLAT_BANDS, [], [], [])
        self.assertEqual({f["check"] for f in findings}, {CHECK})
        self.assertTrue(all(f["mode"] == "gate" for f in findings))
        self.assertEqual(len(gate_failures(findings)), 3)

    def test_an_accepted_finding_does_not_fail(self):
        accepted = {**FLAT_BANDS, "accepted": [{"check": CHECK, "subject": s, "reason": "r"} for s in ("early/heavy", "early/medium", "mid/heavy")]}
        self.assertEqual(gate_failures(report(accepted, [], [], [])), [])

    def test_the_report_registers_the_check(self):
        self.assertIn(CHECK, balance_report.CHECKS)


class TestRealData(unittest.TestCase):
    def setUp(self):
        self.bands, self.weapons, self.armor, self.monsters = load_all()
        self.checks = {c["key"]: c["mode"] for c in self.bands["checks"]}

    def test_the_worn_set_bands_differ_by_tier(self):
        per_tier = {tier["key"]: tier["worn_dr"] for tier in self.bands["tiers"]}
        self.assertEqual(set(per_tier), {t.value for t in Tier})
        self.assertGreater(len({repr(w) for w in per_tier.values()}), 1, "every tier still has the same worn_dr")

    def test_each_category_band_rises_with_the_tier(self):
        order = [t.value for t in Tier]
        by_key = {tier["key"]: tier["worn_dr"] for tier in self.bands["tiers"]}
        for category in Category:
            floors = [by_key[t][category][0] for t in order]
            with self.subTest(category=category):
                self.assertEqual(floors, sorted(floors))

    def test_no_band_floor_reaches_its_tiers_top_hit(self):
        accepted = {(a["check"], a["subject"]) for a in self.bands["accepted"]}
        left = [f for f in worn_set_stops_every_hit(self.bands) if (CHECK, f["subject"]) not in accepted]
        self.assertEqual(left, [])

    def test_both_worn_set_checks_are_gates(self):
        self.assertEqual(self.checks.get(CHECK), "gate")
        self.assertEqual(self.checks.get(SET_CHECK), "gate")

    def test_the_real_gates_pass(self):
        self.assertEqual(gate_failures(report(self.bands, self.weapons, self.armor, self.monsters)), [])


class TestDecision(unittest.TestCase):
    def test_the_record_gives_the_numbers_for_every_tier(self):
        self.assertTrue(RECORD.is_file(), f"{RECORD.relative_to(ROOT)} is missing")
        text = RECORD.read_text()
        for tier in Tier:
            with self.subTest(tier=tier):
                self.assertIn(tier.value, text)


if __name__ == "__main__":
    unittest.main()
