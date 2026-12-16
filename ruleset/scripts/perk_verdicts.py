#!/usr/bin/env python3
"""The perk verdicts of GD_S01_03: the table in the decision record and the checks over it.

The contract only; the implementation is the next commit (GD_S01_03).
"""

from dataclasses import dataclass
from enum import StrEnum
from pathlib import Path

DEFAULT_PERK_FLOOR = 60


class Verdict(StrEnum):
    KEEP = "keep"
    MERGE = "merge"
    RENAME = "rename"
    CUT = "cut"


@dataclass(frozen=True)
class Row:
    key: str
    verdict: Verdict
    into: str  # the surviving key for merge and rename, "" for keep and cut
    reason: str


def parse_verdicts(text: str) -> list[Row]:
    """The rows of the `| key | verdict | into | reason |` table in a decision record, in order.

    Raises ValueError for an unknown verdict, a duplicate key, an empty reason, a merge or
    rename without `into`, or a keep or cut with one.
    """
    raise NotImplementedError


def retired_keys(rows: list[Row]) -> set[str]:
    """The keys that stop existing: every merge, rename, and cut row's key."""
    raise NotImplementedError


def perk_floor(text: str) -> int:
    """The `- **Perk floor:** N` line of a record, DEFAULT_PERK_FLOOR when it has none."""
    raise NotImplementedError


def references(keys: set[str], root: Path) -> dict[str, list[str]]:
    """Each key mapped to the repo-relative files still naming it as a whole word.

    Scans ruleset/data, ruleset/tests, docs/core, docs/modules, backend, and frontend/src.
    History is not scanned: docs/decisions, docs/playtests, docs/reviews, docs/archive,
    changes, and the decision record itself. A key with no file is absent from the result.
    """
    raise NotImplementedError
