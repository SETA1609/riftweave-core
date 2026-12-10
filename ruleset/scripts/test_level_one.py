#!/usr/bin/env python3
"""The level 1 opening fight (QA_S01_05): the recommended builds at level 1, the kit each fights
with, and a fight engine that runs the same for the same seed.

Run with:
    python -m unittest ruleset/scripts/test_level_one.py
"""

import json
import random
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import build_reference  # noqa: E402
import level_one  # noqa: E402

DATA = _SCRIPTS.parent / "data"
MELEE = ["fencer", "shield_bearer", "two_handed"]
RANGED = ["archer", "arbalist", "gunslinger"]
MAGIC = ["blaster", "summoner", "support"]


def builds():
    return {row["key"]: row for row in json.loads((DATA / "builds" / "core.json").read_text())["builds"]}


class FakeEngine:
    """A core that answers from a script: the attack outcomes in order, then a fixed one."""

    def __init__(self, player_hits=(), foe_hits=()):
        self.player_hits, self.foe_hits, self.calls = list(player_hits), list(foe_hits), 0

    def attack(self, side, damage_roll):
        self.calls += 1
        queue = self.player_hits if side == level_one.SIDE_PLAYER else self.foe_hits
        return queue.pop(0) if queue else 0


class TestPlayToLevelOne(unittest.TestCase):
    def test_every_build_plays_to_level_1_with_no_problem(self):
        for key, build in builds().items():
            with self.subTest(build=key):
                problems, sheet = build_reference.play(build, until=1)
                self.assertEqual(problems, [])
                self.assertEqual(sheet["level"], 1)
                self.assertEqual(sheet["perks"], {})

    def test_a_full_play_is_unchanged(self):
        problems, sheet = build_reference.play(builds()["fencer"])
        self.assertEqual((problems, sheet["level"]), ([], 30))


class TestTheLevelOneKits(unittest.TestCase):
    def test_the_three_ways_to_play(self):
        for key in MELEE:
            self.assertEqual(level_one.group(key), "melee")
        for key in RANGED:
            self.assertEqual(level_one.group(key), "ranged")
        for key in MAGIC:
            self.assertEqual(level_one.group(key), "magic")

    def test_a_weapon_build_has_a_weapon_of_its_skill(self):
        for key in MELEE + RANGED:
            with self.subTest(build=key):
                kit = level_one.kit(key)
                self.assertIn(kit["skill"], level_one.tag_and_priority_skills(builds()[key]))
                self.assertRegex(kit["dice"], r"^\d+d\d+$")
                self.assertTrue(kit["damage_type"])

    def test_the_gunslinger_carries_a_pistol(self):
        kit = level_one.kit("gunslinger")
        self.assertEqual(kit["weapon"], "flintlock_pistol")
        self.assertIn("light", kit["properties"])

    def test_only_a_caster_that_can_deal_damage_alone_fights(self):
        self.assertTrue(level_one.damage_alone("blaster"))
        for key in ("summoner", "support"):
            self.assertIsInstance(level_one.damage_alone(key), bool)

    def test_the_stored_actor_is_the_level_1_sheet_of_the_build(self):
        for key, build in builds().items():
            if key not in MELEE + RANGED + MAGIC:
                continue
            with self.subTest(build=key):
                actor = level_one.stored_actor(key)
                self.assertEqual(actor["level"], 1)
                self.assertEqual(actor["attributes"], build_reference.attributes_after_creation(build))
                self.assertEqual(sorted(actor["tags"]), sorted(ref.rsplit("/", 1)[-1] for ref in build["suggested_tag_skills"]))
                for spell in actor.get("spells", []):
                    self.assertIn("core:spell/" + spell, build.get("spells", []))

    def test_the_blaster_starts_with_a_castable_damage_spell(self):
        actor = level_one.stored_actor("blaster")
        self.assertIn("fire_bolt", actor["spells"])


