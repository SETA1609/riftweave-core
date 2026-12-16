# Progression

Modified: 2026-12-10

The numbers that turn experience into levels, skill points, and perks. They live in `ruleset/data/progression/core.json`; this file reads the tree. [`docs/modules/progression.md`](../modules/progression.md) keeps the commentary (why XP is event-driven, what breakthroughs add) and cites the data for every number. [A]

## What the data holds

| key | value | meaning |
| --- | --- | --- |
| `start_level` | 1 | a new character |
| `max_level` | 30 | level cap |
| `skill_cap` | 100 | highest skill rating the base ruleset allows |
| `xp_to_reach` | `450 * level * (level - 1)` | total XP needed for `level` |
| `skill_points` | `5 + INT * 2 + luck_roll` | points in one level's pool |
| `luck_roll` | `0` to `LCK`, inclusive | the random part of the pool, rolled by the caller |
| `pool_roll_max` | `floor(LCK / 2)` | the highest `hp_roll`, `mp_roll`, or `sp_roll` |
| `perks_per_level` | 1 | perks chosen on each level gained |
| `tag_skills` | 3 | skills tagged at creation |
| `creation` | `attribute_start` 4, `attribute_min` 1, `attribute_points` 10, `attribute_max` 10, `creation_perks_max` 2 | the point-buy and the creation-perk cap ([character creation](#character-creation)) |
| `skill_cost` | normal 2, tag 1 | points for +1 rating |
| `skill_start` | `5 + attribute * 2` | a skill's value before any point is spent on it |
| `skill_group_cost` | `members_per_step` 2 | a group point's price on a grouped sheet (below) |
| `monster_skill_growth` | `per_level` 17, `categories` combat, magic | what a monster's unwritten fighting skills gain per level ([actor-sheet.md](actor-sheet.md)) |

`450` is the normal-difficulty constant. A campaign tunes it by overriding the row, not by changing the formula. [A]

## Rules

1. **Level from XP.** A character's level is the highest `N`, up to `max_level`, with `xp_to_reach(N) <= xp`. XP beyond the cap changes nothing.
2. **Level-up.** Each level gained, `start_level + 1` to `max_level`, grants one skill-point pool and `perks_per_level` perks. A new character also gets a pool at `start_level`; with the cap at 30 that is 30 pools in a career. [A]
3. **The pool.** `skill_points` is a formula tree ([formula.md](formula.md)). The one random term is the `luck_roll`, an input, so a vector pins it. The reference does not roll.
4. **Spending.** One rating point costs `skill_cost.normal` points, or `skill_cost.tag` if the skill is tagged. A skill never goes past `skill_cap`: points that would buy rating above the cap are not spent. Points that cannot buy a whole rating point (one left over on a normal skill) stay in the pool. [A]
5. **Taking a perk.** A level-up's perk is checked against the perk's row in `features/core.json`, with `take_perk` (`actor`, `perks` held as key to rank, `perk` a key). The row must be `type: perk`; a creation trait, a racial trait, or a universal feature is not taken on a level-up, and an unknown key is an error. A feature row marked `template_only: true` is granted only by a character template's `perks` ([templates.md](templates.md)): `take_perk` adds the unmet entry `{needs: template}` and takes nothing, and a held template still gives the perk (Phylactery, Vampiric Bite, Fed Regeneration, Night Sight). `validate.py` fails a `template_only` row that is not a perk or that no template grants. The Go `take_perk` follows in BE_S20_17. [V 2026-12-16, `test_template_only_perks.py`] The perk is taken, at the next rank, when every requirement holds; otherwise `unmet` lists each one that fails, in the order below, nothing is taken, and `rank` is the rank held (0 when not held). [V 2026-11-14, `progression` vectors, op `take_perk`]
   - **rank:** the held rank is below `ranks` (1 when the row has none);
   - **level:** `actor.level` is at least `prerequisite.level`; for a tiered perk (one with `rank_levels`, GD_S05_03), the gate of the next tier, `rank_levels[rank held]`, replaces it, so tier 2 of Shield Training (`[1, 6, 12]`) needs level 6. The first gate is the prerequisite level (or 1), and the gates step 3 to 6 levels apart (`validate.py`). [V 2026-11-19, `progression` vectors, op `take_perk`]
   - **attribute:** each attribute in `prerequisite.abilities` is at least its value (a missing attribute reads 0);
   - **skill:** for each entry `{ any_of, min }` of `prerequisite.skills`, one of the skills in `any_of` reads at least `min`, each read as `read_skill` reads it on a full sheet (a written value, else its start); a perk that needs one skill lists one (M5-70);
   - **perk:** each entry `{ perk, rank }` of `prerequisite.perks` is held at `rank` or more (1 when left out);
   - **weapon:** `prerequisite.weapon` `{ skill, allow_properties, deny_properties }` or `{ family }` (a [weapon family](../modules/weapons.md#weapon-families)) names the weapon the actor holds by its skill and properties, never by key (GD_S17_07): `actor.weapon` `{ skill, properties }` must use that skill, carry every property in `allow_properties`, and none in `deny_properties`. A longbow perk needs `heavy`; a shortbow perk needs a bow without it. An actor with no `weapon` fails the entry. A weapon property that no weapon of that skill carries is a data error (`validate.py`). [A]
   - **not_excluded:** no held perk excludes this one, and this one excludes no held perk ([excluded perks](#excluded-perks)); each such held perk is listed by key, sorted.

   How many perks a level grants (`perks_per_level`) is counted by the caller, as the skill-point pool is. [A]
6. **Tag ratio.** The ratio is 2:1 in favour of tag skills, as in `docs/modules/progression.md`. `AGENTS.md` words it as "+2 per point instead of +1", which is the same ratio on a different scale; the data uses cost, so a point is a point. [V 2026-11-02, read both]

## Character creation

The numbers a new character is built with are in the `creation` block of `progression/core.json`, so an app reads them and holds no rule (GD_S07_07). The steps are in [character-creation.md](../modules/character-creation.md); this section is the rule they read. [V 2026-11-20, `progression` vectors, op `point_buy`]

| key | value | meaning |
| --- | --- | --- |
| `creation.attribute_start` | 4 | every attribute before a point is spent |
| `creation.attribute_min` | 1 | the lowest a point-buy may set; each point under the start frees one to spend |
| `creation.attribute_points` | 10 | points to distribute among the eight attributes |
| `creation.attribute_max` | 10 | the highest attribute the points may reach, before racial modifiers |
| `creation.creation_perks_max` | 2 | creation perks a character may take, from 0 |
| `creation.starting_perks` | 0 | normal perks taken at creation; a modifier on `starting_perks` raises it |
| `creation.sexes` | `male`, `female` | the sexes a living character is created with, each a key and a label |
| `creation.sexless_creature_types` | construct, undead, elemental, ooze, plant | the creature types that read `none` |

The rest of creation is named, not copied: the tag-skill count is `tag_skills` (a creation perk such as Genius adds to it), the level-1 pool is `skill_points` with its `luck_roll`, and a skill's base rating is `skill_start`, all in the table above.

7. **Point-buy.** `point_buy` (`actor.attributes`, the eight attributes as assigned, before race and creation perks) checks the point-buy. Each attribute, in the order `str per end int wil agi cha lck`, must be given, at least `attribute_min`, and at most `attribute_max`; then the points spent, the sum of each attribute minus `attribute_start`, must be at most `attribute_points`. An attribute under `attribute_start` counts negative: lowering one is the player's choice, and each point under the start frees one to spend elsewhere (CHA 1 frees 3) [V 2026-11-20, owner, `progression` vectors]. The first failure is the error. Otherwise the result is `spent` and `left` (`attribute_points - spent`); a finished point-buy leaves 0, and a draft may leave more. Racial `ability_modifiers` and creation perks apply afterwards and may take an attribute past `attribute_max` or below `attribute_start`; `point_buy` does not see them. [V 2026-11-20, `progression` vectors, op `point_buy`]
8. **Creation perks.** A character takes 0 to `creation_perks_max` features of `type: creation`, at creation only. A modifier on `creation_perks` would raise the cap; no core row has one since *Ambition* moved to `starting_perks`, so the target is not in `modifier_targets` until one does (GD_S25_02). [A]
9. **Starting perks.** A character takes 0 to `starting_perks` features of `type: perk` at creation, each one whose prerequisites it already meets, checked as `take_perk` checks a level-up perk. `starting_perks` is 0, raised by a modifier on the target `starting_perks`: a human's *Ambition* adds 1 (GD_S25_02). [A]
10. **Sex.** A character is `male` or `female`, from `sexes`, kept on the stored actor as `sex`; a race or monster whose creature type is in `sexless_creature_types` reads `none` and is not asked. A template that makes the character count as one of those types lets the player switch to `none`, and its removal gives the old sex back. No rule reads `sex` ([character-creation.md](../modules/character-creation.md#sex)). [A]

## What is open

Owner request (BE_S08_24). `progression` with `operation: options` says what a character can take, so a page does not try every perk. It takes the `actor` (level, attributes, skills, held `weapon`), the perks held (`perks`), and optionally `points` (the unspent skill points), `tags` (the tag skills) and `keys` (the perks to check). It answers:

```
skill_points   points, as given (0 when left out)
tag_skills     tags, as given (empty when left out)
options        one entry per perk, in `keys` order, else every perk in data order:
               { perk, taken, rank, unmet }, exactly what take_perk answers for it
```

`taken` says the next rank is open (`rank` is that rank); otherwise `rank` is the rank held and `unmet` says why, each as in rule 5. A key that is not a perk is refused as `take_perk` refuses it. A creation draft's eligible starting perks are the same call at level 1 with no perks held: the entries with `taken` true. The core keeps no state, so `points` and `tags` are echoed, not computed. The MCP tool is the command's own, generated from its contract. [A]

## A character's perks

Owner request (BE_S08_25, renamed in BE_S24_17). `progression` with `operation: list_perks` lists a
character's perks, so a page shows each perk with what it does without working the ranks out
itself. It takes `perks`, key to rank as the stored actor keeps them: perks, creation perks, and
race traits alike. It answers:

```
perks  one entry per key, in key order:
       { perk, label, type, rank, modifiers }
       perk       core:feature/<key>
       type       perk, creation, racial_trait, or universal
       modifiers  what the feature emits at that rank, as a session adds them
```

The modifiers are emitted as [docs/modules/progression.md](../modules/progression.md#perks-and-traits)
says, the same emission the session uses for the actor's modifiers: an `add` at value x rank, a
`multiply` of m at 1 + (m - 1) x rank, a `rank_values` target at that rank's value, a `grant` or a
`set` once. A key that is not a feature is refused (`feature "<key>" is not defined`). It reads and
changes nothing, so it is not a session step. The MCP tool is the command's own. [V 2026-12-10,
`list_perks.json` in Go over every transport and in Python]

## Ranks override

Every perk an actor buys stays in its list (GD_S05_04). A higher rank of a ladder overrides its lower rank where they set the same thing, and nothing is dropped: the summon power ladder (`summon_dire`, `summon_elder`, `summon_ancient`) applies the highest rung held, whatever order they were bought in, while each rung's own modifiers (its add on Orange Magic) still count ([monsters.md](../modules/monsters.md#summoned-creatures)). There is no replace group and no `replaced` result: a perk taken is held. [V 2026-11-19, `test_bestiary.py`]

## Excluded perks

A perk may list `excludes` (GD_S05_04): perk refs it blocks and that block it. `take_perk` refuses a perk that a held perk excludes, or that excludes a held perk, with `unmet` entry `{needs: not_excluded, key}`. Each exclusion is listed on both perks, which `validate.py` checks, and `validate.py` and `monster_sheet` fail a monster or template that holds two perks that exclude each other. [V 2026-11-19, `progression` and `monster_sheet` vectors, op `take_perk`]

- **The trip and disarm lines** of a range exclude each other: with Low Sweep or Hooking Blows you cannot take Bind and Wrench or Wrenching Blows, and the other way round; the ranged lines the same ([actions.md](actions.md#rider-perks)). A melee line does not exclude a ranged line. [A]
- **Summon natures** (`summon_demonic`, `summon_angelic`, `summon_otherworldly`) exclude each other: a caster holds one nature.

## Perk respec

A GM may allow, and a game may sell, a **perk respec**: the actor gives back perks and buys again with the same number of perk picks, each new pick checked by `take_perk` at the actor's current level and sheet. A respec touches only perks: attributes, tag skills, spent skill points, and anything rolled (HP, MP, and stamina growth, the luck roll) stay as they are. It is the way from one excluded line to the other, or from one summon nature to another. Core sets **no limit** on respecs: when, how often, and at what cost is at the game's or the GM's discretion. [A, GD_S05_04]

## Two sheets, one rule set

A sheet is how a character's skills are written down. Both sheets below read the same
`skill_start`, the same costs, and the same cap; neither is a second rule set. (M5-49)

### Track only what you raise

A sheet writes only the skills the character has raised. Any other skill reads its starting
value, `skill_start` of its `associated_ability`, as a monster's unwritten skill already does
([actor-sheet.md](actor-sheet.md)). A written skill reads what is written. So a newcomer's sheet
holds their tag skills and the few they spend on, and a game that tracks all 44 skills gets the
same numbers. [V 2026-11-12, `progression` vectors, op `read_skill`]

### The grouped sheet (variant)

A table may play with fewer, broader skills. The `skill_groups` collection
(`ruleset/data/skill_groups/core.json`) puts every skill in exactly one group. A tracked group
(Melee, Ranged, Defense, one group per magic color, Stealth, Social, Knowledge, Wilds, Craft,
Athletics, Medicine) holds the ranks the character bought for it. An untracked group (Armor:
the four armor skills) holds none.

1. **Reading.** On a grouped sheet a member skill reads its own `skill_start` plus its group's
   ranks. A skill in an untracked group reads its `skill_start` alone. Each member keeps its own
   attribute, so a Melee rank raises blades (STR) and piercing (AGI) by the same point. [V 2026-11-12, `progression` vectors, op `read_skill`]
2. **Spending.** One rank of a group costs the skill cost, `normal` or `tag`, times
   `ceil(members / members_per_step)`. With `members_per_step` 2, a one- or two-skill group costs what one
   skill does, Melee (4) costs twice that, and Craft (7) four times. A group point buys
   several skills at once and none of them alone, so the price stays below the members' sum. [A]
   Tagging works on groups: a grouped sheet tags 3 groups.
3. **The cap.** A group rank is not bought when it would take its highest member past
   `skill_cap`; the caller passes that member's value as `skill`. [V 2026-11-12, `progression` vectors, op `spend` with `group`]
4. **An untracked group cannot be bought.** Spending on one is refused. [V 2026-11-12]

A character moves from a grouped sheet to a full one by writing each tracked member's current
value as its own skill. [A]

## Resource growth

Each level-up after the first adds a luck roll to each resource pool, on top of its row's `per_level_flat`: HP `4 + hp_roll`, mana `2 + mp_roll`, stamina `2 + sp_roll`. Each roll is an input from 0 to `pool_roll_max`, one per pool, so a vector pins it. A roll out of range is refused. `level_up` returns each pool's `gain`. The caller adds the rolls to the actor's stored `growth`, which the derived function reads ([derived.md](derived.md)).

## Not in the data

XP awards are guidance to designers, not a rule.
