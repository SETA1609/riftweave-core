#!/usr/bin/env python3
"""The damage type of a ranged shot is the round's (GD_S17_15, docs/core/combat.md#ammunition)."""

import json
from functools import lru_cache
from pathlib import Path

AMMUNITION_PREFIX = "core:ammunition/"
PROPERTY_AMMUNITION = "ammunition"
_FIELD_BURST = "burst_radius"
_FIELD_EFFECTS = "effects"
_AMMUNITION = Path(__file__).resolve().parent.parent / "data" / "equipment" / "ammunition.json"


@lru_cache(maxsize=1)
def _rows():
    return tuple(json.loads(_AMMUNITION.read_text())["equipment"])


def _plain(row):
    """A plain round: no burst and no riders. It is the kind's default, and it holds the type."""
    round_ = row["ammunition"]
    return _FIELD_BURST not in round_ and _FIELD_EFFECTS not in round_


def _by_ref():
    return {AMMUNITION_PREFIX + row["key"]: row for row in _rows()}


def default_round(kind: str) -> str:
    """The ref of the default round of an ammunition kind: the one plain row of that kind in
    equipment/ammunition.json (no `burst_radius`, no `effects`), as `core:ammunition/<key>`.
    Raises ValueError for a kind with no such row, or with more than one."""
    rows = [row for row in _rows() if row["ammunition"]["kind"] == kind and _plain(row)]
    if len(rows) != 1:
        raise ValueError(f"{kind} has {len(rows)} plain rounds")
    return AMMUNITION_PREFIX + rows[0]["key"]


def shot_damage_type(weapon: dict, round_ref: str | None = None) -> str:
    """The damage type of one strike with `weapon` (a base's `weapon` object).

    A weapon with the `ammunition` property: the type of `round_ref`, or of the default round of
    its `ammo` kind when none is named. Any other weapon, thrown included: its own `damage.type`.
    Raises ValueError for a round that is not an ammunition row.
    """
    if PROPERTY_AMMUNITION not in weapon.get("properties", []):
        return weapon["damage"]["type"]
    ref = default_round(weapon["ammo"]) if round_ref is None else round_ref
    row = _by_ref().get(ref)
    if row is None:
        raise ValueError(f"{ref} is not an ammunition row")
    return row["ammunition"]["damage_type"]
