"""The action menu (GD_S08_14, docs/core/actions.md#the-action-menu)."""

import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import casting_reference  # noqa: E402
import kernel_reference  # noqa: E402
import validate  # noqa: E402

ONE_HANDED = {"main": "one_handed", "off": "empty", "main_skill": "core:skill/blades"}
KINDS = ("action", "attack", "maneuver", "stance", "spell", "order")


def menu(perks=(), spells=(), flags=(), loadout=None, ap=5, **rest):
    vector = {"actor": {"attributes": {"agi": 5}, "perks": [f"core:feature/{p}" for p in perks],
                        "spells": [f"core:spell/{s}" for s in spells], "flags": list(flags)},
              "loadout": loadout or ONE_HANDED, "ap": ap, "turn_start": True}
    vector.update(rest)
    return kernel_reference.run_action_menu(vector)


def entry(result, key):
    found = [e for e in result["entries"] if e["key"] == key]
    return found[0] if found else None


class TestActionMenu(unittest.TestCase):
    def test_a_plain_fighter_lists_actions_and_attacks_only(self):
        result = menu()
        self.assertEqual({e["kind"] for e in result["entries"]}, {"action", "attack"})
        for key in ("cast", "command", "circle_cut"):
            self.assertIsNone(entry(result, key), key)
        self.assertEqual(entry(result, "attack")["ap"], 3)
        self.assertEqual(entry(result, "move")["ap"], 1)
        self.assertEqual(entry(result, "dodge")["kind"], "action")

    def test_stamina_is_ap_times_stamina_per_ap(self):
        for e in menu()["entries"]:
            self.assertEqual(e["stamina"], e["ap"] * 5, e["key"])

    def test_aimed_is_the_attack_plus_two(self):
        self.assertEqual(entry(menu(), "aimed")["ap"], 5)

    def test_an_available_entry_has_no_why(self):
        e = entry(menu(), "attack")
        self.assertTrue(e["available"])
        self.assertNotIn("why", e)

    def test_sidestep_shows_dodge_at_two(self):
        self.assertEqual(entry(menu(perks=["sidestep"]), "dodge")["ap"], 2)

    def test_two_light_weapons_set_the_attack_and_the_jab(self):
        result = menu(loadout={"main": "light", "off": "light_weapon"})
        self.assertEqual(entry(result, "attack")["ap"], 3)
        self.assertEqual(entry(result, "jab")["ap"], 2)
        self.assertTrue(entry(result, "jab")["available"])

    def test_a_jab_with_an_empty_off_hand_does_not_fit(self):
        e = entry(menu(), "jab")
        self.assertFalse(e["available"])
        self.assertEqual(e["why"], "loadout")

    def test_a_full_attack_needs_the_attack_plus_one(self):
        result = menu(ap=3)
        self.assertEqual(entry(result, "full_attack")["ap"], 4)
        self.assertEqual(entry(result, "full_attack")["why"], "ap")
        self.assertTrue(entry(result, "attack")["available"])
        self.assertTrue(entry(menu(ap=4), "full_attack")["available"])

    def test_a_maneuver_its_perk_unlocks(self):
        self.assertIsNone(entry(menu(), "heavy_swing"))
        e = entry(menu(perks=["wind_up"]), "heavy_swing")
        self.assertEqual((e["kind"], e["ap"], e["attack"], e["available"]), ("maneuver", 4, -10, True))

    def test_a_ranged_maneuver_on_a_melee_loadout(self):
        e = entry(menu(perks=["arrow_storm"]), "arrow_storm")
        self.assertEqual((e["available"], e["why"]), (False, "loadout"))

    def test_a_stance_is_free_at_the_start_of_the_turn(self):
        self.assertEqual(entry(menu(perks=["fencers_measure"]), "fencers_measure")["ap"], 0)
        later = entry(menu(perks=["fencers_measure"], turn_start=False), "fencers_measure")
        self.assertEqual((later["kind"], later["ap"]), ("stance", 1))

    def test_a_stance_the_hands_do_not_fit(self):
        loadout = dict(ONE_HANDED, off="shield")
        self.assertEqual(entry(menu(perks=["fencers_measure"], loadout=loadout), "fencers_measure")["why"], "loadout")

    def test_a_known_spell_costs_its_band_and_its_mana(self):
        e = entry(menu(spells=["fire_bolt"], mana=50), "fire_bolt")
        self.assertEqual((e["kind"], e["ap"], e["available"]), ("spell", 2, True))
        self.assertEqual(e["mana"], casting_reference.spell_cost(
            next(row for row in kernel_reference.load_data("spells/core.json")["spells"] if row["key"] == "fire_bolt")))

    def test_a_spell_without_the_mana(self):
        self.assertEqual(entry(menu(spells=["fire_bolt"], mana=0), "fire_bolt")["why"], "mana")

    def test_quick_caster_takes_a_cast_down_to_one(self):
        self.assertEqual(entry(menu(perks=["quick_caster"], spells=["fire_bolt"], mana=50), "fire_bolt")["ap"], 1)

    def test_an_order_needs_a_summon_out(self):
        e = entry(menu(perks=["field_command"]), "command")
        self.assertEqual((e["kind"], e["why"]), ("order", "no_summon"))
        self.assertTrue(entry(menu(perks=["field_command"], summons=1), "command")["available"])

    def test_stand_up_only_while_prone(self):
        self.assertEqual(entry(menu(), "stand_up")["why"], "condition")
        self.assertTrue(entry(menu(flags=["prone"]), "stand_up")["available"])

    def test_too_little_stamina(self):
        self.assertEqual(entry(menu(stamina=4), "move")["why"], "stamina")
        self.assertTrue(entry(menu(stamina=5), "move")["available"])

    def test_circle_cut_needs_its_perk_and_a_two_handed_weapon(self):
        self.assertEqual(entry(menu(perks=["circle_cut"]), "circle_cut")["why"], "loadout")
        two = entry(menu(perks=["circle_cut"], loadout={"main": "two_handed", "off": "two_handed"}), "circle_cut")
        self.assertEqual((two["kind"], two["ap"], two["available"]), ("attack", 4, True))

    def test_ending_the_turn_holds_the_ap_left(self):
        self.assertEqual(menu(ap=3)["end_turn"], {"held": 3, "guard": 15})

    def test_the_order_is_by_kind_then_data_order(self):
        result = menu(perks=["wind_up", "fencers_measure", "field_command"], spells=["fire_bolt"], mana=50, summons=1)
        kinds = [e["kind"] for e in result["entries"]]
        self.assertEqual(kinds, sorted(kinds, key=KINDS.index))
        rows = [row["key"] for row in kernel_reference.load_data("actions/core.json")["actions"]]
        actions = [e["key"] for e in result["entries"] if e["kind"] == "action"]
        self.assertEqual(actions, [k for k in rows if k in actions])

    def test_a_loadout_no_row_covers_is_an_error(self):
        self.assertIn("error", menu(loadout={"main": "nothing", "off": "empty"}))

    def test_an_undefined_perk_is_an_error(self):
        self.assertIn("error", menu(perks=["no_such_perk"]))


if __name__ == "__main__":
    unittest.main()
