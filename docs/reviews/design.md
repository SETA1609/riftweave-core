# Review: game design (docs/core, docs/modules, ruleset/data, ruleset/schemas)

Modified: 2026-12-23

- Reviewer: Fable, session 2026-12-16
- Baseline: f3d7993e40a6881cecff6a03e73462ed884db4ae (origin/development)
- Status: in progress
- Sessions: 1 (this file is continued, see Resume)

## Coverage

A directory name alone means every file under it was vetted. Data files marked vetted were read through python tabulations of every row's design fields (keys, levels, numbers, refs), not line by line.

| Path | State | Session | Notes |
| --- | --- | --- | --- |
| `docs/core/balance.md` | vetted | 1 | |
| `docs/core/progression.md` | vetted | 1 | |
| `docs/core/resolution.md` | vetted | 1 | |
| `docs/core/checks.md` | vetted | 1 | |
| `docs/core/derived.md` | vetted | 1 | |
| `docs/core/actor-sheet.md` | vetted | 1 | |
| `docs/core/actions.md` | partial | 1 | Pool, Held AP, Costs, moves, loadout, Cast AP, Rider perks, two clocks read; Maneuvers, Ranged maneuvers, The maneuver attempt, The action menu pending |
| `docs/core/combat.md` | partial | 1 | Order, Reading the steps, Block and dodge perks, shield bash read; from Attacks by loadout on pending |
| `docs/core/casting.md` | partial | 1 | to Delivery and saves, Spellcraft, Paid cost, Bound weapons read; Damage to a target, world target, Summons, Minions, bonded summoner pending |
| `docs/core/templates.md` | partial | 1 | The undead and Taking one on read |
| `docs/core/` (rest) | not started | - | perk-ladders.md and formula-trees.md are generated from data (skip) |
| `docs/modules/progression.md` | vetted | 1 | |
| `docs/modules/combat.md` | partial | 1 | §10 and §11-13 read |
| `docs/modules/magic.md` | partial | 1 | color table, spell knowledge, cost formula read |
| `docs/modules/weapons.md` | partial | 1 | material attack section read |
| `docs/modules/armor.md` | partial | 1 | piece DR examples (grep) |
| `docs/modules/monsters.md` | partial | 1 | growth, hit points, derived monsters read |
| `docs/modules/attributes.md` | partial | 1 | the attribute modifier read |
| `docs/modules/` (rest) | not started | - | |
| `docs/design/`, `docs/stories/` | not started | - | |
| `ruleset/data/progression/` | vetted | 1 | |
| `ruleset/data/derived/` | vetted | 1 | |
| `ruleset/data/actions/` | vetted | 1 | |
| `ruleset/data/resolution/` | vetted | 1 | |
| `ruleset/data/casting/` | vetted | 1 | |
| `ruleset/data/balance/` | vetted | 1 | |
| `ruleset/data/skills/` | vetted | 1 | |
| `ruleset/data/spells/` | vetted | 1 | |
| `ruleset/data/features/` | vetted | 1 | |
| `ruleset/data/races/` | vetted | 1 | |
| `ruleset/data/backgrounds/` | vetted | 1 | |
| `ruleset/data/maneuvers/` | vetted | 1 | |
| `ruleset/data/natural_weapons/` | vetted | 1 | |
| `ruleset/data/effects/` | partial | 1 | color, phase, base_cost, channels, craftable tabulated; descriptions and other fields pending |
| `ruleset/data/equipment/bases/weapons/` | vetted | 1 | |
| `ruleset/data/equipment/bases/armor/` | vetted | 1 | |
| `ruleset/data/equipment/` (rest) | partial | 1 | `consumables.json` grep for scrolls only; `armor.json` first row; accessories, ammunition, gear, weapons.json pending |
| `ruleset/data/materials/` | partial | 1 | metals and woods read; phase counted for all |
| `ruleset/data/character_templates/` | partial | 1 | first 400 characters of each row |
| `ruleset/data/combat/` | partial | 1 | `pipeline.json` vetted; `damage_types.json` first rows; `situations.json` pending |
| `ruleset/data/attack_sequences/` | partial | 1 | first 1200 characters |
| `ruleset/data/monsters/` | partial | 1 | every row listed (level, role, attacks, perks); not composed or balanced |
| `ruleset/modules/wuxing/data/wuxing.json` | partial | 1 | phases and cycles read |
| `ruleset/data/` (rest) | not started | - | conditions, hazards, economy, loot, ingredients, crafting, gems (phase only), tiers, summons, stances, origins, modifier_targets, skill_groups, builds, examples, formulas, checks, rest, weapon_families |
| `ruleset/schemas/` | not started | - | |
| `ruleset/scripts/` | skipped | - | out of scope (code) |
| `docs/design/mockups/` | skipped | - | out of scope (mockups) |

## Findings

### Open

