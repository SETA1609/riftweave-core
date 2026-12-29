"""Check tracked Markdown dates against --base REF, or stamp changed paths with --stamp.

Runs in the caller's repository (the current working directory), wherever
this script itself lives. Modes: check (default), --stamp, --backfill.
"""
import argparse
import datetime
import re
import subprocess
import sys
from pathlib import Path

MODE_CHECK = "check"
MODE_STAMP = "stamp"
MODE_BACKFILL = "backfill"

KIND_ISSUE = "issue"
KIND_DECISION = "decision"
KIND_TITLE = "title"
KIND_TITLE_ANY = "title_any"
KIND_LEADING = "leading"

STAMP_DATE_RE = re.compile(r"^(?:- )?Modified:\s*(\d{4}-\d{2}-\d{2})\s*$")
STAMP_LINE_RE = re.compile(r"^(?:- )?Modified:\s*\d{4}-\d{2}-\d{2}\b.*$")
ISSUE_STAMP_RE = re.compile(r"^- Modified:\s*(\d{4}-\d{2}-\d{2})\s*$")
TITLE_STAMP_RE = re.compile(r"^Modified:\s*(\d{4}-\d{2}-\d{2})\s*$")
NEEDS_RE = re.compile(r"^- Needs:")
DATE_LINE_RE = re.compile(r"^Date:")
TITLE_RE = re.compile(r"^#\s")
HEADING_RE = re.compile(r"^#{1,6}\s")
FENCE_RE = re.compile(r"^\s{0,3}(`{3,}|~{3,})")

EXCLUDED_FILES = frozenset({"docs/decisions.md", "docs/issues/order.md"})
DECISIONS_README = "docs/decisions/README.md"
ISSUE_DIR = ("docs", "issues")


def is_excluded(rel):
    parts = rel.split("/")
    if rel in EXCLUDED_FILES:
        return True
    return parts[0] == "changes"


def fenced_indices(lines):
    """Indices of lines in fenced code blocks, delimiters included.

    Example stamps and headings inside a fence are not the document's own.
    """
    fenced = set()
    marker = None
    length = 0
    for index, line in enumerate(lines):
        match = FENCE_RE.match(line)
        if marker is None:
            if match:
                marker = match.group(1)[0]
                length = len(match.group(1))
                fenced.add(index)
        else:
            fenced.add(index)
            if (match and match.group(1)[0] == marker
                    and len(match.group(1)) >= length
                    and not line[match.end():].strip()):
                marker = None
    return fenced


def find_line(lines, pattern):
    fenced = fenced_indices(lines)
    for index, line in enumerate(lines):
        if index not in fenced and pattern.match(line):
            return index
    return None


def kind_of(rel, lines):
    """Return the stamp kind for a path, or None when no stamp applies."""
    if is_excluded(rel):
        return None
    parts = tuple(rel.split("/"))
    if parts[:2] == ISSUE_DIR:
        if find_line(lines, NEEDS_RE) is not None:
            return KIND_ISSUE
        if find_line(lines, HEADING_RE) is not None:
            return KIND_TITLE_ANY
        return KIND_LEADING
    if parts[:2] == ("docs", "decisions") and rel != DECISIONS_README:
        if find_line(lines, DATE_LINE_RE) is not None:
            return KIND_DECISION
        if find_line(lines, TITLE_RE) is not None:
            return KIND_TITLE
        return KIND_LEADING
    if find_line(lines, TITLE_RE) is not None:
        return KIND_TITLE
    return KIND_LEADING


def heading_index(lines, kind):
    pattern = HEADING_RE if kind == KIND_TITLE_ANY else TITLE_RE
    return find_line(lines, pattern)


def parse_date(text):
    try:
        return datetime.date.fromisoformat(text)
    except ValueError:
        return None


