# Character creation

Modified: 2026-12-09

Character creation is one command, `creation`, so a form in either app holds no rule
(BE_S07_08). Its contract is [`backend/contract/creation.json`](../../backend/contract/creation.json);
the draft it reads is `creation_draft` in [`common.json`](../../backend/contract/common.json).
The Python reference is `ruleset/scripts/creation_reference.py` and the Go core
`backend/internal/creation`; both run the vectors in `ruleset/tests/vectors/creation.json`.
[V 2026-11-21]

## Operations

| Operation | Input | Result |
| --- | --- | --- |
| `rules` | none | `creation` (progression's numbers, `tag_skills`, `starting_perks`, and `sexes`), `flow`, `abilities`, `races` (every race but templates, with its ability modifiers summed with its parent's and its traits), `backgrounds` (each with its `trained_skills`, BE_S01_11), `creation_perks`, `skills` |
| `check` | `draft` | `complete`, `problems` (`step`, `message`, in flow order), `steps`, `next`, `points_left`, `attributes`, `skills`, `derived` |
| `finish` | `draft` | `name` and `actor`, a [stored actor](../core/state.md#the-stored-actor), or a rule error that lists the check's messages |

## The draft

Any steps, in any order: `name`, `sex`, `race`, `background`, `trained_skill`, `creation_perks`,
`points`, `tag_skills`, and `perks`. `points` is the points spent per attribute, not a total, so a form only
adds and removes: an attribute is `attribute_start` (4) plus its points, from `attribute_min` (1)
to `attribute_max` (10), and the points spent may not pass `attribute_points` (10). A negative
entry lowers an attribute under the start and frees points (GD_S07_07). All the numbers are
progression's `creation` block ([progression.md](../core/progression.md#character-creation)).

## The flow

The order of the steps is a rule, so it lives in the command and the page draws it from `rules`
`flow` (BE_S25_03). Each step comes after the steps its choices depend on [A]:

| # | Step | Group | Draft fields | A problem when |
| --- | --- | --- | --- | --- |
| 1 | `name` | `who` | `name` | it is missing or blank |
| 2 | `sex` | `who` | `sex` | it is missing, or not one of `creation.sexes` (`male`, `female`) |
| 3 | `race` | `origin` | `race` | it is missing, not defined, or a template |
| 4 | `background` | `origin` | `background`, `trained_skill` | it is missing or not defined; or the trained skill is not one of its `trained_skills` |
| 5 | `creation_perks` | `abilities` | `creation_perks` | one is not defined, not a creation perk, or chosen twice; or there are more than `creation_perks_max` |
| 6 | `attributes` | `abilities` | `points` | an attribute is over the maximum or under the minimum before race, or under the minimum after race and perks; more points are spent than there are; or points are left |
| 7 | `tag_skills` | `abilities` | `tag_skills` | one is not defined or chosen twice; or there are not exactly `tag_skills` |
| 8 | `perks` | `perks` | `perks` | one is not defined, not a perk (`type: perk`), chosen twice, or its prerequisites are not met; or there are more than `starting_perks` |
| 9 | `review` | `review` | none | never; it is the sheet, then finish |

Race comes before background, traits, and attributes because its modifiers, traits, and limits
change all three; the background's skill bonuses come before tag skills; traits (creation perks)
come before attributes because they move attributes and limits; and the starting perks come last
because their prerequisites read the attributes and skills. A group is shown together on a wide
screen and one step at a time on a phone [A]. `rules` `flow` lists each step's `step`, `group`,
and `fields` (the draft fields it sets), in order, so the page holds no order of its own. [V 2026-12-02, `creation` vectors `flow 1` to `flow 8`]

**Step status.** `check` returns `steps`, one entry per flow step in order: `step`, `status`, and
`messages`, the step's problems. A step is
- `todo` when the draft has none of its fields (a missing name is `todo`, with "a name is needed");
- `problems` when it has a field and a problem;
- `done` otherwise. A step with nothing to choose is `done` without its field: `perks` while
  `starting_perks` is 0. `review` is `done` once every step before it is.

`next` is the first step that is not `done`, or `null` once every step is. A step may be
revisited, and a change to an earlier step re-checks every later one: a trait that lowers an
attribute under `attribute_min` after race and perks marks `attributes` `problems`, though its
points did not change.

`complete` is still "no problems", so an agent may finish a draft that skips the optional steps
(`creation_perks` and `perks` with none chosen); the page walks the flow until `next` is `null`
[A].

**Sex.** `male` or `female`, kept on the stored actor as `sex` (GD_S25_02). No core race has a
creature type, so none reads `none` yet; the race whose creature type is in
`sexless_creature_types`, and the step that is then not asked, wait for the first such race [A].

**Starting perks.** Up to `starting_perks`, raised by a modifier on `starting_perks` from a race
trait or a creation perk (a human's *Ambition*: 1). Each is checked as `progression take_perk`
checks a level-up perk, against the draft's sheet: the attributes after race and perks, the
starting skills, the start level, and the race traits, creation perks, and the starting perks
before it, held at rank 1. An unmet prerequisite is a message that names it: `perk
"core:feature/ever_watchful" is not met: per 6 (has 5)`.

The limits read the starting modifiers: a race trait or a creation perk that `add`s to
`tag_skills`, `creation_perks`, or `starting_perks` raises it, so a human picks 4 tag skills
(*Versatility*), like anyone up to 2 creation perks, and 1 starting perk (*Ambition*, GD_S25_02).
[V 2026-12-02, `creation` vectors in Python and Go]

## What a check shows, and what a finish stores

`attributes` is the sheet: the points, the race's ability modifiers, then the race traits'
and creation perks' modifiers at rank 1. `skills` is each skill's start from those attributes
plus the background's bonuses, and the trained skill's `trained_skill_bonus` (20) when the
background trains it ([the trained skill](../modules/backgrounds.md#the-trained-skill), BE_S01_11);
the stored actor keeps those starts. The trained skill is optional: a draft without one is
complete [A]. `derived` is the derived stats at the start level with the same
modifiers, and those of each starting perk taken (BE_S25_10): the maxima are what a session reports,
so a stored pool never passes them.

The stored actor keeps the attributes before the perks' modifiers, because it stores the race
traits, creation perks, and starting perks in `perks` (rank 1) and a session emits them again
([sessions.md](sessions.md)). Its `sex` is the draft's, its `skills` the check's, `tags` the tag
skill keys, and its `resources` the full pools of `derived`. A starting perk's own modifiers are
in the stored actor's perks, so a session applies them, and `derived` counts them; the check's
`attributes` sheet does not show them, since a starting perk is taken after the sheet it is
checked against. Spells, equipment, and
spending the level-1 skill points are not steps yet. [A]

## The human CLI

Start, then Character creation, opens a screen with one row per step. Left and right pick a
race or a background, + and − add or remove a point, the perk and tag skill rows take typed
keys (`small_frame`, `survival stealth bows`), and Finish sends the draft to `finish`. Every
change runs `check`, so the points left, the sheet, and the problems are always the core's.
The created character is the one a dev session and the attack form start from. The screen is
frozen (S23) and has no sex or perks row: it sends the first of `creation.sexes` and no starting
perks (BE_S25_03).
