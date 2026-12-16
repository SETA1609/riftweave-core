#!/usr/bin/env python3
"""The perk verdicts (GD_S01_03): every perk judged once, no retired key left behind.

Run with:
    python -m unittest ruleset/scripts/test_perk_verdicts.py
"""

import json
import sys
import unittest
from pathlib import Path

_SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(_SCRIPTS))

import perk_verdicts  # noqa: E402
from perk_verdicts import Verdict  # noqa: E402

ROOT = _SCRIPTS.parent.parent
ISSUE = "GD_S01_03_perk-throughput-veto"
RECORD = ROOT / "docs" / "decisions" / f"{ISSUE}.md"
FRAGMENT = ROOT / "changes" / f"{ISSUE}.md"
FEATURES = ROOT / "ruleset" / "data" / "features" / "core.json"
BREAKING = "(breaking)"

TABLE = """| key | verdict | into | reason |
| --- | --- | --- | --- |
| alpha | keep |  | taken by 6 builds |
| beta | merge | alpha | the same effect as alpha |
| gamma | rename | delta | the label said nothing |
| epsilon | cut |  | adds a free action no level band answers |
"""


def perk_keys():
    return {f["key"] for f in json.loads(FEATURES.read_text())["features"] if f["type"] == "perk"}


def record_rows():
    return perk_verdicts.parse_verdicts(RECORD.read_text())


class TestParser(unittest.TestCase):
    def test_reads_every_row_in_order(self):
        rows = perk_verdicts.parse_verdicts(TABLE)
        self.assertEqual([r.key for r in rows], ["alpha", "beta", "gamma", "epsilon"])
        self.assertEqual([r.verdict for r in rows], [Verdict.KEEP, Verdict.MERGE, Verdict.RENAME, Verdict.CUT])
        self.assertEqual(rows[1].into, "alpha")
        self.assertEqual(rows[3].into, "")
        self.assertEqual(rows[0].reason, "taken by 6 builds")

    def test_refuses_what_a_row_may_not_be(self):
        bad = {
            "unknown verdict": TABLE.replace("| keep |", "| maybe |"),
            "duplicate key": TABLE + "| alpha | keep |  | again |\n",
            "empty reason": TABLE.replace("taken by 6 builds", ""),
            "merge without into": TABLE.replace("| merge | alpha |", "| merge |  |"),
            "keep with into": TABLE.replace("| keep |  |", "| keep | beta |"),
        }
        for name, text in bad.items():
            with self.subTest(name):
                with self.assertRaises(ValueError):
                    perk_verdicts.parse_verdicts(text)

    def test_retired_keys_are_merge_rename_and_cut(self):
        rows = perk_verdicts.parse_verdicts(TABLE)
        self.assertEqual(perk_verdicts.retired_keys(rows), {"beta", "gamma", "epsilon"})

    def test_floor_defaults_to_sixty_and_reads_a_moved_one(self):
        self.assertEqual(perk_verdicts.perk_floor(TABLE), 60)
        self.assertEqual(perk_verdicts.perk_floor("- **Perk floor:** 48\n" + TABLE), 48)

    def test_references_finds_a_whole_word_only(self):
        found = perk_verdicts.references({"hardened_hide"}, ROOT)
        self.assertIn("hardened_hide", found)
        self.assertIn("ruleset/data/features/core.json", found["hardened_hide"])
        self.assertEqual(perk_verdicts.references({"no_such_perk_zz"}, ROOT), {})


class TestRecord(unittest.TestCase):
    def test_the_decision_record_has_a_table(self):
        self.assertTrue(RECORD.is_file(), f"{RECORD.relative_to(ROOT)} is missing")
        self.assertTrue(record_rows())

    def test_every_perk_has_one_verdict(self):
        """A perk is a row, or the survivor a merge or rename row names; none is left unjudged."""
        rows = record_rows()
        unjudged = perk_keys() - {r.key for r in rows} - {r.into for r in rows if r.into}
        self.assertEqual(unjudged, set(), "perks with no verdict")

    def test_the_table_names_no_stranger(self):
        """A row is a current perk or a perk the record retires; renamed-to keys are current."""
        rows = record_rows()
        retired = perk_verdicts.retired_keys(rows)
        for row in rows:
            if row.key in retired:
                continue
            self.assertIn(row.key, perk_keys(), f"{row.key} is judged but is not a perk")

    def test_a_retired_key_is_gone_from_the_catalogue(self):
        retired = perk_verdicts.retired_keys(record_rows())
        self.assertEqual(retired & {f["key"] for f in json.loads(FEATURES.read_text())["features"]}, set())

    def test_the_survivor_of_a_merge_or_rename_exists(self):
        for row in record_rows():
            if row.verdict in (Verdict.MERGE, Verdict.RENAME):
                with self.subTest(key=row.key):
                    self.assertIn(row.into, perk_keys())

    def test_no_file_still_names_a_retired_key(self):
        left = perk_verdicts.references(perk_verdicts.retired_keys(record_rows()), ROOT)
        self.assertEqual(left, {})

    def test_the_perk_floor_holds(self):
        self.assertGreaterEqual(len(perk_keys()), perk_verdicts.perk_floor(RECORD.read_text()))

    def test_retired_keys_are_marked_breaking_in_the_changelog(self):
        retired = sorted(perk_verdicts.retired_keys(record_rows()))
        if not retired:
            self.skipTest("no key retired")
        self.assertTrue(FRAGMENT.is_file(), f"{FRAGMENT.relative_to(ROOT)} is missing")
        text = FRAGMENT.read_text()
        self.assertIn(BREAKING, text)
        for key in retired:
            with self.subTest(key=key):
                self.assertIn(key, text)


if __name__ == "__main__":
    unittest.main()
