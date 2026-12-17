# Suggested builds

Modified: 2026-11-18

Riftweave has no classes. A **suggested build** is a worked plan for reaching one style of play, from character creation to level 30, for a player who does not yet know the perk table. It is a suggestion and nothing more.

**Nothing is gated by a build.** Any character can use any weapon, cast any spell it knows, and raise any skill. Leaving a build is only less efficient, never forbidden: a fencer who picks up a maul still hits with it, just with a lower skill and no maul perks behind it. A build names no new rule, perk, or item; every perk it suggests is a row in [`features/core.json`](../../../ruleset/data/features/core.json), and every number it relies on is in the module docs it links to.

## What a build holds

The builds are rows in [`ruleset/data/builds/core.json`](../../../ruleset/data/builds/core.json) (`build.schema.json`). Each one holds:

- **`path` and `sub_path`.** `melee`, `magic`, `ranged`, or `hybrid`, and the style inside it.
- **`attributes`.** The point buy of [character creation](../character-creation.md#2-assign-attributes) step 2: 4 in every attribute plus 10 points, none over 10. Race modifiers come on top, and a negative one can cost a perk's attribute gate, so a build that is legal for a human is not legal for every race. A build may name the race it was made for (`race`, a `core:race/<key>`); with none it is checked as a human would, and any race that reaches its levels can follow it.
- **`creation_perks`.** Level 1: up to two creation perks (the trade-off traits of step 4).
- **`suggested_tag_skills`.** The three tag skills of step 5 (four with Genius).
- **`skill_priorities`.** Where the skill points go, in order: each entry raises one skill to a value before the next entry gets anything. An entry can come back later with a higher value. Points left over carry to the next level.
- **`perks_by_level`.** A perk for every level that grants one, levels 2 to 30. A perk with ranks appears once per rank.
- **`spells`** (a caster's). The spells it leans on, in about the order it learns them (M5-60).

## How a build is checked

`build_reference.play` plays a build from creation to level 30 with the kernel's own rules: the skill-point pool of [progression.md](../progression.md) at the **lowest luck roll** (0) every level, the tag and normal costs, the skill cap, and each perk through the same `take_perk` check a character's level-up uses (level, attributes, skills, perks, rank). A build that passes is legal for any luck roll; race, background, and gear only add to it. `test_builds.py` fails on any build that breaks a rule at any level. [V 2026-11-16, `test_builds.py`]

Where a path has no perk worth taking at some level, the build still names a legal perk, and the gap is listed in the issue's decision record instead of inventing a perk ([M5-47](../../decisions/M5-47.md)).

## How to read a build

1. Assign the attributes, take the creation perks, and tag the skills.
2. Each level, spend the pool down the priority list and take the level's perk.
3. Read the build's page for why each perk is there and what to do at the table.

## How to leave a build

Every build page ends with what the build can still do outside its style, and at what cost. To change course, keep the perks you have (a perk never stops working), move the next skill points to the new style, and pick perks from the new style's page once you meet their prerequisites. Nothing is lost but the points already spent.

## The builds

| Path | Build | Page |
| --- | --- | --- |
| Melee | Shield-bearer | [melee.md](melee.md#shield-bearer) |
| Melee | Two-handed fighter | [melee.md](melee.md#two-handed-fighter) |
| Melee | Fencer | [melee.md](melee.md#fencer) |
| Magic | Blaster | [magic.md](magic.md#blaster) |
| Magic | Summoner | [magic.md](magic.md#summoner) |
| Magic | Support | [magic.md](magic.md#support) |
| Ranged | Archer | [ranged.md](ranged.md#archer) |
| Ranged | Arbalist | [ranged.md](ranged.md#arbalist) |
| Ranged | Gunslinger | [ranged.md](ranged.md#gunslinger) |
| Hybrid | Magic swordsman | [hybrids.md](hybrids.md#magic-swordsman) |
| Hybrid | Arcane trickster | [hybrids.md](hybrids.md#arcane-trickster) |
| Hybrid | Ranger | [hybrids.md](hybrids.md#ranger) |

## What a race does to a build

`build_reference.play` adds the named race's attribute modifiers (a subrace includes its parent's) to the attributes after creation, then plays every level through the same `take_perk` check; a race that is not a playable one (an abstract parent such as `elf`, a template such as `beastman`, or no such race) is a problem naming it. Four core builds name the race they were made for, and each reaches level 30 with it: the shield-bearer a mountain dwarf, the two-handed fighter a wolfman, the arbalist a green elf, and the gunslinger a catman. Every other row is a build with no race, checked as a human, so the table below says what each race does to it. [V 2026-12-16, `build_reference.play` for every build and every playable race; "stops N" is the level of the first perk the race's attributes cannot take]

| build | human | common_elf | green_elf | black_elf | common_dwarf | hill_dwarf | mountain_dwarf | catman | wolfman |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| shield_bearer | ok | stops 25 | stops 25 | stops 25 | ok | ok | ok | stops 6 | ok |
| two_handed | ok | stops 19 | stops 19 | stops 19 | stops 6 | stops 6 | stops 6 | stops 27 | ok |
| fencer | ok | stops 15 | stops 15 | stops 15 | ok | ok | ok | ok | ok |
| blaster | ok | stops 30 | stops 30 | stops 28 | ok | ok | ok | ok | stops 19 |
| summoner | ok | ok | ok | ok | ok | ok | ok | stops 18 | stops 19 |
| support | ok | stops 4 | stops 4 | stops 4 | ok | ok | ok | ok | stops 7 |
| magic_swordsman | ok | stops 14 | stops 14 | stops 14 | stops 8 | stops 8 | stops 8 | ok | stops 22 |
| archer | ok | stops 30 | stops 30 | stops 20 | stops 14 | stops 14 | stops 14 | ok | stops 5 |
| arbalist | ok | ok | ok | stops 20 | stops 26 | stops 26 | stops 26 | stops 10 | stops 21 |
| gunslinger | ok | stops 27 | stops 27 | stops 10 | stops 24 | stops 24 | stops 24 | ok | stops 23 |
| arcane_trickster | ok | stops 14 | stops 14 | stops 14 | stops 29 | stops 29 | stops 29 | ok | stops 16 |
| ranger | ok | ok | ok | stops 24 | stops 19 | stops 19 | stops 19 | stops 11 | stops 5 |

A race may stop a build; `build list` and `build apply` report where. The blaster does not reach level 30 with an elf (it stops at 30 on Iron Stomach's END 7), so it names no race.
