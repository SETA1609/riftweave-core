"""Contract for the documentation date checker and stamping command."""
import datetime
import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).with_name("check_modified.py")
STAMP = SCRIPT.parents[2] / "scripts/stamp-modified.sh"
TODAY = datetime.date.today().isoformat()
OLD = "2001-01-01"


class StampTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        self.git("init", "-q")
        self.git("config", "user.name", "Doc test")
        self.git("config", "user.email", "docs@example.org")
        self.write("old.md", f"# Old\n\nModified: {OLD}\n\nOld text\n")
        self.git("add", ".")
        self.git("commit", "-qm", "base")
        self.git("update-ref", "refs/remotes/origin/main", "HEAD")

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.root, text=True)

    def write(self, name, text):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text)
        self.git("add", name)
        return path

    def check_docs(self, valid):
        result = subprocess.run(["python", SCRIPT, "--base", "origin/main"], cwd=self.root,
                                capture_output=True, text=True)
        self.assertEqual(result.returncode, 0 if valid else 1, result.stdout + result.stderr)
        return result.stdout + result.stderr

    def test_title_and_stale_body(self):
        self.check_docs(True)
        self.write("old.md", f"# Old\n\nModified: {OLD}\n\nNew text\n")
        self.assertIn("old.md", self.check_docs(False))
        self.write("old.md", f"# Old\n\nModified: {TODAY}\n\nNew text\n")
        self.check_docs(True)

    def test_issue_and_decision_positions(self):
        self.write("docs/issues/open/A.md", f"#### A\n- Needs: —\n- Modified: {TODAY}\n- Do: Test\n")
        self.write("docs/decisions/A.md", f"# A\n\nDate: {OLD}\nModified: {TODAY}\n")
        self.check_docs(True)
        self.write("docs/issues/open/A.md", f"#### A\n- Modified: {TODAY}\n- Needs: —\n")
        self.assertIn("A.md", self.check_docs(False))

    def test_exclusions_and_rename(self):
        for name in ("changes/A.md", "docs/issues/order.md", "docs/decisions.md"):
            self.write(name, "# Generated\n")
        self.git("mv", "old.md", "new name.md")
        self.check_docs(True)

    def test_stamp_is_idempotent(self):
        path = self.write("new name.md", "# New\n\nText\n")
        self.assertIn("new name.md", self.check_docs(False))
        for _ in range(2):
            subprocess.run(["bash", STAMP], cwd=self.root, check=True)
            self.assertEqual(path.read_text(), f"# New\n\nModified: {TODAY}\n\nText\n")
        self.check_docs(True)
