#!/usr/bin/env python3
"""The `options` operation of `progression` (BE_S08_24): what a character can take at a level up,
every perk worded as take_perk words it.

Run with:
    python -m unittest ruleset/scripts/test_progression_options.py
"""

import json
import unittest
from pathlib import Path

import kernel_reference as reference

DATA = Path(__file__).resolve().parent.parent / "data"
ATTRIBUTES = {"str": 5, "per": 5, "end": 5, "int": 5, "wil": 5, "agi": 5, "cha": 5, "lck": 5}


def perks():
    return [row["key"] for row in json.loads((DATA / "features" / "core.json").read_text())["features"] if row["type"] == "perk"]


class TestOptions(unittest.TestCase):
    def options(self, **more):
        return reference.run_progression({"operation": "options", "actor": {"attributes": ATTRIBUTES, "level": 1}, **more})

    def test_without_keys_every_perk_is_listed_once_in_data_order(self):
        self.assertEqual([entry["perk"] for entry in self.options()["options"]], perks())

    def test_each_entry_is_what_take_perk_says(self):
        for entry in self.options()["options"][:40]:
            asked = reference.run_progression({"operation": "take_perk", "actor": {"attributes": ATTRIBUTES, "level": 1}, "perks": {}, "perk": entry["perk"]})
            with self.subTest(perk=entry["perk"]):
                self.assertEqual(entry, asked)

    def test_a_creation_draft_has_its_eligible_starting_perks(self):
        taken = [entry["perk"] for entry in self.options()["options"] if entry["taken"]]
        self.assertTrue(all(not entry["unmet"] for entry in self.options()["options"] if entry["perk"] in taken))


if __name__ == "__main__":
    unittest.main()
