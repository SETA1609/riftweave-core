#!/usr/bin/env python3
"""GD_S20_11: a guideline that says whether a custom monster is balanced, never a limit.

Contract only (the tests are in test_monster_balance.py; the implementation follows).
"""

from enum import StrEnum


class Verdict(StrEnum):
    BALANCED = "balanced"
    UNDER = "under"
    OVER = "over"


class Stat(StrEnum):
    DAMAGE = "damage"
    HITS_TO_KILL = "hits_to_kill"


class Side(StrEnum):
    UNDER = "under"
    OVER = "over"


def verdict(monster, bands=None):
    """The balance verdict of one monster row (as balance_report reads it): returns
    {"verdict": Verdict, "findings": [{"stat": Stat, "value": number, "band": [low, high],
    "side": Side, "by": number, "words": str}], "words": str}. Never raises for a monster: a level past
    the top tier is read against the top tier, and no role is standard. `bands` defaults to
    balance/core.json."""
    raise NotImplementedError("GD_S20_11")
