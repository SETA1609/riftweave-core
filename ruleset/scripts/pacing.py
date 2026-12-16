#!/usr/bin/env python3
"""The skill pacing model (GD_S01_04): a skill's rating at a level, from the progression table.

The contract only; the implementation is the next commit (GD_S01_04).
"""


def skill_at_level(progression: dict, level: int, *, attribute: int, intelligence: int, luck: int, tag: bool) -> int:
    """The rating of one skill at `level`, the pool of every level-up spent on it alone.

    It starts at `progression["skill_start"]` for `attribute`, gains one level-up's pool
    (`skill_points` with INT `intelligence` and `luck_roll` `luck`) at each level above
    `progression["start_level"]`, buys ratings at the cost `skill_cost` gives a tag or a normal
    skill (a leftover point stays in the pool for the next level), and stops at `skill_cap`.
    """
    raise NotImplementedError


def cap_level(progression: dict, *, attribute: int, intelligence: int, luck: int, tag: bool) -> int | None:
    """The first level, up to `max_level`, at which `skill_at_level` is `skill_cap`; None if never."""
    raise NotImplementedError