#### R-001 [high] Monsters gain 17 in every fighting skill per level while a player splits one pool of about 17.5 across all skills
- Where: `ruleset/data/progression/core.json` (`monster_skill_growth.per_level` 17); `docs/core/actor-sheet.md` (Fighting skills grow with level)
- What: a monster's every unwritten `combat` and `magic` skill (each weapon skill, evasion, shields, the four armor skills, all nine `<color>_magic`) reads `start + 17 x level`. The justification is "an average actor's pool (INT 5, LCK 5: 5 + 5 x 2 + 2.5) spent on one tag skill". A player has one pool for all 44 skills and needs at least a weapon skill and Evasion (the evasion band is `evasion_skill / 4`).
- Why it matters: from level 1 a monster has the player's best skill in attack, evasion, and every magic color at once. The claim "within 15 points at every level from 1 to 30" holds only for the one skill the player pours the whole pool into; the player's second fighting skill falls far behind.
- Evidence: [V] computed (START = 5 + 2 x 5 = 15):
  - Monster, any combat skill: L1 32, L2 49, L3 66, L4 83, L5 100 (capped from L5 on), in every combat and magic skill at once.
  - Player, pool 17.5 a level, split over weapon + evasion both tagged (8.75 each): L1 23.75, L3 41.25, L5 58.75, L10 100 (L10 = 15 + 8.75 x 10).
  - Player who also keeps a tagged armor skill (three tags, 5.83 each): L5 44, L10 73, L15 100.
  - At L5 the monster's evasion band is 25 against a player's of about 14; its attack reads 100 against the player's 59.
- Suggestion: owner's call. Options: grow a monster's single main attack skill by `per_level` and the rest by half; or compare against the pool split over two or three skills; or keep it and say a monster's flat skill line is intentional.

#### R-002 [high] Every fighting skill reaches the cap by about level 5 to 15, so the d100 axis is flat for most of a 30-level career
- Where: `ruleset/data/progression/core.json` (`skill_points`, `skill_cost`, `skill_cap`, `max_level` 30); `docs/core/actor-sheet.md` ("a player's main skill reaches 100 by level 5 to 8")
- What: a tag skill bought with the whole pool caps at 100 by level 5; monsters cap all fighting skills at level 5 (R-001). After that, attack against any monster of level 5 or more is a fixed roll: miss only on a fumble, evaded when the margin is under `E` (at most 25, or 50 when dodging).
- Why it matters: levels 6 to 30 (25 of 30 levels) add nothing to the attack and defense rolls between a capped player and any monster level 5 or more; the level difference shows only in HP, damage dice, and perks. Skill points after capping go to breadth, which is a design choice, but the docs present skills as the core growth axis.
- Evidence: [V] tag skill START 15 + 17.5 x L >= 100 at L = 4.9; monster `15 + 17 x L` >= 100 at L = 5. `evasion_rate` = skill / 4 (`combat/pipeline.json`), so the evaded share at skill 100 against an attacker at 100 is 25 rolls of 100 for every pair of capped actors. `docs/modules/progression.md` (Level 30 cap) says specialization is intended, but does not mention that the specialized skills stop mattering by level 5 to 10.
- Suggestion: owner's call whether the flat axis after the early levels is intended (then say so in `docs/core/progression.md`) or whether the cap, the pool, or the evasion band should scale (for example a band that reads the attacker's surplus over 100, which `resolution.md` already keeps as a buffer).

#### R-003 [medium] Intelligence governs 17 of 44 skills, the skill-point pool, mana, and all magic; Willpower governs 1 skill and Luck none
- Where: `ruleset/data/skills/core.json` (`associated_ability`); `ruleset/data/progression/core.json` (`skill_points` = 5 + INT x 2 + luck_roll); `ruleset/data/derived/core.json` (`mp` = INT x 8)
- What: INT seeds every `<color>_magic`, lore, investigation, medicine, repair, alchemy, crafting, enchanting, and engineering, and also sets the pool size. Each INT point is +2 skill points a level (+60 over a career at 30 pools), +2 start on 17 skills, and +8 mana.
- Why it matters: a dominant attribute. Every build profits from INT through the pool, so a fighter that takes low INT loses 60 skill points per point given up. WIL (only `animal_handling`) and CHA (3 skills) are weak picks by comparison.
- Evidence: [V] counted: int 17, agi 8, str 6, per 6, end 3, cha 3, wil 1, lck 0 skills. Career pool at INT 4 = 30 x 13 = 390 + luck; at INT 9 = 30 x 23 = 690 + luck (77% more).
- Suggestion: owner's call; for example a pool that reads a fixed base plus a smaller INT term, or move crafting skills to other attributes.