def stamp_state(rel, lines):
    """Return (kind, date-or-None, error-or-None) for a document's lines."""
    kind = kind_of(rel, lines)
    if kind is None:
        return None, None, None
    pattern = ISSUE_STAMP_RE if kind == KIND_ISSUE else TITLE_STAMP_RE
    fenced = fenced_indices(lines)
    found = []
    for index, line in enumerate(lines):
        if index in fenced:
            continue
        match = pattern.match(line)
        if match:
            found.append((index, match.group(1)))
    if not found:
        return kind, None, "missing Modified stamp in its required place"
    if len(found) > 1:
        return kind, None, "duplicate Modified stamps"
    index, date_text = found[0]
    date = parse_date(date_text)
    if date is None or date.isoformat() != date_text:
        return kind, None, "Modified stamp is not a valid YYYY-MM-DD date"
    placed = {
        KIND_ISSUE: index > 0 and NEEDS_RE.match(lines[index - 1]) is not None,
        KIND_DECISION: index > 0 and DATE_LINE_RE.match(lines[index - 1]) is not None,
    }
    if kind in placed:
        if not placed[kind]:
            return kind, date, "Modified stamp is not in its required place"
        return kind, date, None
    if kind == KIND_LEADING:
        if index != 0 or (len(lines) > 1 and lines[1] != ""):
            return kind, date, "Modified stamp is not in its required place"
        return kind, date, None
    heading = heading_index(lines, kind)
    if index != heading + 2 or lines[heading + 1] != "":
        return kind, date, "Modified stamp is not in its required place"
    return kind, date, None


def read_document(path):
    raw = path.read_bytes()
    text = raw.decode("utf-8", errors="surrogateescape")
    newline = "\r\n" if "\r\n" in text else "\n"
    has_final_newline = text.endswith(("\n", "\r"))
    return text.splitlines(), newline, has_final_newline


def retained_modified_date(path):
    """The existing valid title Modified date at path, else today.

    Generators keep a page's stamp when they rewrite it for an unchanged
    page, and use today's date for a new page or one whose title stamp is
    missing or invalid. Dates in fenced examples are not the page's stamp.
    """
    today = datetime.date.today().isoformat()
    try:
        lines, _, _ = read_document(Path(path))
    except OSError:
        return today
    heading = heading_index(lines, KIND_TITLE)
    if heading is None or heading + 2 >= len(lines) or lines[heading + 1] != "":
        return today
    stamp_index = heading + 2
    if stamp_index in fenced_indices(lines):
        return today
    match = TITLE_STAMP_RE.match(lines[stamp_index])
    if not match:
        return today
    date = parse_date(match.group(1))
    if date is None or date.isoformat() != match.group(1):
        return today
    return match.group(1)


def write_document(path, lines, newline, has_final_newline):
    text = newline.join(lines)
    if has_final_newline and lines:
        text += newline
    path.write_bytes(text.encode("utf-8", errors="surrogateescape"))


def without_stamps(lines):
    """Drop stamp lines, collapsing a blank run left around a dropped line."""
    kept = []
    removed_at = []
    fenced = fenced_indices(lines)
    for index, line in enumerate(lines):
        if index not in fenced and STAMP_LINE_RE.match(line):
            removed_at.append(len(kept))
            continue
        kept.append(line)
    for at in sorted(removed_at, reverse=True):
        while 0 < at < len(kept) and kept[at - 1] == "" and kept[at] == "":
            del kept[at]
    return kept


def set_stamp(lines, rel, date_text):
    """Return lines with the stamp set to date_text in its required place.

    Existing stamp lines anywhere are removed first, so a misplaced stamp
    moves; every other line is preserved verbatim.
    """
    kind = kind_of(rel, lines)
    if kind is None:
        return None
    kept = without_stamps(lines)
    if kind == KIND_TITLE_ANY and heading_index(kept, kind) is None:
        return None
    if kind == KIND_TITLE and heading_index(kept, kind) is None:
        return None
    stamp = "- Modified: " + date_text if kind == KIND_ISSUE else "Modified: " + date_text
    if kind == KIND_LEADING:
        while kept and kept[0] == "":
            kept.pop(0)
        kept.insert(0, stamp)
        if len(kept) > 1:
            kept.insert(1, "")
        return kept
    anchors = {
        KIND_ISSUE: lambda: find_line(kept, NEEDS_RE),
        KIND_DECISION: lambda: find_line(kept, DATE_LINE_RE),
    }
    anchor = anchors.get(kind)
    if anchor is not None:
        index = anchor()
        if index is None:
            return None
        kept.insert(index + 1, stamp)
        return kept
    heading = heading_index(kept, kind)
    if heading + 1 >= len(kept) or kept[heading + 1] != "":
        kept.insert(heading + 1, "")
    kept.insert(heading + 2, stamp)
    if heading + 3 < len(kept) and kept[heading + 3] != "":
        kept.insert(heading + 3, "")
    return kept


