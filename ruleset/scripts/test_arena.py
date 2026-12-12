"""The arena (BE_S08_32, docs/backend/sessions.md#the-arena): a fight turn by turn, every turn's AP in a ledger."""

import copy
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import kernel_reference  # noqa: E402

LIGHT = {"main": "light", "off": "empty"}


def fighter(name, side, initiative, control, hp=14, skill=60, evasion=20, dice="1d6"):
    """A combatant with a four-AP pool, a light weapon, and the numbers its attacks and its defence read."""
    return {
        "id": name, "side": side, "control": control, "initiative": initiative, "agi": 5, "lck": 5,
        "ap": 4, "hp": hp,
        "menu": {"actor": {"attributes": {"agi": 5}}, "loadout": LIGHT},
        "attacker": {"skill": skill, "attributes": {"lck": 0}},
        "damage": {"type": "slashing"}, "dice": dice,
        "defender": {"evasion_skill": evasion, "armor_dr": 1},
    }


def start(first="manual", second="manual", seed=7, **rest):
    return kernel_reference.run_arena({
        "operation": "start", "seed": seed,
        "combatants": [fighter("fencer", "party", 12, first), fighter("bandit", "foes", 9, second)], **rest})


def act(state, entry, **rest):
    return kernel_reference.run_arena({"operation": "act", "arena": state, "entry": entry, **rest})


def end(state, **rest):
    return kernel_reference.run_arena({"operation": "turn_end", "arena": state, **rest})


class TestArena(unittest.TestCase):
    def test_a_start_puts_the_first_actor_on_turn_with_its_pool(self):
        result = start()
        self.assertEqual(result["current"], {"id": "fencer", "ap": 4})
        self.assertEqual(result["arena"]["encounter"]["round"], 1)
        self.assertEqual(result["arena"]["ledger"], [])
        self.assertNotIn("winner", result["arena"])

    def test_an_attack_spends_its_ap_and_draws_two_rolls(self):
        result = act(start()["arena"], "attack")
        self.assertEqual(result["current"], {"id": "fencer", "ap": 2})
        self.assertEqual(result["arena"]["draws"], 2)
        self.assertEqual(result["arena"]["turn"]["actions"], [{"entry": "attack", "ap": 2}])

    def test_an_entry_that_is_not_available_is_refused_with_why(self):
        self.assertIn("loadout", act(start()["arena"], "jab")["error"])
        self.assertIn("not in the menu", act(start()["arena"], "no_such_entry")["error"])

    def test_an_entry_the_ap_does_not_cover_is_refused(self):
        state = act(act(start()["arena"], "attack")["arena"], "attack")["arena"]
        self.assertIn("ap", act(state, "attack")["error"])

    def test_ending_a_turn_with_an_affordable_entry_needs_pass(self):
        state = act(start()["arena"], "attack")["arena"]
        refused = end(state)
        self.assertIn("pass", refused["error"])
        passed = end(state, **{"pass": True})
        self.assertEqual(passed["arena"]["ledger"][0], {
            "round": 1, "id": "fencer", "ap_start": 4, "actions": [{"entry": "attack", "ap": 2}], "ap_end": 2, "verdict": "passed"})
        self.assertEqual(passed["current"]["id"], "bandit")

    def test_a_spent_turn_ends_without_pass(self):
        state = act(act(start()["arena"], "attack")["arena"], "attack")["arena"]
        ended = end(state)
        self.assertEqual(ended["arena"]["ledger"][0]["verdict"], "spent")
        self.assertEqual(ended["arena"]["ledger"][0]["ap_end"], 0)

    def test_two_auto_sides_fight_to_the_end_with_every_ledger_spent(self):
        result = start("auto", "auto")
        arena = result["arena"]
        self.assertIn(arena["winner"], ("party", "foes"))
        self.assertGreaterEqual(len(arena["ledger"]), 2)
        for turn in arena["ledger"]:
            self.assertEqual(turn["verdict"], "spent", turn)
            self.assertEqual(turn["ap_start"] - sum(a["ap"] for a in turn["actions"]), turn["ap_end"])
        loser = [c for c in arena["combatants"] if c["side"] != arena["winner"]]
        self.assertTrue(all(c["hp"] == 0 for c in loser))

    def test_a_run_replays_byte_for_byte_and_the_seed_changes_it(self):
        self.assertEqual(start("auto", "auto"), copy.deepcopy(start("auto", "auto")))
        self.assertNotEqual(start("auto", "auto", seed=7)["arena"]["draws"], 0)
        self.assertNotEqual(start("auto", "auto", seed=7)["arena"]["ledger"], start("auto", "auto", seed=8)["arena"]["ledger"])

    def test_a_finished_fight_takes_no_more_steps(self):
        arena = start("auto", "auto")["arena"]
        self.assertIn("over", act(arena, "attack")["error"])
        self.assertIn("over", end(arena)["error"])

    def test_a_manual_turn_hands_over_to_an_auto_side_and_back(self):
        state = act(act(start("manual", "auto")["arena"], "attack")["arena"], "attack")["arena"]
        ended = end(state)
        self.assertEqual([t["id"] for t in ended["arena"]["ledger"]], ["fencer", "bandit"])
        self.assertEqual(ended["current"]["id"], "fencer")
        self.assertEqual(ended["arena"]["encounter"]["round"], 2)


if __name__ == "__main__":
    unittest.main()
