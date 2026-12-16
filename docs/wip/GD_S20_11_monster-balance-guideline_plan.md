# GD_S20_11 plan and problem (deleted in the docs commit)

## Problem

A custom monster has no perk cap, attribute cap, or prerequisite (owner, 2026-12-10), so a GM can build anything. Nothing tells the GM whether the monster is balanced for its level and role. GD_S20_02 left open whether to refuse a far-out monster; the owner's answer is: only note it.

## Decision to make [A]

- **What it reads:** the two bands the data already has (`balance/core.json`): the strongest hit against the level tier's `expected_damage`, and the hits-to-kill (computed HP over the middle of the tier's damage) against the role's `hits_to_kill` band. To-hit, evasion, DR, and AP have no bands yet; they are not read, and the decision says so. [A]
- **What it says:** `{verdict, findings, words}`. A finding is `{stat, value, band, side, by, words}` with `stat` one of `damage`, `hits_to_kill`, `side` `over` or `under`, `by` the distance outside the band. The verdict is `balanced` with no finding, `over` when any stat is over, else `under`. [A]
- **Never a limit:** the function does not raise for any monster; a level past the top tier is read against the top tier, no role is `standard`.
- **Where it lives:** the Python reference `ruleset/scripts/monster_balance.py`. A shared vector and the command need the Go side and the editor commands (BE_S20_03, FE_S20_04), so they follow there; a vector now would fail the Go runner, which maps each vector file to a contract command. [A]

## Plan

1. Red (commit 2): `test_monster_balance.py` and a stub `monster_balance.py` (`Verdict`, `Stat`, `Side`, `verdict` raising).
2. Implementation (one Haiku worker): `verdict`, reusing `balance_report._damage`, `_tier`, and `monster_reference.hit_points`.
3. Docs: a section of `docs/core/balance.md`, the decision, the fragment, the issue to `review`, delete this file.
