#!/usr/bin/env python3
"""GD_S20_11: a guideline that says whether a custom monster is balanced, never a limit.

The verdict reads the strongest hit against the level tier's expected damage, and the hits to
kill against the role's band (balance/core.json). It never raises for a monster and never
changes the row.
"""

import json
from enum import StrEnum

import balance_report

STANDARD = "standard"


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


STAT_LABEL = {Stat.DAMAGE: "strongest hit", Stat.HITS_TO_KILL: "hits to kill"}


def _load_bands():
    return json.loads((balance_report.DATA_DIR / "balance/core.json").read_text())


def _level(bands, level):
    """A level past either end of the tiers is read at the nearest end."""
    low = min(t["levels"][0] for t in bands["tiers"])
    high = max(t["levels"][1] for t in bands["tiers"])
    return min(max(level, low), high)


def _assess(stat, value, band, level, role):
    """A stat's finding (None when inside its band) and its sentence for the words."""
    low, high = band
    label = STAT_LABEL[stat]
    if low <= value <= high:
        return None, f"{label} {value} is inside its band {low} to {high}"
    side = Side.OVER if value > high else Side.UNDER
    by = round(value - high if side is Side.OVER else low - value, 1)
    words = f"{label} {value} is {by} {side} the band {low} to {high} for a level {level} {role}"
    return {"stat": stat, "value": value, "band": [low, high], "side": side, "by": by, "words": words}, words


def verdict(monster, bands=None):
    """The balance verdict of one monster row (as balance_report reads it): returns
    {"verdict": Verdict, "findings": [{"stat": Stat, "value": number, "band": [low, high],
    "side": Side, "by": number, "words": str}], "words": str}. Never raises for a monster: a level past
    the top tier is read against the top tier, and no role is standard. `bands` defaults to
    balance/core.json."""
    import monster_reference  # it imports this module's helpers lazily

    if bands is None:
        bands = _load_bands()
    level = monster["level"]
    role = monster.get("role", STANDARD)
    if role not in bands["hits_to_kill"]:
        role = STANDARD
    read_at = _level(bands, level)
    expected = balance_report._tier(bands, read_at)["expected_damage"]
    mean = (expected[0] + expected[1]) / 2

    checks = []
    damage = balance_report._damage(monster)
    if damage is not None:
        checks.append(_assess(Stat.DAMAGE, damage, expected, level, role))
    hp = monster_reference.hit_points({**monster, "level": read_at, "role": role})
    checks.append(_assess(Stat.HITS_TO_KILL, round(hp / mean, 1), bands["hits_to_kill"][role], level, role))

    findings = [finding for finding, _ in checks if finding is not None]
    if not findings:
        result = Verdict.BALANCED
    elif any(item["side"] == Side.OVER for item in findings):
        result = Verdict.OVER
    else:
        result = Verdict.UNDER
    words = f"The monster is {result}: " + "; ".join(sentence for _, sentence in checks) + "."
    return {"verdict": result, "findings": findings, "words": words}
