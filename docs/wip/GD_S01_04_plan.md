# GD_S01_04 plan and problem (temporary, deleted before the PR merges)

## Problem

The M5-18 agent runs (`docs/playtests/report.json`) show every build's main skill at the cap of 100
between level 5 and 8, and every raised skill by level 29. By the data: a tag skill starts at
`5 + 2 x attribute` and the pool is `5 + 2 x INT + luck`, a tag point buys 1 rating (`skill_cost`),
so 15 + about 17.5 per level reaches 100 at level 5 (review finding R-002). From then on a capped
player against a monster of level 5 or more rolls a fixed attack and defence. Weapon damage is its
dice plus the attribute modifier while monster HP grows with level, so melee and ranged builds fled
17 to 20 of 30 fights after 12 rounds.

## Plan

1. **Owner decision [A], to be confirmed in the PR:** the cap stays 100, and the cost of a rating
   rises with the rating (a step table in `progression.skill_cost`), so a tag skill reaches 100 no
   earlier than level 15 with the build's own attribute and INT. Damage then grows with skill
   (a weapon's dice step up at skill bands) so a level-matched melee fight ends within 12 rounds.
   The other options (smaller pool, later cap, damage by level) are weighed in the decision record.
2. Model it first: `ruleset/scripts/pacing.py` computes a skill's rating at a level from the
   progression table, so the choice is a number before it is data.
3. Data: `progression/core.json` (and its schema), `docs/core/progression.md` (a Pacing section, and
   whether the flat late-game axis is intended), `docs/core/combat.md` if damage grows.
4. Rerun `playtest_driver.py` (Go binary, seed `m5-18`) and write the new `report.json` and README table.
5. Decision record, changelog fragment, issue to `review`.

## What the red tests lock (`ruleset/scripts/test_pacing.py`)

- The model on a synthetic progression: start, pool, tag and normal cost, the cap, `cap_level`.
- The real data: a tag skill (attribute 6, INT 6) is not at the cap before level 15.
- The saved report: no build's main skill is capped before level 15, and a melee or ranged build
  flees at most a quarter of its fights (a fight over 12 rounds is a flee, README "What a run does") [A].
- The docs say what changed: a Pacing section in `docs/core/progression.md` and the decision record.

## Contract (`ruleset/scripts/pacing.py`)

`skill_at_level(progression, level, *, attribute, intelligence, luck, tag) -> int` and
`cap_level(progression, *, attribute, intelligence, luck, tag) -> int | None`. A rising cost
(whatever shape the decision picks) is read from `progression["skill_cost"]` by the implementation.

## Open

- [A] The cap level 15 and the 25 percent flee share are the issue's "done when", read as numbers.
- [U] Whether damage must grow too, or the cost curve alone ends a level-matched fight in 12 rounds.
- The owner answers R-002 (flat axis intended, or not) in the PR.