#### R-004 [medium] The attacks-per-turn table in actions.md assumes a full pool on the first turn, which the partial-start rule forbids
- Where: `docs/core/actions.md` (Held AP, the table "Attacks per turn over six turns"); same file (Pool, "A fight starts on a partial pool": `start = max(pool - 1, 2)`)
- What: the table gives "1 1 1 1 1 1" for a one-handed weapon at pool 3 and "1 1 2 1 1 2" at pool 4. With the first turn at `pool - 1` (2 at pool 3, 3 at pool 4), the first turn at pool 3 makes no 3-AP attack, and pool 4 doubles on turn 4, not turn 3.
- Why it matters: the table is the doc's evidence that "every loadout attacks at least every second turn at pool 3"; it was computed under the rule GD_S19_06 replaced. A character with AGI 5 or less and a one-handed weapon cannot attack on the first turn of any fight.
- Evidence: [V] simulated (carry 2, cap 10, cost from the table):
  - pool 3, cost 3: full start [1,1,1,1,1,1]; partial start [0,1,1,1,1,1]
  - pool 3, cost 2: full [1,2,1,2,1,2]; partial [1,1,2,1,2,1]
  - pool 4, cost 3: full [1,1,2,1,1,2]; partial [1,1,1,2,1,1]
  - pool 4, cost 4: full [1,1,1,1,1,1]; partial [0,1,1,1,1,1]
- Suggestion: recompute the table with the partial start, and decide whether a 3-AP attack should be impossible on the first turn at AGI 1 to 5 (a question for the owner).

#### R-005 [low] Action points step only at AGI 3, 6, and 9, so AGI 4-5, 7-8, and 10 buy no AP
- Where: `ruleset/data/derived/core.json` (`ap`: base 2, per_point 1, divisor 3)
- What: `2 + floor(AGI / 3)` gives 2, 2, 3, 3, 3, 4, 4, 4, 5, 5 for AGI 1 to 10; AGI 10 equals AGI 9.
- Why it matters: AP is the strongest combat number (R-004); the 10th point of AGI is dead for it, and a point-buy that lands on 4, 5, 7, or 8 is wasted for AP. AGI still seeds 8 skills, so not fully dead.
- Evidence: [V] computed from the row.
- Suggestion: none required; note it in `attributes.md` so players know the breakpoints.

