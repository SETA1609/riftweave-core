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
    LOADER = "S20-modules-off-by-default"
    MELEE = "S21-melee-tactics-module"
    ACTION_POINTS = "S22-tactical-ap-module"
    SPELLS = "S23-spell-building-module"
    GEAR = "S24-materials-module"
    SKILLS = "S25-full-skills-module"
    WORLD = "S26-wilderness-module"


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
        for number in range(20, 27):
            with self.subTest(story=number):
                self.assertRegex(release, rf"Needs:.*QA_S{number}_\d\d_")


if __name__ == "__main__":
    unittest.main()
