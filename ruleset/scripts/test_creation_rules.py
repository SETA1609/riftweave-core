"""Sex and the starting perk as creation rules (GD_S25_02, docs/core/progression.md#character-creation):
the creation block lists the sexes, the sexless creature types, and the starting perks, and a
human's Ambition raises the starting perks, not the creation-perk cap."""

import json
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

DATA = _SCRIPTS.parent / "data"

TARGET_STARTING_PERKS = "starting_perks"
TARGET_CREATION_PERKS = "creation_perks"
OPERATION_ADD = "add"
HUMAN = "human"


def creation():
    return json.loads((DATA / "progression" / "core.json").read_text())["progression"]["creation"]


def features():
    return {row["key"]: row for row in json.loads((DATA / "features" / "core.json").read_text())["features"]}


def race_traits(key):
    race = next(row for row in json.loads((DATA / "races" / "core.json").read_text())["races"] if row["key"] == key)
    return [trait["id"].rsplit("/", 1)[1] for trait in race.get("traits", [])]


def added(rule, target):
    """The rule's number after every add a human's racial traits make to the target."""
    modifiers = [m for key in race_traits(HUMAN) for m in features()[key].get("modifiers", []) if m["target"] == target]
    return rule + sum(m["value"] for m in modifiers if m["operation"] == OPERATION_ADD)


class TestCreationRules(unittest.TestCase):
    def test_the_creation_block_lists_the_sexes_and_the_sexless_types(self):
        rules = creation()
        self.assertEqual([sex["key"] for sex in rules["sexes"]], ["male", "female"])
        self.assertEqual(
            sorted(rules["sexless_creature_types"]),
            sorted(f"core:creature_type/{key}" for key in ("construct", "undead", "elemental", "ooze", "plant")),
        )
        self.assertEqual(rules["starting_perks"], 0)

    def test_every_sexless_type_is_a_creature_type(self):
        bases = {path.stem for path in (DATA / "monsters" / "bases").glob("*.json")}
        for ref in creation()["sexless_creature_types"]:
            self.assertIn(ref.rsplit("/", 1)[1], bases, ref)

    def test_a_human_takes_one_starting_perk_and_two_creation_perks(self):
        rules = creation()
        self.assertEqual(added(rules["starting_perks"], TARGET_STARTING_PERKS), 1)
        self.assertEqual(added(rules["creation_perks_max"], TARGET_CREATION_PERKS), 2)

    def test_starting_perks_is_a_modifier_target(self):
        targets = json.loads((DATA / "modifier_targets" / "core.json").read_text())["modifier_targets"]
        self.assertIn(TARGET_STARTING_PERKS, {row["key"] for row in targets})


if __name__ == "__main__":
    unittest.main()