#### R-006 [medium] The perk catalogue description in docs/modules/progression.md disagrees with the data
- Where: `docs/modules/progression.md` (The catalogue); `ruleset/data/features/core.json`
- What: the doc says "96 perks (`type: perk`) ... at five level tiers (1, 6, 12, 18, 24 ...)" and is tagged [V 2026-11-06]. The data has 189 perks, gated at levels 1, 4, 6, 8, 10, 12, 14, 16, 18, 20, 24, and 28. The same section then names "tier 28" perks (Bardic Anthem, Skald's Saga), which contradicts its own five tiers.
- Why it matters: the doc is the stated design of the perk ladder, and a [V] tag on a stale claim misleads.
- Evidence: [V] counted gates: {1: 45, 6: 42, 12: 28, 18: 19, 8: 13, 10: 10, 14: 9, 4: 8, 24: 5, 20: 4, 16: 3, 28: 3}.
- Suggestion: update the count and the tier list, or state the tier rule that the data follows.

#### R-007 [low] docs/modules/progression.md counts 36 skills; the data and docs/core count 44
- Where: `docs/modules/progression.md` (Level 30 cap and max-INT/LCK characters: "There are currently 36 skills", "36 x 75 = 2,700 ranks"); `docs/core/progression.md` ("a game that tracks all 44 skills"); `ruleset/data/skills/core.json` (44 rows)
- What: the worked arithmetic uses 36 skills.
- Why it matters: the "can a max character cap everything" estimate is off by 8 skills (about 600 ranks more).
- Evidence: [V] `len(skills)` = 44. The section also contains an unfinished thought: "gives 4-5 ranks from the current 0-5 range? No - using the updated 0-10 range".
- Suggestion: recompute with 44 and remove the draft sentence.

#### R-008 [high] A worn armor set stops every monster hit the damage bands allow, at every tier
- Where: `ruleset/data/balance/core.json` (`tiers[*].expected_damage`, `tiers[*].worn_dr`); `docs/modules/combat.md` (§10 Damage and DR by tier); `docs/modules/armor.md` (Piece DR = dr_base + material.armor.defense)
- What: the monster damage gate holds a monster's strongest hit to its tier's expected damage (early 4-7, mid 7-12, high 10-16, endgame 14-22). The worn-set DR bands are the same at every tier: light 3-8, medium 8-18, heavy 14-28. DR is a flat subtraction (`docs/core/combat.md` step 6). A medium set at its band floor (8) stops every early hit; a heavy set at its floor (14) stops every early, mid, and high hit and most endgame ones.
- Why it matters: `docs/modules/combat.md` §10 states the rule "Expected DR should stay below expected damage per hit, or the fight stalls", and the data breaks it for medium and heavy at every tier. With material defense added per piece, a steel heavy set is far above the band: the doc's own examples give steel plate cuirass 10, helmet 7, gauntlets 6, greaves 7 = 30 DR, plus a steel shield 7 = 37, more than twice the highest endgame hit (22). Only crits, pierce, magic, and non-armor damage types can hurt such a character, so physical monsters (most of the bestiary: bites, claws, slams, weapons) are harmless to a well-armored player from about level 1 on.
- Mitigation already in data: the `piercing` damage type halves DR (`armor_pierce_partial`), so bites, arrows, bullets, and spears meet 15 DR instead of 30; even then the endgame band's middle (18) lands 3. Slashing and bludgeoning (claws, slams, swords, hammers) get no such cut.
- Evidence: [V] read the bands in `balance/core.json`; [V] the steel piece numbers are quoted from `docs/modules/armor.md` lines 195-199; [V] dr_base from the armor bases (full_plate 6, plate_cuirass 5, helmet 2, greaves 2, gauntlets 1, tower_shield 4) and steel `armor.defense` 5 in `materials/core.json`. [A] that the monster_damage gate passes on CI (not run here): it is the stated design target either way.
- Suggestion: owner's call. Scale worn-set bands by tier (the §10 table already does, see R-009), make material defense apply once per set or as a share, or turn DR into a percentage. Also make `worn_set_dr` a gate once settled.

#### R-009 [medium] The per-tier DR columns in docs/modules/combat.md §10 disagree with the flat worn_dr bands in data and with the sentence below the table
- Where: `docs/modules/combat.md` (§10 Damage and DR by tier); `ruleset/data/balance/core.json` (`tiers[*].worn_dr`); `docs/core/balance.md` (Bands: "the DR of a worn set per armor category")
- What: the table gives DR per tier (Light 1-3 / 2-4 / 3-5 / 4-6, Medium 2-4 / 3-6 / 5-8 / 6-10, Heavy 3-6 / 5-10 / 8-14 / 10-18). The sentence under it says "Total worn DR is roughly 3-8 light, 8-18 medium, 14-28 heavy", and the data copies that one band into all four tiers. `balance/core.json` says the bands are "the guideline bands of modules/combat.md §10 as data".
- Why it matters: the two readings differ by a factor of about 3 to 5 at the early tier (heavy 3-6 against 14-28); which one is the design decides whether R-008 is a data bug or a doc bug.
- Evidence: [V] read both. The table's per-tier values fit under expected damage (heavy endgame 10-18 against 14-22), which suggests they are the per-piece or intended values and the data took the set totals.
- Suggestion: owner to say which is the set band; then make the table and the data agree.

#### R-010 [medium] docs/modules/combat.md §10 uses an evasion rate of 50 at skill 100 and a skill benchmark table that the kernel and data contradict
- Where: `docs/modules/combat.md` (§10 Skill benchmarks and heuristics); `ruleset/data/combat/pipeline.json` (`evasion_rate` = skill / 4); `docs/core/actor-sheet.md` (fighting skill growth)
- What: (1) "Two equal fighters at 100 attack and 100 evasion (rate 50): rolls 1 to 50 hit, 51 to 99 are evaded" - the data gives 100 / 4 = 25 (50 only in the dodge stance). (2) The benchmark table puts weapon skill at 35-50 at level 5, 50-65 at level 10, and 85-100 at level 30. `actor-sheet.md` says "a player's main skill reaches 100 by level 5 to 8", and a monster's fighting skills are 100 from level 5 (R-001).
- Why it matters: encounter builders read §10; it describes a slower game (cap near level 30) than the data plays (cap near level 5).
- Evidence: [V] read both; [V] `15 + 17 x 5` = 100.
- Suggestion: update §10 to the data, or change the data if the slower curve is the intended one (ties to R-002).

#### R-011 [medium] A weapon material's `attack` has no defined effect in the combat pipeline, while armor material `defense` adds to every piece's DR
- Where: `ruleset/data/materials/core.json` (`weapon.attack`); `docs/modules/materials.md` ("Bonus to the item's attack/damage rating"); `docs/modules/weapons.md` (Material Attack Bonuses: "Apply the material's weapon.attack bonus"); `docs/core/combat.md` (Order, steps 1 and 3)
- What: the docs never say whether `weapon.attack` is a to-hit add or a damage add. Step 1 reads `weapon_skill + attack mods`; step 3 reads dice, attribute modifier, called shot, maneuver, and bane, with no material term. Armor's `defense` is defined (`Piece DR = dr_base + material.armor.defense`).
- Why it matters: steel is +5 DR on each of four or five armor pieces and +5 of undefined meaning on the weapon. If it is to-hit, it is worth little on a d100 that caps at 100 by level 5 (R-002), and the arms race between armor and weapons is one-sided (R-008).
- Evidence: [V] read the four places quoted.
- Suggestion: state the meaning (owner's call) and name the pipeline step that reads it.

#### R-012 [high] Template perks (Phylactery, Vampiric Bite, Fed Regeneration, Night Sight) are ordinary level-1 perks with no prerequisite, so any player can take them
- Where: `ruleset/data/features/core.json` (`phylactery`, `vampiric_bite`, `fed_regeneration`, `night_sight`); `docs/core/templates.md` (vampire row grants them); `docs/core/progression.md` (rule 5: the row must be `type: perk`, then each requirement)
- What: the four rows are `type: perk` with `prerequisite: { abilities: {}, perks: [] }`. `take_perk` checks only type, rank, level, attributes, skills, perks, weapon, and exclusions, so all four pass for a new character at level 1, and also as a human's Ambition starting perk.
- Why it matters: Phylactery grants `phylactery_return`: the character returns after its body is destroyed. A player taking it on their first level-up makes death non-final, which breaks the game's loss condition. Vampiric Bite (`vampiric_drain` 100) and Night Sight (darkvision 12, better than the elf's racial trait) are also free power for a non-vampire.
- Evidence: [V] read the four rows; [V] read `progression.md` rule 5 (no check that a perk is template-only).
- Suggestion: give these a type or flag that `take_perk` refuses (owner's call on the shape), or gate them on holding the template.

#### R-013 [medium] The Gifted creation perk is a net gain at average INT: +1 to all eight attributes for a 10% pool cut that its own +1 INT pays back
- Where: `ruleset/data/features/core.json` (`gifted`: add 1 to each attribute, `multiply skill_point_pool 0.9`)
- What: +1 INT adds 2 to the pool before the 0.9. Pool with Gifted = 0.9 x (pool + 2) = pool + 1.8 - 0.1 x pool, which is more than the pool whenever the pool is under 18.
- Why it matters: at INT 5 and LCK 5 (pool 17.5) Gifted yields 17.55 points a level and also +8 attribute points (80% of the whole point-buy), +2 on every skill's start, +8 HP, +8 MP, and AP breakpoints. It is a creation "tradeoff" with no cost for most builds, so a dominant pick.
- Evidence: [V] computed: INT 4, LCK 5: 15.5 without, 17.55 with; INT 5: 17.5 vs 17.55; INT 7: 21.5 vs 21.15; INT 10: 27.5 vs 26.55.
- Suggestion: owner's call; for example a larger cut, or a cut on the pool after INT is read at its pre-Gifted value.

#### R-014 [medium] Battle Tempo gives +1 AP to every character at level 12 with no other requirement
- Where: `ruleset/data/features/core.json` (`battle_tempo`: prerequisite level 12 only, `add ap 1`)
- What: the AP pool is 3 to 5 for AGI 3 to 10; +1 AP is 20% to 33% more actions every turn, for any build.
- Why it matters: compared with other level-12 perks (+5 aura attack, +1 crafted quality, +10 mental resist) it is the one pick every build takes, so it is a tax, not a choice. `docs/modules/combat.md` §13 rule 1 says "One rank improves one thing by about 10-25%"; at pool 3 it is 33%. `glass_frame` sells the same +1 AP for 25% of HP.
- Evidence: [V] read the row and the AP table in `derived/core.json`.
- Suggestion: owner's call; gate it on AGI, or on a combat skill, as most combat perks are.

#### R-015 [medium] Common Elf and Common Dwarf are strictly worse than their sibling subraces
- Where: `ruleset/data/races/core.json` (`common_elf`, `common_dwarf`, against `green_elf`, `black_elf`, `hill_dwarf`, `mountain_dwarf`)
- What: the two "common" subraces add nothing to the parent (no ability modifier, no trait). Green Elf adds PER +1 and Woodland Stride; Mountain Dwarf adds STR +1 and two flags; Hill Dwarf adds WIL +1 and +1 HP a level.
- Why it matters: a dead choice in character creation: a player picking a common subrace loses one attribute point and a trait for nothing.
- Evidence: [V] read the rows: `common_elf ... None ... []`, `green_elf ... {'per': 1} [woodland_stride]`.
- Suggestion: owner's call: give the common subraces their own small trait, or make the parent itself playable and drop them.

#### R-016 [medium] Human looks dominant: +2 attribute points, a fourth tag skill, and a bonus level-1 perk
- Where: `ruleset/data/races/core.json` (`human`: CHA +1, LCK +1, `human_versatility`, `human_ambition`)
- What: human gets the highest net modifier (+2, tied with dwarf and catman), plus `tag_skills +1` (the same as the Genius creation perk, which costs 15 starting points) and `starting_perks +1` (a full level of perk progression). Elves get net +1 and darkvision, charm resistance, +10 investigation; dwarves net +2 with 25% poison and disease resistance, darkvision, +10 repair and crafting.
- Why it matters: a fourth tag skill halves the cost of one more skill for 30 levels (worth about one third of all tag value), and a perk is a level's main gain. The non-human packages are mostly situational flags.
- Evidence: [V] read the rows and traits. [A] the relative value; no worked comparison exists in `docs/modules/race.md` (not read this session).
- Suggestion: owner question: is human meant to be the strongest generalist? If not, price Versatility or Ambition against Genius.

#### R-017 [low] No playable race is fire phase
- Where: `ruleset/data/races/core.json` (`phase`)
- What: phases of playable races: earth (human, hill dwarf), wood (elf, green elf by inheritance, wolfman), metal (dwarf, mountain dwarf, catman), water (black elf). None is fire.
- Why it matters: the wuxing cycles read a character's phase; one of five phases is unavailable to a player at creation. A wuxing asymmetry the module docs describe as symmetric.
- Evidence: [V] read the rows. [U] whether `docs/modules/wuxing.md` expects every phase to be playable (not read this session).
- Suggestion: owner's call.

#### R-018 [low] Racial traits use D&D terms the ruleset has no rule for, and one names a different skill than its text
- Where: `ruleset/data/features/core.json` (`mountain_dwarf_armor_training`, `black_elf_sunless_sight`, `elf_keen_senses`)
- What: Armor Training grants `proficient_light_armor` and `proficient_medium_armor`, but a classless ruleset has no armor proficiency (anyone may wear any armor, with skill and penalties). Sunless Sight says "disadvantage on checks in bright sunlight"; d100 roll-under has no advantage or disadvantage. Keen Senses says "+10 to detection (Perception) checks" and emits `add investigation 10`, an INT skill, not perception.
- Why it matters: Mountain Dwarf's trait does nothing (adds to R-015), and Sunless Sight's penalty has no number.
- Evidence: [V] read the rows; [V] `skills/core.json` has `investigation` (int) and `insight` (per); no `perception` skill exists.
- Suggestion: restate them as modifiers on existing targets (for example `add` on the armor penalties, a numeric penalty under a sunlight flag).

#### R-019 [medium] Eight authored-only spells have no source in the data, and one scroll exists in the whole game
- Where: `ruleset/data/spells/core.json` (`steady_the_host`, `bound_bow`, `conjured_legion`, `raise_horde`, `divine_intervention`, `mark`, `recall`, `pocket_storage`); `ruleset/data/equipment/consumables.json` (one row of `type: scroll`, `scroll_fire_bolt`); `docs/modules/magic.md` (Spell knowledge: "Learning a spell (a scroll, a trainer, a perk)")
- What: these spells carry an uncraftable effect (`command_summons`, `bound_weapon`, `teleport`, `mark`, `recall`, `storage`) or are summon variants, so spellcraft and Research cannot produce them. No background, build, monster template, loot table, scroll, or perk in `ruleset/data` names them. 38 of 75 spells are named by no data row at all; the craftable ones are reachable by Research, these 8 are not.
- Why it matters: unreachable content: a player can learn them only from a trainer, which is not data. The whole violet school (9 spells) has no data source; Mark and Recall need a teacher that does not exist.
- Evidence: [V] grep of `core:spell/` over `ruleset/data` and the effects' `craftable` flags (uncraftable: summon, bound_weapon, teleport, mark, recall, storage, command_summons); [V] `grep -c '"type": "scroll"'` = 1.
- Suggestion: add a source per authored-only spell (scrolls, a perk that teaches it, or trainer rows), or say in `magic.md` that trainers are the GM's and list which spells need one.

#### R-020 [low] The Piercing skill has no weapon above 1d6, while Blades reaches 2d6 and Blunt 1d10
- Where: `ruleset/data/equipment/bases/weapons/` (skill `core:skill/piercing`: dagger 1d4, rapier 1d6, spear 1d6, war_pick 1d6)
- What: blades: battleaxe 1d8, longsword 1d8, glaive 1d10, halberd 1d10, greatsword 2d6; blunt: warhammer 1d10; piercing tops at 1d6 (mean 3.5), the bottom of the `weapon_dice` band (3.5 to 11).
- Why it matters: a character who tags Piercing (AGI) has no upgrade path in damage dice. The `piercing` damage type carries `armor_pierce_partial` (DR halved, `combat/damage_types.json`), which may be the intended trade; against low DR the smaller dice simply lose.
- Evidence: [V] tabulated every weapon base by skill and dice; [V] read the piercing damage type's tags.
- Suggestion: owner question: is half DR meant to pay for the smaller dice? If so, say so in `weapons.md`; if not, a 1d8 or two-handed piercing weapon.

#### R-021 [low] Melee weapons name no damage attribute in data; the STR and finesse AGI rule lives only in a module doc tagged [A]
- Where: `ruleset/data/equipment/bases/weapons/` (every blades, blunt, piercing, and unarmed base has no `ability`; ranged bases do); `docs/core/combat.md` (step 3: "if the attack names an ability ... with no ability the roll stands alone"); `docs/modules/attributes.md` (The attribute modifier: melee `str`, finesse `agi`)
- What: the kernel adds an attribute modifier only when the attack names one; the data names one only for ranged weapons. Which reader turns "melee" into STR is not stated in `docs/core/`.
- Why it matters: STR is the melee damage attribute in the design (abilities table: "melee damage, carry weight"); if a caller passes the weapon row as written, STR adds nothing to melee damage while AGI and PER add to ranged.
- Evidence: [V] tabulated `(skill, ability)` pairs; [V] read the two docs. [U] what `attack_sequence` passes (code, out of scope).
- Suggestion: write `ability` on the melee bases, or state in `docs/core/combat.md` where the default comes from.

#### R-022 [medium] Background packages are uneven, two teach a spell outside their own school, and six magic colors have no background
- Where: `ruleset/data/backgrounds/core.json` (`skill_bonuses`, `suggested_tag_skills`, `starting_spells`)
- What: (1) Bonus totals run from 26 (noble_scion, itinerant_priest) to 36 (street_urchin); the other eleven give 28 or 30. (2) `itinerant_priest` bonuses and tags white magic but starts with Mend Wounds (green); `arcane_apprentice` bonuses red magic but starts with Ward (blue). Neither raises the other school, so the starting spell rolls on an unraised skill (start 5 + 2 x INT, about 13 to 25). (3) Backgrounds with magic cover only red, green, and white; none for orange, yellow, blue, indigo, violet, or black. (4) Suggested tags differ from the bonused skills in two rows: noble_scion bonuses persuasion, insight, lore but suggests persuasion, deception, investigation; hedge_witch bonuses lore but suggests survival.
- Why it matters: street_urchin is a 38% larger head start than noble_scion; a priest's starting heal is a spell it will mostly fail at level 1; a player who wants a summoner, an illusionist, or a necromancer has no background for it.
- Evidence: [V] tabulated all 14 rows.
- Suggestion: owner's call: equalize totals (or say what pays for the difference), move the starting spells to the bonused school or add the bonus, and add backgrounds for the missing colors.

#### R-023 [low] docs/modules/magic.md says green deals no damage and lists red's damage as four types; the effect data gives green poison damage and red six damage effects
- Where: `docs/modules/magic.md` (color table: green "none: restoration does not harm"; red "fire, frost, shock, force"); `ruleset/data/effects/core.json` (`damage_poison` color green; `damage_health` and `damage_stamina` color red)
- What: the doc and data disagree on which colors harm.
- Why it matters: `damage_poison` is craftable on the spell channel, so a green caster can craft a damage spell the design says green does not have, and the color table is the reference for new content.
- Evidence: [V] read the table rows and the effect rows (`damage_poison green wood`, `damage_health red wood`, `damage_stamina red earth`).
- Suggestion: owner's call: recolor the effect (black or blue) or update the table.

#### R-024 [medium] Fire and water are almost absent from gear and materials, so the wuxing cycles hit one phase much more than the others
- Where: `ruleset/data/equipment/bases/weapons/`, `ruleset/data/equipment/bases/armor/`, `ruleset/data/materials/core.json`, `ruleset/data/effects/core.json` (`phase`); `ruleset/modules/wuxing/data/wuxing.json` (overcoming fire -> metal, 0.5)
- What: phase counts. Weapon bases: metal 19, wood 13, earth 4, fire 0, water 0. Armor bases: metal 12, earth 9, wood 5, fire 0, water 0. Materials: metal 6, wood 4, fire 1, earth 1, water 0. Effects with a phase: wood 9, earth 5, fire 3, water 3, metal 2. Gems are even (2 each). The cycle data itself is symmetric (5 edges per cycle).
- Why it matters: most player gear is metal, which fire overcomes and water weakens (metal is water's mother), while no gear is fire or water. With the wuxing module on, fire effects and fire monsters are systematically stronger against a typical kit, and a player cannot pick fire or water gear (no race either, R-017). `AGENTS.md` presents the five phases as one orthogonal system.
- Evidence: [V] counted with python over the rows (`phase`, or `overrides.phase`).
- Suggestion: owner's call: is the skew intended (metal as the "civilized" default)? If not, add water and fire materials (the module's insulting and generating edges then have something to act on).

#### R-025 [low] Resistance is written two ways, and one of them calls frost "cold"
- Where: `ruleset/data/character_templates/core.json` (`lich`: `cold_resistance` 50, `necrotic_resistance` 50); `ruleset/data/features/core.json` (`dwarf_resilience`, `iron_stomach`: `poison_resistance` 25 described as "a quarter less"; `summon_demonic`: `resist fire 5`); `ruleset/data/combat/damage_types.json` (the type is `frost`); `docs/core/combat.md` (step 7: resist is a flat subtraction by damage type)
- What: the kernel's `resist` operation is a flat subtraction keyed by damage type; the `*_resistance` targets are pending percentages with their own names. `cold` is not a damage type.
- Why it matters: the same idea has two units (points and percent) and two vocabularies; when the pending targets get an engine, `cold_resistance` will not match `frost` damage.
- Evidence: [V] grep counts: cold_resistance 2, necrotic_resistance 2, poison_resistance 6, disease_resistance 6, undead_resistance 3, magic_resistance 2, radiant_vulnerability 3; `resist` operations in `conditions/core.json`.
- Suggestion: one mechanism for damage-type resistance, named by the damage type key.

#### R-026 [low] The mace is strictly worse than the quarterstaff, and Blunt has no light weapon
- Where: `ruleset/data/equipment/bases/weapons/mace.json`, `quarterstaff.json`, `shortsword.json`; `ruleset/data/attack_sequences/core.json` (light weapon 2 AP, one-handed 3 AP)
- What: mace: blunt, 1d6, no properties, 10 gold, weight 3. Quarterstaff: blunt, 1d6, `versatile`, 2 silver, weight 4. Same skill and dice; the quarterstaff adds a property and costs a fiftieth. Blunt has no `light` weapon, so its one-handed attack always costs 3 AP, while Blades' shortsword (1d6, light, finesse) attacks for 2.
- Why it matters: a dead choice in the shop; and per AP a blunt fighter at pool 3 gets one 1d6 strike a turn where a blades fighter gets 1.5 (R-004 table, partial start).
- Evidence: [V] read the rows; [V] AP from `attack_sequences/core.json`.
- Suggestion: give the mace something (a `light` property, 1d8, or a DR-ignoring trait like Crushing Blow's), or drop it.

### Dismissed / no action

- **Perk prerequisite chains.** Checked every `prerequisite.perks` entry: each names an existing `type: perk` row, no prerequisite perk (or the tier it needs) opens later than the perk that needs it, no required rank exceeds the target's `ranks`, and every `rank_levels` list has one entry per rank. [V] python over `features/core.json`.
- **Attribute gates.** No perk needs an attribute above 9 at a level a point-buy cannot reach (4 + 10 points allows 10 at creation). [V] read the perk list.
- **Spell cast thresholds.** Every authored spell's computed cost (my own reading of the `magic.md` formula, summons not priced) is under the 100 skill cap, so every spell is castable by some character; the highest are Meteor 94 and Inferno 93. [V] computed; [A] summon pricing.
- **Mailed Casting rounding.** "Heavy armor with tier 1 is -23" is `floor(-30 x 0.75)` = -23, consistent. [V]
- **Wuxing cycle data.** Each of the four cycles has five edges, one per phase; the asymmetry is in the content (R-024), not the cycles. [V]

### Nits

1. `docs/modules/combat.md` §10 and `docs/core/derived.md` word HP growth as "4 per level after the first", but the data and both tables use `level x 4`, which counts level 1 (L1, END 4: 15 + 32 + 4 = 51).
2. `docs/modules/progression.md` (Level 30 cap): the draft sentence "gives 4-5 ranks from the current 0-5 range? No - using the updated 0-10 range" should be cut (also in R-007).
3. `ruleset/data/features/core.json` `vampiric_bite`, `fed_regeneration`: "Engine not yet built" inside a player-facing description.
4. `docs/core/checks.md` still says `opposed_by` comparison "is an open question in decisions.md", a frozen log; the open question has no current home.
5. `docs/modules/magic.md` color table puts frost and shock (water and wood phase) under red; worth one line saying color and phase are orthogonal so a reader does not expect red = fire.
6. `ruleset/data/features/core.json` `elf_darkvision`, `dwarf_darkvision`, and `night_sight` are three rows with the same text and modifiers (darkvision, range 12); one shared trait would do.

## Resume

- Stopped at: `ruleset/data/monsters/` (listed, not vetted) - about 70% of the session; stopping to keep the reserve.
- Reviewed up to: kernel progression, derived, actions (pool, held AP, costs, cast AP), combat pipeline order and block/dodge, resolution, checks, balance bands; perks, creation perks, racial traits, races, backgrounds, skills, spells, effect colors and phases, weapon and armor bases, maneuvers.
- Next: (1) `ruleset/data/monsters/` and `docs/modules/monsters.md`: compute each monster's composed attributes, HP (`derived hp x monster_hp_multiplier[role]`) and strongest hit against `balance/core.json` tiers, and its skills against R-001; (2) `docs/core/casting.md` from Summons on, `docs/core/commanding.md`, `ruleset/data/summons/`; (3) `ruleset/data/conditions/`, `hazards/`, `economy/`, `loot/`, `ingredients/`, `crafting/`, then the rest of `docs/modules/` (advancement, alchemy, crafting, magic-crafting, wuxing, factions, race).
- Open questions for the owner: is a flat d100 axis after level 5 to 10 intended (R-002)? Which DR band is the design, set or per-tier (R-009)? Is human meant to be the strongest generalist (R-016)? Is the metal-heavy phase skew intended (R-024)? Does half DR pay for piercing's smaller dice (R-020)?
- To resume: read this file, run `git diff f3d7993e40a6881cecff6a03e73462ed884db4ae..HEAD --stat`, mark vetted paths that changed as `stale`, continue from "Next".
