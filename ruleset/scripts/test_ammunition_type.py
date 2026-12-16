#!/usr/bin/env python3
"""A ranged shot's damage type is the round's (GD_S17_15).

Run with:
    python -m unittest ruleset/scripts/test_ammunition_type.py
"""

import copy
import json
import sys
import unittest
from enum import StrEnum
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import ammunition_type  # noqa: E402
import validate  # noqa: E402

DATA = _SCRIPTS.parent / "data"
SCHEMAS = _SCRIPTS.parent / "schemas"
BASES = DATA / "equipment" / "bases" / "weapons"
AMMUNITION = DATA / "equipment" / "ammunition.json"
PREFIX = ammunition_type.AMMUNITION_PREFIX


class Property(StrEnum):
    AMMUNITION = "ammunition"
    THROWN = "thrown"


class Kind(StrEnum):
    ARROW = "arrow"
    BOLT = "bolt"
    BULLET = "bullet"
    SCATTER = "scatter"
    STONE = "stone"


class DamageType(StrEnum):
    PIERCING = "piercing"
    BLUDGEONING = "bludgeoning"
    FIRE = "fire"


DEFAULT_TYPES = {
    Kind.ARROW: DamageType.PIERCING,
    Kind.BOLT: DamageType.PIERCING,
    Kind.BULLET: DamageType.PIERCING,
    Kind.SCATTER: DamageType.PIERCING,
    Kind.STONE: DamageType.BLUDGEONING,
}


def bases():
    return [json.loads(path.read_text()) for path in sorted(BASES.glob("*.json"))]


def fires(base):
    return Property.AMMUNITION in base["weapon"].get("properties", [])


def ammunition_rows():
    return json.loads(AMMUNITION.read_text())["equipment"]


def plain(row):
    round_ = row["ammunition"]
    return "burst_radius" not in round_ and "effects" not in round_


class TestBases(unittest.TestCase):
    def test_a_ranged_base_holds_no_damage_type(self):
        ranged = [b for b in bases() if fires(b)]
        self.assertTrue(ranged)
        for base in ranged:
            with self.subTest(base=base["key"]):
                self.assertNotIn("type", base["weapon"]["damage"])

    def test_every_other_base_keeps_its_damage_type(self):
        for base in bases():
            if not fires(base):
                with self.subTest(base=base["key"]):
                    self.assertIn("type", base["weapon"]["damage"])


class TestDefaultRounds(unittest.TestCase):
    def test_each_kind_has_one_plain_row_that_holds_the_type(self):
        for kind, damage_type in DEFAULT_TYPES.items():
            rows = [r for r in ammunition_rows() if r["ammunition"]["kind"] == kind and plain(r)]
            with self.subTest(kind=kind):
                self.assertEqual(len(rows), 1)
                self.assertEqual(rows[0]["ammunition"].get("damage_type"), damage_type)

    def test_every_elemental_row_still_holds_its_type(self):
        for row in ammunition_rows():
            if not plain(row):
                with self.subTest(row=row["key"]):
                    self.assertIn("damage_type", row["ammunition"])


class TestFunctions(unittest.TestCase):
    def test_default_round_is_the_plain_row_of_the_kind(self):
        self.assertEqual(ammunition_type.default_round(Kind.ARROW), PREFIX + "arrows")
        self.assertEqual(ammunition_type.default_round(Kind.BOLT), PREFIX + "crossbow_bolts")
        self.assertEqual(ammunition_type.default_round(Kind.STONE), PREFIX + "sling_stones")

    def test_a_kind_with_no_row_is_refused(self):
        with self.assertRaises(ValueError):
            ammunition_type.default_round("dart")

    def test_the_same_bow_is_piercing_with_an_arrow_and_the_rounds_type_with_an_elemental_one(self):
        bow = {"properties": [Property.AMMUNITION, "two_handed"], "ammo": Kind.ARROW, "damage": {"dice": "1d6"}}
        self.assertEqual(ammunition_type.shot_damage_type(bow), DamageType.PIERCING)
        self.assertEqual(ammunition_type.shot_damage_type(bow, PREFIX + "arrows"), DamageType.PIERCING)
        crossbow = {**bow, "ammo": Kind.BOLT}
        self.assertEqual(ammunition_type.shot_damage_type(crossbow, PREFIX + "fire_bolts"), DamageType.FIRE)

    def test_a_sling_with_no_round_named_throws_a_stone(self):
        sling = {"properties": [Property.AMMUNITION], "ammo": Kind.STONE, "damage": {"dice": "1d4"}}
        self.assertEqual(ammunition_type.shot_damage_type(sling), DamageType.BLUDGEONING)

    def test_a_thrown_weapon_keeps_its_own_type(self):
        axe = {"properties": [Property.THROWN], "damage": {"dice": "1d6", "type": "slashing"}}
        self.assertEqual(ammunition_type.shot_damage_type(axe), "slashing")

    def test_a_round_that_is_no_ammunition_row_is_refused(self):
        bow = {"properties": [Property.AMMUNITION], "ammo": Kind.ARROW, "damage": {"dice": "1d6"}}
        with self.assertRaises(ValueError):
            ammunition_type.shot_damage_type(bow, PREFIX + "longsword")


class TestSchema(unittest.TestCase):
    def setUp(self):
        self.store = validate.load_store()
        uri = (SCHEMAS / "equipment.schema.json").as_uri()
        self.validator = validate.schema_validator(self.store[uri], uri, self.store)

    def wrapped(self, base):
        return {"$schema": "../../schemas/equipment.schema.json", "equipment": [base]}

    def error(self, base):
        return validate.first_schema_error(self.validator, self.wrapped(base))

    def row(self, path):
        return json.loads((DATA / "equipment" / path).read_text())

    def test_a_ranged_row_without_a_type_is_valid(self):
        bow = copy.deepcopy(next(b for b in bases() if b["key"] == "shortbow"))
        bow["weapon"]["damage"].pop("type", None)
        self.assertIsNone(self.error(bow))

    def test_a_melee_row_without_a_type_is_refused(self):
        sword = copy.deepcopy(next(b for b in bases() if b["key"] == "longsword"))
        del sword["weapon"]["damage"]["type"]
        self.assertIsNotNone(self.error(sword))

    def test_a_thrown_row_without_a_type_is_refused(self):
        axe = copy.deepcopy(next(b for b in bases() if b["key"] == "throwing_axe"))
        del axe["weapon"]["damage"]["type"]
        self.assertIsNotNone(self.error(axe))


if __name__ == "__main__":
    unittest.main()
