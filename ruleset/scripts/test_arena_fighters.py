"""GD_S08_41: every number of an arena fighter comes from a named command or table.

tests/fixtures/arena_fighters.json holds two entries and the arena_combatants they build. This file
builds them again from the reference commands (derived, monster_sheet, read_skill) and the weapon
rows, as docs/backend/sessions.md#building-the-fighters says, and compares. The Go builder
(BE_S08_36, BE_S08_42) is checked against the same fixture.
"""
import json
import unittest
from enum import StrEnum
from pathlib import Path

import kernel_reference as kernel

FIXTURE = json.loads((Path(__file__).resolve().parents[1] / "tests" / "fixtures" / "arena_fighters.json").read_text())
class Prefix(StrEnum):
    WEAPON = "core:weapon/"
    SKILL = "core:skill/"
    MONSTER = "core:monster/"


class Side(StrEnum):
    PARTY = "party"
    FOES = "foes"


class Property(StrEnum):
    FINESSE = "finesse"
    LIGHT = "light"
    TWO_HANDED = "two_handed"


class Hand(StrEnum):
    EMPTY = "empty"
    LIGHT = "light"
    ONE_HANDED = "one_handed"
    TWO_HANDED = "two_handed"


class Ability(StrEnum):
    STR = "str"
    AGI = "agi"


class Skill(StrEnum):
    BLADES = "blades"
    EVASION = "evasion"


class Entry(StrEnum):
    ACTOR = "actor"
    WEAPON = "weapon"
    OFF = "off"
    CONTROL = "control"
    COUNT = "count"
    MONSTER = "monster"


class Control(StrEnum):
    MANUAL = "manual"


# What a monster row gives the builder; the Go builder reads any row (BE_S08_36).
MONSTER_ROWS = {
    "bandit": {"attributes": {"str": 4, "end": 5, "agi": 4, "per": 4, "wil": 4}, "level": 1, "weapon": Prefix.WEAPON + "shortsword"},
}
# The grip a weapon's properties make: two-handed first, then light, else one-handed.
GRIPS = ((Property.TWO_HANDED, Hand.TWO_HANDED), (Property.LIGHT, Hand.LIGHT))
# A finesse weapon adds AGI to its damage; any other adds STR (docs/modules/monsters.md).
ABILITY_OF = {True: Ability.AGI, False: Ability.STR}


def weapon_row(ref):
    key = ref.removeprefix(Prefix.WEAPON)
    # A base that is an item is the item of its own key (docs/core/composition.md#a-base-that-is-an-item).
    return kernel.load_data(f"equipment/bases/weapons/{key}.json")


def main_hand(properties):
    """The mainHand word of a one-hand grip (docs/core/combat.md#attacks-by-loadout)."""
    return next((hand for prop, hand in GRIPS if prop in properties), Hand.ONE_HANDED)


def strike_of(weapon, skill_key):
    row = weapon["weapon"]
    properties = row.get("properties", [])
    return {
        "menu_loadout": {"main": main_hand(properties), "main_skill": Prefix.SKILL + skill_key, "weapon_properties": properties},
        "damage": {"type": row["damage"]["type"], "ability": ABILITY_OF[Property.FINESSE in properties]},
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
    actor = entry[Entry.ACTOR]
    sheet = {"attributes": actor["attributes"], "level": actor.get("level", 1), "skills": actor.get("skills", {})}
    numbers = kernel.run_derived({"actor": sheet, "modifiers": []})
    weapon = weapon_row(entry[Entry.WEAPON])
    strike = strike_of(weapon, weapon["weapon"]["skill"].removeprefix(Prefix.SKILL))
    skill = kernel.read_skill(sheet, strike["skill_key"])["value"]
    evasion = kernel.read_skill(sheet, Skill.EVASION)["value"]
    return [combatant(actor["name"], Side.PARTY, entry.get(Entry.CONTROL, Control.MANUAL), numbers, actor["attributes"], strike, skill, evasion,
                      entry.get(Entry.OFF, Hand.EMPTY))]


def build_foes(entry):
    key = entry[Entry.MONSTER].removeprefix(Prefix.MONSTER)
    row = MONSTER_ROWS[key]
    strike = strike_of(weapon_row(row["weapon"]), Skill.BLADES)
    sheet = kernel.run_monster_sheet({"monster": {"attributes": row["attributes"], "level": row["level"]},
                                      "read_skills": [Skill.BLADES, Skill.EVASION]})
    count = entry.get(Entry.COUNT, 1)
    control = entry.get(Entry.CONTROL, Control.MANUAL)
    built = []
    for number in range(1, count + 1):
        identity = key if count == 1 else f"{key}-{number}"
        built.append(combatant(identity, Side.FOES, control, sheet, row["attributes"], strike,
                               sheet["skills"][Skill.BLADES], sheet["skills"][Skill.EVASION], Hand.EMPTY))
    return built


BUILDERS = {Side.PARTY: build_party, Side.FOES: build_foes}


class ArenaFightersTest(unittest.TestCase):
    def test_each_case_builds_the_pinned_fighters(self):
        for case in FIXTURE["cases"]:
            with self.subTest(case["name"]):
                self.assertEqual(BUILDERS[case["side"]](case["entry"]), case["fighters"])

    def test_twins_differ_only_in_id(self):
        foes = next(case for case in FIXTURE["cases"] if case["side"] == Side.FOES)["fighters"]
        self.assertEqual({**foes[0], "id": ""}, {**foes[1], "id": ""})

    def test_a_longsword_alone_is_one_handed_and_a_shortsword_is_light(self):
        self.assertEqual(main_hand(weapon_row(Prefix.WEAPON + "longsword")["weapon"]["properties"]), Hand.ONE_HANDED)
        self.assertEqual(main_hand(weapon_row(Prefix.WEAPON + "shortsword")["weapon"]["properties"]), Hand.LIGHT)


if __name__ == "__main__":
    unittest.main()
