# Characters from a build

Modified: 2026-12-10

A player who wants a ready start picks a [suggested build](../modules/builds/README.md) and a level,
and the core makes the character (BE_S07_05). It is one command, `build`, which an agent calls
directly or as its MCP tool; the web page is `FE_S07_06`. Its contract is
[`backend/contract/build.json`](../../backend/contract/build.json). The Python reference is
`run_build` in `ruleset/scripts/kernel_reference.py` and the Go core `backend/internal/build`; both
run the vectors in `ruleset/tests/vectors/build.json`. A build is still a suggestion: once made,
the character is the player's.

## Operations

| Operation | Input | Result |
| --- | --- | --- |
| `list` | optional `path`, `sub_path`, `custom` (build rows from files) | `builds`: each `{build, from, page, problems}` |
| `apply` | `build` (a key) or `custom` (exactly one row), optional `level`, `draft`, `rolls` | `name`, `actor` (a [stored actor](../core/state.md#the-stored-actor) with `build_key`), `unspent_points`, `stopped`; or a rule error |

## List

The data's builds come first: `builds/core.json` in file order, then each enabled module's
`builds` rows in load order (`from` is the module's manifest id). The `custom` rows follow in the
order given (`from: custom`). `path` and `sub_path` keep only the rows that match, exactly.

- **`build`** is the row as the data or the file holds it, so it is also the `data` of a build file.
- **`page`** is set for a core build only: `docs/modules/builds/<page>#<anchor>`, where the page is
  `melee.md`, `magic.md`, `ranged.md`, or `hybrids.md` by `path`, and the anchor is the label in
  lower case, with every character that is not a letter, a digit, a space, `-`, or `_` dropped, and
  each space made `-` (`Two-handed fighter` is `two-handed-fighter`).
- **`problems`** is empty for a legal build. Otherwise it is one of two lists, each entry
  `{level, message}`:
  1. **Creation.** A draft of the build alone (its points, `creation_perks`, and
     `suggested_tag_skills`, no race and no background) is checked by `creation` `check`. Every
     problem of the steps `creation_perks`, `attributes`, and `tag_skills` is listed at level 1,
     with creation's message, in creation's order. The other steps (name, sex, race, background)
     are the player's and are not the build's problems.
  2. **The replay.** When creation has none, the build is [replayed](#the-replay) to `max_level`
     on that draft's sheet with every roll 0, and the first level it cannot reach is the one
     problem.

## Apply

1. **The build.** Exactly one of `build` and `custom` (one row), else the error
   `build apply takes build or one custom build`. A `build` key not in the data is
   `build "<key>" is not defined`. A custom row is checked as `list` checks it, and any problem
   refuses it: `the build has problems: level <n>: <message>; ...`. A data build is not checked
   first: it stops where it stops.
2. **The level.** `level` defaults to `start_level`; outside `start_level` to `max_level` it is
   `level <n> is not from <start_level> to <max_level>`.
3. **Level 1** is `creation` `finish` on the draft: the input's `draft` (name, sex, race,
   background, starting `perks`) with `points` set to each build attribute minus `attribute_start`,
   `creation_perks` set to the build's, and `tag_skills` the build's `suggested_tag_skills`
   followed by the draft's own (a human tags 4, so the player adds one). An incomplete draft is
   creation's error, unchanged.
4. **Above level 1** the character is [replayed](#the-replay) from that finished actor to `level`.
5. **The actor** is creation's stored actor at the level reached, with `level`, `xp`
   (`xp_to_reach` of that level), `skills`, `perks`, `growth`, and `resources` (every pool full at
   the maximum `derived` gives on the stored attributes, the level, the growth, and the modifiers
   of each of the character's perks at its rank), and `build_key` (the build's key).
6. **`stopped`** is null when `level` was reached. Otherwise it is `{level, message}` for the
   first level the replay could not reach, and the actor is at the level before it. A build that
   cannot reach level 1 is a rule error with the message. A roll out of range is a rule error
   (`luck_roll out of range`, `hp_roll out of range`), not a stop: it is the input that is wrong.
7. **`unspent_points`** are the points the priorities left at the level reached.

## The replay

The sheet the replay plays on is the creation draft's: its attributes after race and creation
perks (creation `check` `attributes`, fixed for the whole replay), its written skills, its tags,
and the character's perks. Each level from `start_level` to the level asked, in order:

1. **The pool.** `progression` `level_up` on the sheet's attributes with that level's rolls
   (`rolls[level - 1]`; a missing entry or field is 0). Its `skill_points` pass through the modifiers
   of the character's perks on `skill_point_pool`, and at `start_level` also on `starting_skill_points`,
   as the builds are checked (`ruleset/scripts/build_reference.py`). A negative pool counts 0.
2. **Spending.** The pool plus the points carried from the level before is spent along
   `skill_priorities` in order: each entry raises its skill, one point at a time at the tag or
   normal `skill_cost`, while the points cover the cost and the skill is under `to` and
   `skill_cap`. Every entry is visited each level, so a cheap tag skill later in the list may take
   a point a dearer one could not. What is left carries to the next level. A skill that is not
   defined stops the replay: `skill "<key>" is not defined`.
3. **The perk.** Above `start_level`, the build's `perks_by_level` entry for the level is checked
   by `progression` `take_perk` on the sheet at that level (its attributes, the skills after this
   level's spending, the build's `weapon` as the weapon in hand) with all of the character's perks. It stops
   the replay when the level names no perk (`the build names no perk`), when the perk is not
   defined or not a perk (take_perk's error), or when it is not met
   (`perk "<ref>" is not met: <each unmet, as creation words it>`).
4. **The level is kept** only when it is reached: the spent skills, the perk at its new rank, the
   carried points, and the level's `hp_roll`, `mp_roll`, and `sp_roll` added to `growth`. A level
   that stops changes nothing.

Only the perks of `perks_by_level` are taken: a build's `spells` are a suggestion and are not
learned, and no starting perk is taken unless the draft names one. [A]

## Files

A build is a file kind (`"riftweave": "build"`, [files.md](files.md)): its `data` is a build row,
which `file.json` checks against `ruleset/schemas/build.schema.json`. The rules are then checked by
`list` with the row in `custom`, and `apply` refuses a row with a problem. Export is the `build` of
a listed row in the envelope.
