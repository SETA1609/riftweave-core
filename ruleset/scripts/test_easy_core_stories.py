#!/usr/bin/env python3
"""PO_S00_69: the easy core and its modules are planned before 1.0, one story per split."""
import re
import unittest
from enum import StrEnum
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
STORIES = ROOT / "docs" / "stories"
OPEN_ISSUES = ROOT / "docs" / "issues" / "open"


class Story(StrEnum):
    LOADER = "S09-modules-and-presets"
    MELEE = "S10-melee-tactics-module"
    ACTION_POINTS = "S11-tactical-ap-module"
    SPELLS = "S24-spell-building-module"
    GEAR = "S23-materials-module"
    SKILLS = "S26-full-skills-module"
    WORLD = "S25-wilderness-module"


LEVELS = "S27-play-level-1-to-30"
MODULE_TYPE = re.compile(r"^\*\*Type:\*\* module, overrides S\d\d", re.M)


class TestEasyCoreStories(unittest.TestCase):
    def test_every_story_is_filed_and_indexed(self):
        index = (STORIES / "README.md").read_text(encoding="utf-8")
        for story in (*Story, LEVELS):
            with self.subTest(story=story):
                self.assertTrue((STORIES / f"{story}.md").is_file())
                self.assertIn(f"{story}.md", index)

    def test_every_split_is_a_module_checked_on_and_off(self):
        for story in Story:
            if story is Story.LOADER:
                continue
            with self.subTest(story=story):
                text = (STORIES / f"{story}.md").read_text(encoding="utf-8")
                self.assertRegex(text, MODULE_TYPE)
                self.assertIn("with the module on and off", text)

    def test_the_release_waits_for_every_split(self):
        release = next(OPEN_ISSUES.glob("PO_S28_*_licensing-audit-tag-v1.md")).read_text(encoding="utf-8")
        for number in (9, 10, 11, 23, 24, 25, 26):
            with self.subTest(story=number):
                self.assertRegex(release, rf"Needs:.*QA_S{number:02d}_\d\d_")

    def test_the_module_choice_comes_before_the_play_pages(self):
        for story in ("S12-buy-carry-equip", "S15-play-sessions"):
            with self.subTest(story=story):
                self.assertTrue((STORIES / f"{story}.md").is_file())

    def test_the_srd_book_has_a_starter_booklet(self):
        self.assertEqual(len(list(OPEN_ISSUES.glob("*_S43_*_starter-booklet*.md"))), 2)


if __name__ == "__main__":
    unittest.main()