class TestTheFightEngine(unittest.TestCase):
    foe = {"key": "bandit", "hp": 10, "level": 1}

    def test_a_foe_that_dies_in_the_first_round_is_a_win(self):
        result = level_one.fight(FakeEngine(player_hits=[10]), self.foe, hp=20, rng=random.Random(1))
        self.assertEqual((result["outcome"], result["rounds"]), (level_one.WON, 1))

    def test_a_character_brought_to_zero_is_a_loss(self):
        result = level_one.fight(FakeEngine(foe_hits=[30]), self.foe, hp=20, rng=random.Random(1))
        self.assertEqual(result["outcome"], level_one.LOST)

    def test_twelve_rounds_without_an_end_is_fled(self):
        result = level_one.fight(FakeEngine(), self.foe, hp=20, rng=random.Random(1))
        self.assertEqual((result["outcome"], result["rounds"]), (level_one.FLED, level_one.ROUNDS_PER_FIGHT))

    def test_hit_rates_and_hp_left_are_counted(self):
        result = level_one.fight(FakeEngine(player_hits=[3, 0, 8], foe_hits=[4, 0]), self.foe, hp=20, rng=random.Random(1))
        self.assertEqual(result["outcome"], level_one.WON)
        self.assertEqual((result["player_attacks"], result["player_hits"]), (3, 2))
        self.assertEqual((result["foe_attacks"], result["foe_hits"]), (2, 1))
        self.assertEqual(result["hp_left"], 16)

    def test_the_same_seed_gives_the_same_tally(self):
        def run():
            return level_one.tally([level_one.fight(FakeEngine(player_hits=[2] * 30), self.foe, hp=20, rng=random.Random(seed)) for seed in range(5)])

        self.assertEqual(run(), run())

    def test_the_tally_names_wins_losses_and_fled(self):
        results = [{"outcome": level_one.WON, "rounds": 3, "hp_left": 10, "player_attacks": 3, "player_hits": 2, "foe_attacks": 2, "foe_hits": 1},
                   {"outcome": level_one.LOST, "rounds": 5, "hp_left": 0, "player_attacks": 5, "player_hits": 1, "foe_attacks": 5, "foe_hits": 4},
                   {"outcome": level_one.FLED, "rounds": 12, "hp_left": 7, "player_attacks": 12, "player_hits": 3, "foe_attacks": 12, "foe_hits": 2}]
        total = level_one.tally(results)
        self.assertEqual((total["fights"], total["won"], total["lost"], total["fled"]), (3, 1, 1, 1))
        self.assertAlmostEqual(total["player_hit_rate"], 6 / 20)
        self.assertEqual(total["hp_left_on_win"], 10)


class TestTheReport(unittest.TestCase):
    def test_the_table_has_a_row_per_build_and_mob(self):
        results = {("fencer", "bandit"): {"fights": 10, "won": 7, "lost": 2, "fled": 1, "mean_rounds": 4.5, "player_hit_rate": 0.5, "foe_hit_rate": 0.3, "hp_left_on_win": 12.0}}
        table = level_one.table(results)
        self.assertIn("| fencer | bandit |", table)
        self.assertIn("70%", table)


BINARY = _SCRIPTS.parent.parent / "cache" / "riftweave"


@unittest.skipUnless(BINARY.exists(), "build the agent CLI first: (cd backend && go build -o ../cache/riftweave ./cmd/riftweave)")
class TestThroughTheAgentCli(unittest.TestCase):
    def test_a_rerun_with_the_same_seed_writes_the_same_session_and_it_replays(self):
        import tempfile

        import playtest_driver

        cli = playtest_driver.Binary(BINARY)
        with tempfile.TemporaryDirectory() as first, tempfile.TemporaryDirectory() as second:
            _, replays, _ = level_one.run(cli, first, "test", 2, only=["fencer"])
            level_one.run(cli, second, "test", 2, only=["fencer"])
            self.assertTrue(all(replays.values()) and replays)
            for name in ("fencer_bandit.json", "fencer_skeleton.json"):
                self.assertEqual((Path(first) / "level-one" / name).read_text(), (Path(second) / "level-one" / name).read_text())


if __name__ == "__main__":
    unittest.main()
