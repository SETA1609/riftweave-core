#!/usr/bin/env python3
"""OPS_S00_20 (docs/issues/README.md#how-an-issue-closes): an issue's directory is its status, so no
issue file has a Status line; a closed issue has its Merged or Dropped line and is ticked in the
Closed issues checklist of its story; closed/ is flushed at 10 files, so it holds fewer; and an issue
is in one place only. PO_S00_10's four PO issues, which merged with Status todo (#414, #424, #455,
#473), stay ticked with their merges."""
import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
ISSUES = ROOT / "docs" / "issues"
STORIES = ROOT / "docs" / "stories"
FLUSH_AT = 10
STATUS_LINE = re.compile(r"^- Status:", re.M)
CLOSED_LINE = re.compile(r"^- (Merged: #\d+(, #\d+)*, \d{4}-\d{2}-\d{2}|Dropped: .+)", re.M)
TICKED = re.compile(r"^- \[x\] `(?P<issue_id>[^`]+)` (?P<rest>.*)$", re.M)
MERGED_STUCK = {
    "PO_S20_10_template-grant-answer": "#414, 2026-11-20",
    "PO_S21_01_file-srd-book-issues": "#424, 2026-11-20",
    "PO_S23_01_file-tui-retirement-issues": "#455, 2026-11-23",
    "PO_S24_01_file-go-refactor-issues": "#473, 2026-11-24",
}


def ticked_issues() -> dict[str, list[tuple[str, str]]]:
    """Each ticked issue id with the (story file, rest of the line) of every tick."""
    ticks: dict[str, list[tuple[str, str]]] = {}
    for story in sorted(STORIES.glob("*.md")):
        for match in TICKED.finditer(story.read_text(encoding="utf-8")):
            ticks.setdefault(match.group("issue_id"), []).append((story.name, match.group("rest")))
    return ticks


def story_file_of(issue_id: str) -> str | None:
    match = re.search(r"_(S[0-9]{2})_", issue_id)
    if match is None:
        return None
    return next(path.name for path in STORIES.glob(f"{match.group(1)}-*.md"))


class TestIssueFiles(unittest.TestCase):
    def test_no_issue_file_has_a_status_line(self):
        for path in sorted(ISSUES.glob("*/*.md")):
            with self.subTest(issue=path.stem):
                self.assertNotRegex(path.read_text(encoding="utf-8"), STATUS_LINE)

    def test_an_issue_is_in_one_place(self):
        opened = {path.stem for path in (ISSUES / "open").glob("*.md")}
        closed = {path.stem for path in (ISSUES / "closed").glob("*.md")}
        self.assertEqual(opened & closed, set())
        self.assertEqual(opened & set(ticked_issues()), set())
        self.assertEqual([issue for issue, ticks in ticked_issues().items() if len(ticks) > 1], [])

    def test_every_closed_issue_is_closed_and_ticked_in_its_story(self):
        ticks = ticked_issues()
        for path in sorted((ISSUES / "closed").glob("*.md")):
            with self.subTest(issue=path.stem):
                self.assertRegex(path.read_text(encoding="utf-8"), CLOSED_LINE)
                self.assertIn(path.stem, ticks)
                expected_story = story_file_of(path.stem)
                if expected_story is not None:
                    self.assertEqual(ticks[path.stem][0][0], expected_story)

    def test_the_closed_folder_is_flushed(self):
        self.assertLess(len(list((ISSUES / "closed").glob("*.md"))), FLUSH_AT)

    def test_the_stuck_po_issues_are_ticked_with_their_merge(self):
        ticks = ticked_issues()
        for issue, merged in MERGED_STUCK.items():
            with self.subTest(issue=issue):
                self.assertIn(issue, ticks, f"{issue} is not ticked in a story")
                self.assertIn(f"({merged}", ticks[issue][0][1])


if __name__ == "__main__":
    unittest.main()
