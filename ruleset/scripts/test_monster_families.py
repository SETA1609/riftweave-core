"""GD_S02_10: monsters/core.json is split into one file per family, and no row changed.

The fixture ruleset/tests/fixtures/monster_rows.json was taken from core.json before the split: the
keys of each family in file order, and the SHA-256 of every row (canonical JSON, sorted keys).
"""
import hashlib
import json
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MONSTERS = ROOT / "data" / "monsters"
FIXTURE = json.loads((ROOT / "tests" / "fixtures" / "monster_rows.json").read_text())
CREATURE_TYPE = "core:creature_type/"
MONSTER = "core:monster/"


def rows_of(path):
    return json.loads(path.read_text())["monsters"]


def digest(row):
    return hashlib.sha256(json.dumps(row, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


class MonsterFamiliesTest(unittest.TestCase):
    def test_core_json_is_gone(self):
        self.assertFalse((MONSTERS / "core.json").exists())

    def test_each_family_has_its_file_with_its_rows_in_order(self):
        for family, keys in FIXTURE["families"].items():
            path = MONSTERS / f"{family}.json"
            self.assertTrue(path.exists(), f"{family}.json is missing")
            document = json.loads(path.read_text())
            self.assertEqual(document["$schema"], "../../schemas/monster.schema.json", family)
            self.assertEqual([row["key"] for row in rows_of(path)], keys, family)

    def test_no_row_changed_and_none_is_lost_or_added(self):
        found = {}
        for family in FIXTURE["families"]:
            for row in rows_of(MONSTERS / f"{family}.json"):
                self.assertNotIn(row["key"], found, f"{row['key']} is in two files")
                found[row["key"]] = digest(row)
        self.assertEqual(found, FIXTURE["digests"])

    def test_a_file_holds_only_its_own_family(self):
        by_key = {key: family for family, keys in FIXTURE["families"].items() for key in keys}
        for family in FIXTURE["families"]:
            for row in rows_of(MONSTERS / f"{family}.json"):
                self.assertEqual(by_key[row["key"]], family, row["key"])

    def test_no_other_monster_file_exists(self):
        names = sorted(path.name for path in MONSTERS.glob("*.json"))
        want = sorted([f"{family}.json" for family in FIXTURE["families"]] + ["templates.json"])
        self.assertEqual(names, want)


if __name__ == "__main__":
    unittest.main()
