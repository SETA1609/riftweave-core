"""GD_S08_41: every number of an arena fighter comes from a named command or table.

tests/fixtures/arena_fighters.json holds two entries and the arena_combatants they build. This file
builds them again from the reference commands (derived, monster_sheet, read_skill) and the weapon
rows, as docs/backend/sessions.md#building-the-fighters says, and compares. The Go builder
(BE_S08_36, BE_S08_42) is checked against the same fixture.
"""
import json
import unittest
from pathlib import Path

import kernel_reference as kernel

FIXTURE = json.loads((Path(__file__).resolve().parents[1] / "tests" / "fixtures" / "arena_fighters.json").read_text())
WEAPON_PREFIX = "core:weapon/"
SKILL_PREFIX = "core:skill/"
MONSTER_PREFIX = "core:monster/"
FINESSE = "finesse"
LIGHT = "light"
VERSATILE = "versatile"
TWO_HANDED = "two_handed"
ONE_HANDED = "one_handed"
EMPTY = "empty"
DEFAULT_ABILITY = "str"
FINESSE_ABILITY = "agi"


def weapon_row(ref):
    key = ref.removeprefix(WEAPON_PREFIX)
    # A base that is an item is the item of its own key (docs/core/composition.md#a-base-that-is-an-item).
    return kernel.load_data(f"equipment/bases/weapons/{key}.json")


def main_hand(properties):
    """The mainHand word of a one-hand grip: light, else one_handed (docs/core/combat.md#attacks-by-loadout)."""
    if TWO_HANDED in properties:
        return TWO_HANDED
    return {True: LIGHT, False: ONE_HANDED}[LIGHT in properties]


def strike_of(weapon, skill_key):
    row = weapon["weapon"]
    properties = row.get("properties", [])
    return {
        "menu_loadout": {"main": main_hand(properties), "main_skill": SKILL_PREFIX + skill_key, "weapon_properties": properties},
        "damage": {"type": row["damage"]["type"], "ability": {True: FINESSE_ABILITY, False: DEFAULT_ABILITY}[FINESSE in properties]},
        "dice": row["damage"]["dice"],
        "skill_key": skill_key,
    }


def combatant(identity, side, control, numbers, attributes, strike, skill, evasion, off):
    loadout = {"main": strike["menu_loadout"]["main"], "off": off, "main_skill": strike["menu_loadout"]["main_skill"],
               "weapon_properties": strike["menu_loadout"]["weapon_properties"]}
    return {
        "id": identity, "side": side, "control": control,
        "initiative": numbers["initiative"], "agi": attributes.get("agi", 0), "lck": attributes.get("lck", 0),
        "ap": numbers["ap"], "hp": numbers["hp"],
        "menu": {"actor": {"attributes": attributes}, "loadout": loadout},
        "attacker": {"skill": skill, "attributes": attributes, "weapon_properties": strike["menu_loadout"]["weapon_properties"]},
        "damage": strike["damage"], "dice": strike["dice"],
        "defender": {"evasion_skill": evasion, "armor_dr": 0},
    }


def build_party(entry):
    actor = entry["actor"]
    sheet = {"attributes": actor["attributes"], "level": actor.get("level", 1), "skills": actor.get("skills", {})}
    numbers = kernel.run_derived({"actor": sheet, "modifiers": []})
    strike = strike_of(weapon_row(entry["weapon"]), weapon_row(entry["weapon"])["weapon"]["skill"].removeprefix(SKILL_PREFIX))
    skill = kernel.read_skill(sheet, strike["skill_key"])["value"]
    evasion = kernel.read_skill(sheet, "evasion")["value"]
    return [combatant(actor["name"], "party", entry.get("control", "manual"), numbers, actor["attributes"], strike, skill, evasion,
                      entry.get("off", EMPTY))]


def build_foes(entry):
    key = entry["monster"].removeprefix(MONSTER_PREFIX)
    row = {"bandit": {"attributes": {"str": 4, "end": 5, "agi": 4, "per": 4, "wil": 4}, "level": 1, "weapon": "core:weapon/shortsword"}}[key]
    strike = strike_of(weapon_row(row["weapon"]), "blades")
    sheet = kernel.run_monster_sheet({"monster": {"attributes": row["attributes"], "level": row["level"]}, "read_skills": ["blades", "evasion"]})
    count = entry.get("count", 1)
    built = []
    for number in range(1, count + 1):
        identity = key if count == 1 else f"{key}-{number}"
        built += [combatant(identity, "foes", entry.get("control", "manual"), sheet, row["attributes"], strike,
                            sheet["skills"]["blades"], sheet["skills"]["evasion"], EMPTY)]
    return built


BUILDERS = {"party": build_party, "foes": build_foes}


class ArenaFightersTest(unittest.TestCase):
    def test_each_case_builds_the_pinned_fighters(self):
        for case in FIXTURE["cases"]:
            with self.subTest(case["name"]):
                self.assertEqual(BUILDERS[case["side"]](case["entry"]), case["fighters"])

    def test_twins_differ_only_in_id(self):
        foes = next(case for case in FIXTURE["cases"] if case["side"] == "foes")["fighters"]
        self.assertEqual({**foes[0], "id": ""}, {**foes[1], "id": ""})

    def test_a_longsword_alone_is_one_handed_and_a_shortsword_is_light(self):
        self.assertEqual(main_hand(weapon_row("core:weapon/longsword")["weapon"]["properties"]), ONE_HANDED)
        self.assertEqual(main_hand(weapon_row("core:weapon/shortsword")["weapon"]["properties"]), LIGHT)


if __name__ == "__main__":
    unittest.main()