def normalized(lines):
    out = []
    fenced = fenced_indices(lines)
    for index, line in enumerate(lines):
        if index not in fenced and STAMP_LINE_RE.match(line):
            continue
        if line == "" and (not out or out[-1] == ""):
            continue
        out.append(line)
    while out and out[-1] == "":
        out.pop()
    return out


class Repo:
    def __init__(self):
        self.root = Path(self.git("rev-parse", "--show-toplevel").strip())

    def git(self, *args, check=True):
        result = subprocess.run(
            ["git", *args], cwd=self.root if hasattr(self, "root") else None,
            capture_output=True, text=True)
        if check and result.returncode != 0:
            raise RuntimeError(f"git {' '.join(args)} failed: {result.stderr.strip()}")
        return result.stdout

    def git_bytes(self, *args):
        result = subprocess.run(["git", *args], cwd=self.root, capture_output=True)
        if result.returncode != 0:
            return None
        return result.stdout

    def tracked(self, include_untracked):
        args = ["ls-files", "-z", "--cached"]
        if include_untracked:
            args += ["--others", "--exclude-standard"]
        names = self.git(*args).split("\0")
        return sorted(name for name in names if name.endswith(".md"))

    def merge_base(self, base):
        result = subprocess.run(
            ["git", "merge-base", base, "HEAD"], cwd=self.root,
            capture_output=True, text=True)
        if result.returncode == 0 and result.stdout.strip():
            return result.stdout.strip()
        resolved = self.git("rev-parse", "--verify", base + "^{commit}").strip()
        return resolved

    def commit_date(self, ref):
        text = self.git("show", "-s", "--format=%cs", ref).strip()
        return parse_date(text)

    def changed(self, merge_base):
        """Map each changed .md path to its merge-base path (renames paired)."""
        out = self.git("diff", "--name-status", "-z", "--find-renames",
                       merge_base, "--")
        tokens = [token for token in out.split("\0")]
        changed = {}
        index = 0
        while index < len(tokens):
            status = tokens[index]
            index += 1
            if not status:
                continue
            if status[0] in "RC":
                old, new = tokens[index], tokens[index + 1]
                index += 2
                if new.endswith(".md"):
                    changed[new] = old
            else:
                path = tokens[index]
                index += 1
                if path.endswith(".md") and status != "D":
                    changed[path] = path
        cached = set(self.git("ls-files", "--cached", "-z").split("\0"))
        for path in self.tracked(include_untracked=True):
            if path not in cached and (self.root / path).is_file():
                changed.setdefault(path, None)
        return changed

    def blob_lines(self, ref, rel):
        raw = self.git_bytes("show", f"{ref}:{rel}")
        if raw is None:
            return None
        return raw.decode("utf-8", errors="surrogateescape").splitlines()

    def historical_date(self, ref, rel):
        text = self.git("log", "-1", "--format=%cs", ref, "--", rel).strip()
        return text or None

    def last_change_date(self, rel):
        return self.historical_date("HEAD", rel)


def is_stamp_only(repo, merge_base, rel, old_rel, new_lines, stamp_date):
    """True when the only change is inserting the correct historical stamp."""
    if old_rel is None or stamp_date is None:
        return False
    old_lines = repo.blob_lines(merge_base, old_rel)
    if old_lines is None:
        return False
    historical = repo.historical_date(merge_base, old_rel)
    if historical is None or stamp_date.isoformat() != historical:
        return False
    return normalized(old_lines) == normalized(new_lines)


