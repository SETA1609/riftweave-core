#!/usr/bin/env python3
"""The damage type of a ranged shot is the round's (GD_S17_15, docs/core/combat.md#ammunition).

The contract only; the implementation is the next commit (GD_S17_15).
"""

AMMUNITION_PREFIX = "core:ammunition/"


def default_round(kind: str) -> str:
    """The ref of the default round of an ammunition kind: the one plain row of that kind in
    equipment/ammunition.json (no `burst_radius`, no `effects`), as `core:ammunition/<key>`.
    Raises ValueError for a kind with no such row, or with more than one."""
    raise NotImplementedError


def shot_damage_type(weapon: dict, round_ref: str | None = None) -> str:
    """The damage type of one strike with `weapon` (a base's `weapon` object).

    A weapon with the `ammunition` property: the type of `round_ref`, or of the default round of
    its `ammo` kind when none is named. Any other weapon, thrown included: its own `damage.type`.
    Raises ValueError for a round that is not an ammunition row.
    """
    raise NotImplementedError
