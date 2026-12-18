#!/usr/bin/env python3
"""BE_S08_36: the arena builds its foes from a monster key.

Run with:
    python -m unittest ruleset/scripts/test_arena_foes.py
"""

import json
import unittest
from enum import StrEnum
from pathlib import Path

import kernel_reference

FIXTURE = Path(__file__).resolve().parent.parent / "tests" / "fixtures" / "arena_fighters.json"
NUMBERS = ("id", "side", "control", "initiative", "agi", "lck", "ap", "hp", "menu", "attacker", "damage", "dice", "defender")


class Monster(StrEnum):
    BANDIT = "core:monster/bandit"
    NOPE = "core:monster/nope"


def bandits_case():
    return next(case for case in json.loads(FIXTURE.read_text())["cases"] if case["side"] == "foes")


class ArenaFoes(unittest.TestCase):
    def test_two_bandits_are_the_fixtures_fighters(self):
        built = kernel_reference.arena_build_foes([{"monster": Monster.BANDIT, "count": 2, "control": "auto"}])
        self.assertEqual([{key: each[key] for key in NUMBERS} for each in built], bandits_case()["fighters"])

    def test_identical_foes_are_ordered_by_rolls(self):
        first, second = kernel_reference.arena_build_foes([{"monster": Monster.BANDIT, "count": 2}])
        self.assertNotEqual(first["rolls"], second["rolls"])

    def test_one_foe_has_the_bare_key_and_manual_control(self):
        (only,) = kernel_reference.arena_build_foes([{"monster": Monster.BANDIT}])
        self.assertEqual((only["id"], only["control"]), ("bandit", "manual"))

    def test_an_unknown_monster_is_refused_by_name(self):
        self.assertEqual(kernel_reference.arena_build_foes([{"monster": Monster.NOPE}]), {"error": f'unknown monster "{Monster.NOPE}"'})


if __name__ == "__main__":
    unittest.main()
