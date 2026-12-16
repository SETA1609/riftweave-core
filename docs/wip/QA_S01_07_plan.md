# QA_S01_07 plan and problem (temporary, deleted before the PR merges)

## Problem

`ruleset/scripts/level_one.py` skips rules, so the level 1 opening-fight numbers
(`docs/playtests/level-one-review.md`) point at the wrong fixes: one strike a round whatever the AP,
casts subtracted from the mob's HP, monsters hitting with dice only, builds with no background,
gear, or armor.

## Plan (no rule changes; numbers outside the band go to GD_S01_13)

1. **AP and loadout:** a turn spends the actor's full AP through `encounter` and `attack_sequence`
   steps by the loadout table (`loadout_row`, `strikes_in_turn`). Light weapon, 2 AP: AGI 10 gives two strikes.
2. **Casts through the pipeline:** `cast_strike` builds the `combat` input for a cast's damage.
3. **Monsters as written:** `monster_attack` reads the damage ability and effects. First check
   whether the core applies a monster's effects on its attack and say which it does [U]; if it
   does not, the decision names what the core lacks and files it.
4. **Characters as made:** `character_kit` gives each build its background, starting equipment,
   weapon of a tagged skill, and armor. The fencer tags `blades` in `builds/core.json`, not `piercing` as
   the issue says [U]; the kit follows the build.
5. **The test:** `ENCOUNTERS`: one boss, and two standard mobs, all level 1. `verdict` reads a
   tally against 65 to 85 percent won, 5 to 20 percent lost, 8 rounds or fewer.
6. **Driver:** `build_parser` gains `--role` and `--count`. A rerun with a fixed seed writes the
   same bytes. README table reports both encounters against the band. Decision, sessions
   regenerated in `docs/playtests/level-one/`, issue to `review`.

## What the red tests lock (`ruleset/scripts/test_driver_plays_the_rules.py`)

The five functions above on the real data, the options of the parser, the README and the decision
record; and, when `cache/riftweave` is built, the byte-for-byte rerun of both encounters.

## Contract

Stubs in `level_one.py` (`loadout_row`, `strikes_in_turn`, `cast_strike`, `monster_attack`,
`character_kit`, `verdict`) and `playtest_driver.build_parser`; they raise `NotImplementedError`.
`Encounter`, `ENCOUNTERS`, the band constants and `Role` are written.

## Open

- [U] Whether the core applies a monster's damage ability and effects on its attack.
- [A] `character_kit`'s armor: melee and ranged builds wear a piece of their armor skill; casters none.