def is_pure_rename(repo, merge_base, rel, old_rel, path):
    if old_rel is None or old_rel == rel:
        return False
    old_raw = repo.git_bytes("show", f"{merge_base}:{old_rel}")
    return old_raw is not None and old_raw == path.read_bytes()


def load(repo, rel):
    path = repo.root / rel
    lines, newline, has_final = read_document(path)
    return path, lines, newline, has_final


def documents(repo):
    for rel in repo.tracked(include_untracked=True):
        path = repo.root / rel
        if path.is_file():
            yield rel, path


def run_check(repo, base):
    today = datetime.date.today()
    merge_base = repo.merge_base(base)
    base_date = repo.commit_date(merge_base)
    changed = repo.changed(merge_base)
    errors = []
    for rel, path in documents(repo):
        lines, _, _ = read_document(path)
        kind, stamp_date, error = stamp_state(rel, lines)
        if kind is None:
            continue
        if error:
            errors.append(f"{rel}: {error}")
            continue
        if rel not in changed:
            continue
        old_rel = changed[rel]
        if old_rel != rel and is_pure_rename(repo, merge_base, rel, old_rel, path):
            continue
        if is_stamp_only(repo, merge_base, rel, old_rel, lines, stamp_date):
            continue
        if stamp_date > today:
            errors.append(f"{rel}: Modified date {stamp_date} is after today")
        elif stamp_date < base_date:
            errors.append(
                f"{rel}: Modified date {stamp_date} is before the merge base date {base_date}")
    for line in errors:
        print(line)
    return 1 if errors else 0


def stamp_paths(repo, base, backfill):
    merge_base = None if backfill else repo.merge_base(base)
    today_text = datetime.date.today().isoformat()
    if backfill:
        targets = {rel: rel for rel in repo.tracked(include_untracked=False)}
    else:
        targets = repo.changed(merge_base)
    for rel, old_rel in sorted(targets.items()):
        path = repo.root / rel
        if not path.is_file():
            continue
        lines, newline, has_final = read_document(path)
        if kind_of(rel, lines) is None:
            continue
        if heading_applies(rel, lines) is False:
            continue
        date_text = repo.last_change_date(rel) if backfill else today_text
        if date_text is None:
            date_text = today_text
        if backfill:
            new_lines = set_stamp(lines, rel, date_text)
        else:
            _, stamp_date, error = stamp_state(rel, lines)
            if (error is None and stamp_date is not None and old_rel is not None
                    and is_pure_rename(repo, merge_base, rel, old_rel, path)):
                continue
            if (error is None and stamp_date is not None
                    and is_stamp_only(repo, merge_base, rel, old_rel, lines, stamp_date)):
                continue
            new_lines = set_stamp(lines, rel, date_text)
        if new_lines is not None and new_lines != lines:
            write_document(path, new_lines, newline, has_final)
            print(rel)
    return 0


def heading_applies(rel, lines):
    kind = kind_of(rel, lines)
    if kind in (KIND_ISSUE, KIND_DECISION, KIND_LEADING):
        return True
    if kind is None:
        return False
    return heading_index(lines, kind) is not None


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", default="origin/main",
                        help="ref to diff against (default: origin/main)")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--stamp", action="store_true",
                      help="set today's date on docs changed against the merge base")
    mode.add_argument("--backfill", action="store_true",
                      help="set each doc's stamp to its last commit date (git log -1)")
    args = parser.parse_args(argv)
    try:
        repo = Repo()
    except Exception as error:
        print(str(error), file=sys.stderr)
        return 2
    selected = MODE_STAMP if args.stamp else MODE_BACKFILL if args.backfill else MODE_CHECK
    handlers = {
        MODE_CHECK: lambda: run_check(repo, args.base),
        MODE_STAMP: lambda: stamp_paths(repo, args.base, backfill=False),
        MODE_BACKFILL: lambda: stamp_paths(repo, args.base, backfill=True),
    }
    try:
        return handlers[selected]()
    except Exception as error:
        print(str(error), file=sys.stderr)
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
