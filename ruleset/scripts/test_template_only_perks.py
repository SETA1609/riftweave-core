#!/usr/bin/env python3
"""GD_S20_16: a perk only a template grants cannot be taken at a level up.

Run with:
    python -m unittest ruleset/scripts/test_template_only_perks.py
"""

import json
import unittest
from enum import StrEnum
from pathlib import Path

import kernel_reference
import validate

DATA = Path(__file__).resolve().parent.parent / "data"
SCHEMAS = Path(__file__).resolve().parent.parent / "schemas"


class Needs(StrEnum):
    TEMPLATE = "template"


class Flag(StrEnum):
    TEMPLATE_ONLY = "template_only"


TEMPLATE_PERKS = {
    "phylactery": "lich",
    "vampiric_bite": "vampire",
    "fed_regeneration": "vampire",
    "night_sight": "vampire",
}
# A perk that any character may take, to check the flag is not spread around.
ORDINARY = "iron_fist"


def features():
    return {row["key"]: row for row in json.loads((DATA / "features" / "core.json").read_text())["features"]}


def templates():
    data = json.loads((DATA / "character_templates" / "core.json").read_text())
    return data["character_templates"]


def sheet():
    return {"attributes": {"str": 10, "per": 10, "end": 10, "int": 10, "wil": 10, "agi": 10, "cha": 10, "lck": 10}, "level": 30, "skills": {}}


class TemplateOnlyPerks(unittest.TestCase):
    def test_the_schema_has_the_flag(self):
        schema = json.loads((SCHEMAS / "feature.schema.json").read_text())
        self.assertIn(Flag.TEMPLATE_ONLY, json.dumps(schema))

    def test_the_four_rows_carry_the_flag(self):
        rows = features()
        for key in TEMPLATE_PERKS:
            self.assertIs(rows[key].get(Flag.TEMPLATE_ONLY), True, key)

    def test_no_other_perk_carries_the_flag(self):
        flagged = {key for key, row in features().items() if row.get(Flag.TEMPLATE_ONLY)}
        self.assertEqual(flagged, set(TEMPLATE_PERKS))

    def test_take_perk_refuses_each_with_a_template_entry(self):
        for key in TEMPLATE_PERKS:
            result = kernel_reference.take_perk(sheet(), {}, key)
            self.assertFalse(result["taken"], key)
            self.assertIn({"needs": Needs.TEMPLATE}, result["unmet"], key)

    def test_the_refusal_stands_even_for_a_strong_character(self):
        # The flag is not an attribute or level gate: nothing the sheet holds lifts it.
        strong = sheet() | {"level": 99}
        result = kernel_reference.take_perk(strong, {"brawler": 1}, "phylactery")
        self.assertFalse(result["taken"])

    def test_an_ordinary_perk_is_not_refused_for_a_template(self):
        result = kernel_reference.take_perk(sheet(), {"brawler": 1}, ORDINARY)
        self.assertNotIn({"needs": Needs.TEMPLATE}, result["unmet"])

    def test_the_templates_still_grant_them(self):
        granted = {
            template["key"]: {item["perk"].rsplit("/", 1)[-1] for item in template.get("perks", [])}
            for template in templates()
        }
        for key, template in TEMPLATE_PERKS.items():
            self.assertIn(key, granted[template], key)

    def test_validate_accepts_a_flagged_perk_a_template_grants(self):
        rows = [{"key": "gift", "type": "perk", Flag.TEMPLATE_ONLY: True}]
        granting = [{"key": "ghoul", "perks": [{"perk": "core:feature/gift", "rank": 1}]}]
        self.assertEqual(validate.check_template_only_perks(rows, granting), [])

    def test_validate_fails_a_flagged_perk_no_template_grants(self):
        rows = [{"key": "gift", "type": "perk", Flag.TEMPLATE_ONLY: True}]
        problems = validate.check_template_only_perks(rows, [{"key": "ghoul", "perks": []}])
        self.assertEqual(len(problems), 1)
        self.assertIn("gift", problems[0])

    def test_validate_fails_the_flag_on_a_feature_that_is_not_a_perk(self):
        rows = [{"key": "gift", "type": "racial_trait", Flag.TEMPLATE_ONLY: True}]
        granting = [{"key": "ghoul", "perks": [{"perk": "core:feature/gift", "rank": 1}]}]
        problems = validate.check_template_only_perks(rows, granting)
        self.assertEqual(len(problems), 1)
        self.assertIn("gift", problems[0])

    def test_the_real_data_passes_the_check(self):
        self.assertEqual(validate.check_template_only_perks(list(features().values()), templates()), [])


if __name__ == "__main__":
    unittest.main()
