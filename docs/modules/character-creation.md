# Character Creation

Modified: 2026-11-29

**Status:** Core (reference procedure)

This document is the **step-by-step sequence** for building a 1st-level character from
the existing data. It assembles the rules defined in detail elsewhere —
[`progression.md`](./progression.md) (attributes, skills, perks, base level gains, full level-up procedure),
[`advancement.md`](./advancement.md) (breakthroughs with cores/elixirs),
[`backgrounds.md`](./backgrounds.md) (prior life, training packages, starting gear & spells),
[`race.md`](./race.md) (ancestry & lineage), and [`magic.md`](./magic.md) (spells) —
into one ordered checklist. Numbers here are the **ruleset reference**; a consuming
game may override them.

Creation choices have long-term weight: your race phase becomes your Wuxing foundation for breakthroughs, INT and LCK compound through every future skill-point pool and success chance, and your three tag skills lock in permanent 1:1 efficiency for the rest of the character's career.

> All of creation draws only on existing collections: `abilities`, `races`, `skills`,
> `backgrounds`, `features` (traits/perks), `spells`, `equipment`. Nothing here needs new schema.

---


In the apps, steps 1 to 5 and the sheet of steps 6 and 8 are one command, `creation`: an app draws the form from its `rules`, shows what `check` says after every change, and `finish` makes the stored actor ([docs/backend/creation.md](../backend/creation.md)).

## The sequence at a glance

1. [Choose a race](#1-choose-a-race) and [sex](#sex) → ability modifiers, element, speed, size, traits; male or female
2. [Assign attributes](#2-assign-attributes) → 8 attributes, 1–10
3. [Choose a background](#3-choose-a-background) → prior life, training, starting skill bonuses + gear + spells
4. [Choose creation perks](#4-choose-creation-perks-optional) → creation-only perks, with tradeoffs
5. [Pick 3 tag skills](#5-pick-3-tag-skills)
6. [Compute starting skills & spend the level-1 pool](#6-starting-skills--the-level-1-pool)
7. [Take starting perks](#7-starting-perks) → `starting_perks`, 0 unless a trait raises it (a human's *Ambition*: 1)
8. [Derive statistics](#8-derive-statistics) → HP, mana, carry, crit, initiative
9. [Learn spells & take equipment](#9-spells--equipment)
10. [Record your element](#10-record-your-element)

---

A first-time player can start from a [suggested build](./builds/README.md): attributes, creation perks, tag skills, where the points go, and a perk for every level, checked to be legal at level 30. A build is only a suggestion.

## 1. Choose a race

Pick a **playable** race from [`races/core.json`](../../ruleset/data/races/core.json)
— one whose `lineage.role` is `standalone`, `subrace`, or `kin`. The abstract
`parent` (elf, dwarf) and `template` (beastman) entries are **not** played directly;
their playable forms are the baseline subraces `common_elf` / `common_dwarf`, the
differentiated subraces (green/black elf, hill/mountain dwarf), and the beastfolk kin
(catman, wolfman, …). See [`race.md`](./race.md) for the lineage model.

For a **subrace**, resolve inheritance against its parent first (see
[`race.md`](./race.md) §3): the parent's `speed`/`size` carry over unless overridden,
`ability_modifiers` **sum**, and `traits` form the **union**.

Record from the resolved race:

- **`ability_modifiers`** — applied in step 2.
- **`phase`** — your **element / foundation**. This is your Wuxing affinity for elemental interactions (see `magic.md`) and becomes the reference for phase synergy on future breakthroughs (see `advancement.md` § Phase → Growth Affinity and the success formula).
- **`speed`**, **`size`**.
- **`traits`** — e.g. an elf's *Darkvision* / *Fey Ancestry*, a catman's *Retractable
  Claws*. (Human's *Versatility* grants **+1 tag skill** in step 5, and *Ambition*
  gives the **option of one starting perk** in step 7.)

### Sex

Choose the character's **sex**: **male** or **female**, the two `creation.sexes` of
[`progression/core.json`](../../ruleset/data/progression/core.json), each a key and a label. There is no
third choice for a living character (owner, 2026-11-24). It is kept on the stored actor (`sex`),
and **no rule reads it**: it changes no attribute, skill, or pool [A].

**None ("it").** An artificial or undead being (a golem, an undead, an animated object) has no
sex: `none`, shown as "it". It is not a choice. `creation.sexless_creature_types` names the
creature types that read `none` (`construct`, `undead`, `elemental`, `ooze`, and `plant`, owner
2026-11-24); a race or a monster of one of them reads `none`, and so does its monster sheet, and
the step is not asked. A character template that makes the character count as one of them (a lich,
a revenant) lets the player switch to `none`: the player's choice, never automatic, and removing
the template gives the old sex back (owner, 2026-11-24).

---

## 2. Assign attributes

The eight attributes (`str per end int wil agi cha lck`, defined in
[`abilities/core.json`](../../ruleset/data/abilities/core.json)) run 1–10.

1. **Start** every attribute at **4** (`creation.attribute_start`).
2. **Distribute 10 points** (`creation.attribute_points`) among them, to a maximum of **10**
   (`creation.attribute_max`) in any one. You may also **lower** an attribute below 4, down to
   **1** (`creation.attribute_min`): each point you take off is one more to spend, so CHA 1
   gives you 13 points for the rest. That's your choice; the rules don't stop it.
3. **Apply racial `ability_modifiers`** from step 1 (these can push a stat above the
   point-buy cap or below 4).

Order matters: spend your 10 points first, then layer the racial deltas on top.

The numbers are data, in the `creation` block of
[`progression/core.json`](../../ruleset/data/progression/core.json); the figures here quote it, and
[progression.md](../core/progression.md#character-creation) is the rule. The `progression`
command's `point_buy` checks a point-buy against them (GD_S07_07).

---

## 3. Choose a background

A **background** represents your character's prior life, profession, or origin. It grants a one-time package of skill bonuses (added on top of the normal attribute-seeded base), starting equipment, a small number of known spells (for appropriate concepts), and occasionally a minor feature or extra wealth.

Backgrounds are **optional**. Choose one from [`backgrounds/core.json`](../../ruleset/data/backgrounds/core.json) or skip this step for a blank-slate character.

The bonuses are flat additions at creation only — they do **not** consume your level-1 skill point pool and do not change how you spend points at 2:1 (normal) or 1:1 (tagged) ratios. See [`backgrounds.md`](./backgrounds.md) for the full design and many more suggestions.

Record what the background grants:
- **Skill bonuses** — add these directly to the affected skills after calculating their normal starting value (`5 + associated_ability × 2`).
- **Starting equipment** — add the listed items (and quantities) to your inventory. Equipment refs use `core:<category>/<key>` (e.g. `core:weapons/shortsword`, `core:armors/standard_shield`).
- **Starting spells** — add these to your known spells (you still need the governing magic skill to cast them well).
- **Wealth bonus** — add to your starting gold (the reference baseline is 100 gp + basic kit).
- **Suggested tags** — purely advisory; helps you pick coherent tag skills in the next step.

---

## 4. Choose creation perks (optional)

**Creation perks** (the former "traits") are perks in the perk table flagged
`type: "creation"` — selectable **only at creation**, each a double-edged deal.
These are the main way to get strong boons at the cost of meaningful drawbacks (in the style of classic advantages/disadvantages systems).

Currently available:

| Creation perk | Upside | Downside |
| --- | --- | --- |
| **Gifted** | +1 to every attribute | ×0.9 skill points per level-up pool |
| **Fast Shot** | ranged attacks ×1.2 faster | no aimed shots (flag) |
| **Heavy Handed** | melee damage ×1.25 | −1 AP ([actions.md](../core/actions.md#pool)) |
| **Glass Frame** | +1 AP | ×0.75 HP |
| **Small Frame** | +1 AGI | ×0.75 carry |
| **Genius** | +1 tag skill | −15 starting skill points |
| **Undead Phobia** | +2 WIL; 25% less from undead, poison, and disease | frightened while an undead is in sight |
| **Beast Phobia** | +1 STR; +10 Animal Handling | frightened while a beast is in sight |
| **Leather Allergy** | +1 END | no benefit from leather or hide items (flag) |
| **Iron Allergy** | +1 INT; exotic material affinity (flag) | no full benefit from iron or steel items (flag) |
| **Silver Sensitivity** | 30% less from undead; 10% chance to absorb hostile magic | no benefit from silver items (flag) |
| **Arcane Phobia** | 20% less from hostile magic; 15% chance to absorb it | frightened while a construct is in sight |

Every number in the table is a modifier on the trait's row in `features/core.json`, source
`feature:<key>`, origin `core:origin/trained`, as a perk's are
([progression.md](progression.md#what-a-perk-emits)). A flag is a `grant` whose rule is
written once in its `modifier_targets` row. [A] (M5-35)

Take **0–2** (`creation.creation_perks_max` in
[`progression/core.json`](../../ruleset/data/progression/core.json)). Their attribute bonuses apply now, alongside the
racial modifiers, and may exceed the normal caps. (*Genius* adds to your tag-skill
count in step 5 and reduces the pool in step 6.)

Some of these traits include hard restrictions (e.g. "cannot equip leather"). The engine or GM is expected to enforce these. They are balanced by strong, synergistic upsides that reward playing into the drawback (e.g. Leather Allergy pushes you toward metal armor playstyles).

The traits do not name shared effects: their modifiers are the rule, and their descriptions say it in words (M5-35).

---

## 5. Pick 3 tag skills

Choose **3 tag skills** (`tag_skills` in
[`progression/core.json`](../../ruleset/data/progression/core.json)) from [`skills/core.json`](../../ruleset/data/skills/core.json)
(any skill with `"taggable": true` — currently all of them). Humans pick a **4th**
(Versatility).

A tag skill costs **half as many** skill points for the same gain — normal skills
are bought at a 2:1 ratio (2 points for +1 rating), while tagged skills are bought at
a 1:1 ratio (1 point for +1 rating). Tagging is therefore about long-term efficiency
in your focus skills (an ongoing discount, *not* a flat starting bonus).

The skills span seven categories — combat (`blades`, `blunt`, `piercing`, `unarmed`, `block`, `bows`, `crossbows`, `guns`, `throwing_weapons`), the nine `<color>_magic` schools, stealth, social, knowledge, survival, and utility (`alchemy`, `repair`, `athletics`, plus crafting disciplines).

---

## 6. Starting skills & the level-1 pool

**Base rating** for every skill (before spending points), the `skill_start` formula in
[`progression/core.json`](../../ruleset/data/progression/core.json):

```
start = 5 + associated_ability × 2
```

Luck is **not** baked in here — it is applied at check time as `+floor(LCK/2)`.

Then spend your **1st-level skill-point pool**, the `skill_points` formula there, with its
`luck_roll` from 0 to LCK:

```
points = 5 + INT × 2 + random(0 … LCK)         // Gifted: ×0.9
spend:  normal skill 2:1 (2 points per +1) · tagged skill 1:1 (1 point per +1)
```

Skills cap at **100**. (Whether a fresh character receives the level-1 pool or starts
at bare base values is a per-game call; the reference assumes you get and spend it.)

---

## 7. Starting perks

Perks (`features` with `type: "perk"`) are the character-defining progression, gated
by `prerequisite` (`level` / `abilities` / `skills` / `perks`). Every normal level grants
**one perk**. A 1st-level character normally has **none** — their skill prerequisites
(e.g. *Pyromancer* needs `red_magic ≥ 50`) are out of reach at creation anyway.

**Starting perks** are normal perks (`type: "perk"`) taken at creation, up to
`creation.starting_perks`: **0** by default. A modifier on the target `starting_perks` raises it.
Each must be a perk whose prerequisites the new character already meets, after race,
attributes, background, creation perks, and tag skills, checked as a level-up perk is.

**Humans** may take **one** (their *Ambition* racial feature adds 1 to `starting_perks`); it is
an option, not a requirement. At level 1 that means an ability-only perk such as *Hardened Hide*
(`end ≥ 5`) or *Ever Watchful* (`per ≥ 6`). A human who has no perk worth taking yet may decline
and save it for later. *Ambition* does **not** raise the creation-perk cap: a human takes up to
`creation_perks_max` (2) trade-off traits like anyone else (GD_S25_02) [A, the owner confirms].

Note: creation perks (step 3) and level-up perks come from the **same table** —
they differ only in *when* you may take them (`type: "creation"` is creation-only and
not offered on level-up).

---

## 8. Derive statistics

From your final attributes (`progression.md` § Derived statistics), at `level = 1`:

| Stat | Formula | At level 1 |
| --- | --- | --- |
| Hit points | `15 + END × 8 + level × 4` | `19 + END × 8` |
| Mana | `INT × 8 + level × 2` (regen via WIL) | `2 + INT × 8` |
| Stamina | `10 + END × 5 + level × 2` (regen via WIL) | `12 + END × 5` |
| Action Points | `2 + floor(AGI / 3)` per turn; the pool carries over between turns but cannot exceed 10. | `2 + floor(AGI / 3)` |

**Resistance, Disease & Poison (new full systems — see `attributes.md` for complete rules):**

- **Base Disease/Poison Resistance**: `END × 5 + bonuses` (as % reduction or d100 roll bonus). Add flat bonuses from race traits, backgrounds, and creation perks (implemented as innate `resist` effects with parameter "poison" or "disease" and value as %).
  - Example: Dwarf (END 8 base + racial) starts with ~40 + 25% = 65% base disease/poison resistance.
  - Magic/Status Resistance: `WIL × 4 + bonuses` (for magic, paralyze, fear, etc.). Per-type via `resist` effects (parameter "magic", "undead", phases, etc.).
- **Disease System**: Exposure (failed resistance roll vs disease effect) leads to incubation (duration), symptoms (applied as damage/drain/control effects), and possible progression/contagion. Periodic resistance rolls (e.g. daily) to fight it off. Cure via `cure` effect (parameter "disease" or specific like "blight").
  - Samples in effects: Blight (wood-phase vitality drain), Fever (stamina/END drain), Plague (severe contagious damage).
  - At creation: Calculate base from END + bonuses. Some creation perks (e.g. Undead Phobia, Silver Sensitivity) or racial traits grant starting % resistance or vulnerabilities.
- **Poison System**: Delivered via "poison" channel (coatings, consumables, monster attacks). Resistance roll on application to negate/reduce. Poisons are effects tagged ["poison"] (or the generic `poison` effect core:effect/poison) that can generically apply other effects via their `sub_effects` array (the symptoms: damage, drain, control like paralyze). This supports recursive application of non-poison effects as payload. However, sub_effects of a poison must not include any effect with "poison" tag (to prevent recursion). 
  - Samples: poison_paralytic (sub_effects: [11] paralyze), poison_weakness (sub_effects: [6] damage_stamina), poison_health_drain (sub_effects: [5] damage_health). The generic poison (core:effect/poison) provides the mechanism for custom/generic poisons.
  - At creation: Same base resistance calc as disease. Alchemy skill and poison kits from backgrounds enable brewing/preparation. Creation perks can provide resistance or poison-related benefits/drawbacks (granted as resist effects with parameter "poison").

These systems make END and certain creation choices (race, perks) matter for survival and exploration, not just combat. Full resolution (d100 under resistance vs potency/DC from effect magnitude) and Wuxing interactions are detailed in `attributes.md`. Add your final resistance values to the character sheet as part of derived stats. 

(The other 3 points in character creation — full derived stats formulas beyond the basics above, encumbrance rules, and light/vision systems — will be expanded after these three systems are complete, per your direction.)
| Carry weight | `25 + STR × 10` [weight units](../core/contract.md#weight) | — |
| Critical chance | `1% + LCK%` | — |
| Initiative | `PER` | — |

These are your resources: HP, Mana, Stamina, and AP, the same at a table and in real time (an
action spends AP at a table and AP × 5 stamina in real time). Luck also
adds **+floor(LCK/2)%** to every check at resolution time.

---

## 9. Spells & equipment

- **Spells.** If you tagged or raised a `<color>_magic` skill, you can learn spells of
  that color from [`spells/core.json`](../../ruleset/data/spells/core.json) (e.g.
  `fire_bolt`, `mend_wounds`). **All nine color schools are INT-seeded** — INT sets
  the mana pool and spell power, while WIL regenerates mana and resists magic. Casting
  uses d100 roll-under against the color skill; see [`magic.md`](./magic.md).
- **Equipment & wealth.** The reference baseline for a solid starting character is:
  - Starting wealth: **100 gp** (or roll 3d6×10 gp for variety).
  - Must acquire at least: one weapon (or rely on unarmed), basic armor if desired for the concept, and a simple kit (bedroll, 7 rations, waterskin, backpack, 10 units of rope, flint & steel, 10 torches or a lantern + oil).
  - Spend the rest on personal choices (extra weapons, tools, consumables, trade goods, or saved for later).
  This 100 gp + kit package is the recommended reference starting loadout. Full item lists and costs live in the equipment collections. GMs and consuming games may raise or lower the budget for desired power level or campaign tone.

---

## 10. Record your element

Your race's **`phase`** (`wood` / `fire` / `earth` / `metal` / `water`) is your
character's **foundation element**. It feeds the five-phase interaction cycles in
[`modules/wuxing/data/wuxing.json`](../../ruleset/modules/wuxing/data/wuxing.json): incoming phased
effects resolve against it via Generating / Overcoming / Weakening / Insulting (see
[`magic.md`](./magic.md) § Elemental interaction). It also determines phase synergy
when you later offer cores or elixirs during breakthroughs (see `advancement.md`).

Treat it as an affinity, not a flat resistance — the cycles compute each matchup.

---

## Creation choices that shape long-term advancement

Your starting build directly influences how strong and reliable your **breakthroughs** (see `advancement.md`) will be across 30 levels:

- **Race phase (foundation)**: Determines which cores/elixirs give you phase synergy bonuses (+15% generating) or penalties. A metal-phase dwarf naturally favors metal and earth essence for tanky resource or attribute breakthroughs.
- **INT**: Raises every future skill-point pool (`5 + INT × 2 + random(0…LCK)`) and seeds all magic. High INT at creation is the strongest lever on total ranks earned the "normal" way.
- **LCK**: Adds variance + average bonus to every skill-point pool and is the single biggest controllable factor in breakthrough success chance (`+ LCK × 2.5` in the reference formula). It also improves core drop rates while hunting.
- **Tag skills (the permanent 1:1)**: The three (or four for humans) skills you tag at creation stay at 1:1 efficiency forever. Choose them for the skills you actually want to push hard via both normal points and breakthrough skill bonuses (0–10 ranges, easier success weighting).
- **Creation perks**: Powerful but permanent tradeoffs. *Gifted* gives early power at the cost of −10% points every level. *Genius* gives an extra tag but starves your starting pool. Many players take zero or one.
- **Attribute spread**: While attributes rarely rise after creation (only high-grade breakthroughs can grant +1, and only once per level), a high END or INT at creation pays dividends in HP/mana growth and point income for decades.

A "deliberate cultivator" often prioritizes LCK and a clear phase identity at creation, accepts a slightly slower normal progression, and then waits for good cores rather than rushing every level.

## Worked example — "Borin", a dwarven shield-bearer (level 1)

1. **Race** — `common_dwarf` (baseline subrace, inherits the dwarf parent): phase
   **metal**, speed 25, medium; modifiers `{ end: +2, str: +1, agi: −1 }`; traits
   *Darkvision*, *Dwarven Resilience*, *Stoneworker*.
2. **Attributes** — start all at 4; distribute +10 as
   str +2, end +2, per +1, int +1, agi +1, lck +3; then apply racial mods. Final:
   **STR 7 · PER 5 · END 8 · INT 5 · WIL 4 · AGI 4 · CHA 4 · LCK 7**.
3. **Background** — `former_soldier`. Adds Block +12, Blades +10; starts with chain shirt, shield, longsword, mace, and +25 gp. This immediately makes Borin feel like a trained shield-bearer.
4. **Creation perks** — none.
5. **Tag skills** — `blunt`, `block`, `athletics`.
5. **Skills** — bases `5 + abil×2`: blunt 19, block 21, athletics 19. Apply background: block 21+12=**33**, blades (from background) base 19 +10 = **29**. Level-1 pool
   `5 + 5×2 + random(0…7)` → say a roll of 4 = **19 points**, all on tagged skills
   (1:1): blunt +8 → **27**, block +6 → **39**, athletics +5 → **24**.
6. **Perks** — none (not human).
7. **Derived** — HP `15 + 8×8 + 4` = **83**; Mana `5×8 + 2` = **42**;
   Stamina `10 + 8×5 + 2` = **52**; Action Points `2 + floor(4 / 3)` = **3** a turn, capped at 10; Carry `25 + 7×10` = **95**; Crit `1 + 7` = **8%**;
   Initiative **5**.
8. **Spells / gear** — no color skill tagged → no spells. Background already gave chain shirt + shield + longsword + mace. Starting wealth 100 + 25 = 125 gp. Adds basic kit (~20 gp) and a few extra rations or a backup dagger. Plenty left for sundries.
9. **Element** — **metal**: strong against Wood-phase foes (Metal overcomes Wood),
   soft against Fire (Fire melts Metal). **Advancement outlook**: High LCK (7) + solid END (8) + metal phase makes Borin excellent at farming metal/earth cores later. He will be very strong at resource (HP/Stamina) and attribute breakthroughs once he starts finding greater+ cores. His three tagged combat skills will benefit from both 1:1 point spending and the easiest success weighting on skill-target breakthroughs. The former_soldier background already gives him a strong combat foundation.

## Another quick example — "Lira", a human scout (level 1)

1. **Race** — human: phase **any** (player choice; here water), speed 30, medium; no ability modifiers; traits *Versatility* (+1 tag skill) and *Ambition* (one starting perk). Sex: female.
2. **Attributes** — start all at 4; distribute +10 as per +3, agi +3, lck +2, int +1, end +1. Final: **STR 4 · PER 7 · END 5 · INT 5 · WIL 4 · AGI 7 · CHA 4 · LCK 6**.
3. **Background** — `scout`. Adds Survival +12, Stealth +10, Bows +8; starts with shortbow, leather armor, dagger, and some rations. Perfect thematic fit for a human scout.
4. **Creation perks** — takes *Fast Shot* (ranged 20% faster, but no aimed shots), one of the two any character may take. (Chosen in step 4; recorded here for the sheet.)
5. **Tag skills** — `bows`, `stealth`, `survival`, `investigation` (the extra from Versatility).
6. **Skills** — bases: bows 19, stealth 19, survival 19, investigation 15. Apply background: bows 19+8=**27**, stealth 19+10=**29**, survival 19+12=**31**. Level-1 pool `5 + 5×2 + random(0…6)` → roll 3 = **18 points**.
   Spend on tagged (1:1): bows +3 → 30, stealth +3 → 32, survival +3 → 34, investigation +3 → 18. (She already has a very strong wilderness base from the background.)
7. **Perks** — via *Ambition*, one starting perk: *Ever Watchful* (`per ≥ 6`; she has PER 7). No level-up perk yet.
8. **Derived** — HP 15+5×8+4=59; Mana 5×8+2=42; Action Points pool (max 10, carry, typical start ~4); Carry 25+4×10=65; Crit 1+6=7%; Initiative 7.
9. **Spells / gear** — no magic tagged. Background already supplied shortbow + leather armor + dagger. Starting wealth 100 gp. Adds basic kit, 20–30 arrows, thieves' tools or a few potions, and keeps the rest for roleplay or future breakthroughs.
10. **Element** — **water** (player choice): good synergy with flow/adaptability themes. **Advancement outlook**: LCK 6 + chosen water phase positions Lira well for mana/recovery or magic-school breakthroughs later (water favors WIL/INT/Mana and magic skills). Her four tag skills (thanks to Versatility) give her unusually broad 1:1 efficiency. The *Fast Shot* tradeoff is permanent, so she will lean into burst ranged play rather than precision sniping. The scout background gives her an excellent head start on the exact skills (now including the split bows skill) she will want to push further with both normal points and future breakthroughs.

These examples show the 2:1 vs 1:1 spending, tag skill efficiency, the starting perk for humans (an ability-gated perk via Ambition), the recommended 100 gp + kit baseline, and how starting choices (especially backgrounds) set up both immediate competence and the long-term breakthrough system. You can (and should) play with the attribute spreads, background, creation perks, and gear choices to fit the concept and your intended cultivation path.

## Two characters from level 1 to 10

Borin (martial) and Sefa (caster) walked from creation to level 10. The record is
[`ruleset/data/examples/characters.json`](../../ruleset/data/examples/characters.json):
the point-buy, race, background, tag skills, and per level the luck roll, the perk taken,
the ranks bought, and any gear or spells gained. `ruleset/scripts/test_characters.py`
replays it and fails if a choice breaks a rule: a perk taken before its level, attribute,
skill, or prerequisite perk allows; a pool spent wrong (a tag skill costs 1 point a
rank, another 2, and the pool is spent whole); a skill over 100. It generates the
vectors in `ruleset/tests/vectors/characters.json` (each level's derived stats and
skill-point pool) and the two tables below, so neither can drift from the record. Run
`python ruleset/scripts/test_characters.py --write` after changing the record.

Level ups follow [progression.md](progression.md#full-level-up-procedure): add the level,
take the perk (its prerequisites read the skills as they stood), then spend the pool
`5 + INT × 2 + luck_roll`. Derived stats are the closed forms of
`ruleset/data/derived/core.json` plus the perks' modifiers, a ranked perk at value
times rank: HP `15 + END × 8 + 4 × level`, MP `INT × 8 + 2 × level`, AP
`2 + floor(AGI / 3)`, Carry `25 + STR × 10`, Initiative `PER`.

### Borin, common dwarf, former soldier

STR 7 · PER 5 · END 8 · INT 5 · WIL 4 · AGI 4 · CHA 4 · LCK 7 (assigned STR 6, END 6,
AGI 5, then the dwarf's +1 STR, +2 END, −1 AGI). Tag skills `blunt`, `block`,
`athletics`; `blades` comes from the background and is bought at 2 points a rank.

<!-- characters:borin -->
| Level | XP | Perk taken | Pool | `athletics` | `blunt` | `shields` | HP | MP | AP | Carry | Init |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 0 | — | 19 | 32 | 27 | 39 | 83 | 42 | 3 | 95 | 5 |
| 2 | 900 | `hardened_hide` | 17 | 35 | 37 | 43 | 102 | 44 | 3 | 95 | 5 |
| 3 | 2700 | `hardened_hide` (rank 2) | 21 | 45 | 48 | 43 | 121 | 46 | 3 | 95 | 5 |
| 4 | 5400 | `pack_mule` | 18 | 45 | 58 | 51 | 125 | 48 | 3 | 120 | 5 |
| 5 | 9000 | `fates_reprieve` | 20 | 55 | 58 | 61 | 129 | 50 | 3 | 120 | 5 |
| 6 | 13500 | `crushing_blow` | 16 | 55 | 58 | 61 | 133 | 52 | 3 | 120 | 5 |
| 7 | 18900 | `hardened_hide` (rank 3) | 22 | 55 | 70 | 71 | 152 | 54 | 3 | 120 | 5 |
| 8 | 25200 | `iron_stomach` | 18 | 73 | 70 | 71 | 156 | 56 | 3 | 120 | 5 |
| 9 | 32400 | `shield_wall` | 19 | 73 | 80 | 80 | 160 | 58 | 3 | 120 | 5 |
| 10 | 40500 | `scavenger` | 17 | 84 | 80 | 80 | 164 | 60 | 3 | 120 | 5 |

Gear by level 10: `light_crossbow`, `standard_shield`, `longsword`, `mace`, `chainmail`, `helmet`, `breastplate`, `warhammer`.
Spells by level 10: none.
<!-- /characters:borin -->

### Sefa, common elf, arcane apprentice

STR 4 · PER 5 · END 4 · INT 9 · WIL 7 · AGI 5 · CHA 4 · LCK 5 (assigned INT 8, END 5,
AGI 4, then the elf's +1 INT, +1 AGI, −1 END). Tag skills `red_magic`, `blue_magic`,
`lore`; `investigation` comes from the background and is bought at 2 points a rank.

<!-- characters:sefa -->
| Level | XP | Perk taken | Pool | `blue_magic` | `lore` | `red_magic` | HP | MP | AP | Carry | Init |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 0 | — | 26 | 31 | 43 | 43 | 51 | 74 | 3 | 65 | 5 |
| 2 | 900 | `arcane_reservoir` | 24 | 39 | 51 | 51 | 55 | 86 | 3 | 65 | 5 |
| 3 | 2700 | `scholar` | 27 | 48 | 60 | 60 | 59 | 88 | 3 | 65 | 5 |
| 4 | 5400 | `pyromancer` | 25 | 58 | 60 | 75 | 63 | 90 | 3 | 65 | 5 |
| 5 | 9000 | `arcane_reservoir` (rank 2) | 28 | 68 | 68 | 85 | 67 | 102 | 3 | 65 | 5 |
| 6 | 13500 | `mana_flow` | 23 | 80 | 79 | 85 | 71 | 104 | 3 | 65 | 5 |
| 7 | 18900 | `transmuter` | 26 | 80 | 90 | 100 | 75 | 106 | 3 | 65 | 5 |
| 8 | 25200 | `meditative` | 25 | 95 | 100 | 100 | 79 | 108 | 3 | 65 | 5 |
| 9 | 32400 | `unshaken` | 27 | 100 | 100 | 100 | 83 | 110 | 3 | 65 | 5 |
| 10 | 40500 | `arcane_reservoir` (rank 3) | 24 | 100 | 100 | 100 | 87 | 122 | 3 | 65 | 5 |

Gear by level 10: `quarterstaff`, `cloth_robe`, `cloak`.
Spells by level 10: `fire_bolt`, `ward`, `force_dart`, `fire_burst`.
<!-- /characters:sefa -->

---

## Data & schema map

| Step | Data | Schema |
| --- | --- | --- |
| Race | `data/races/core.json` | `race.schema.json` |
| Attributes | `data/abilities/core.json` | `ability.schema.json` |
| Background | `data/backgrounds/core.json` (new) | `background.schema.json` (new) |
| Skills / tags | `data/skills/core.json` | `skill.schema.json` |
| Perks (level-up / creation / racial) | `data/features/core.json` | `feature.schema.json` |
| Spells | `data/spells/core.json` | `spell.schema.json` |
| Equipment | `data/equipment/*.json` | `equipment.schema.json` |
| Element cycles & breakthrough affinities | `modules/wuxing/data/wuxing.json` | `wuxing.schema.json` |

## Open items

- **Level-1 skill pool.** Whether creation grants the first level's skill points (as
  assumed here) or starts at bare base ratings is a tunable per-game choice.
- **Starting loadout variety.** The 100 gp + basic kit is the recommended reference
  baseline. Backgrounds now supply many concrete starting packages; more "kit" style
  multi-item equipment entries (thieves' tools, healer's satchel, etc.) would still be
  valuable.
- **Point-buy spread.** The "start at 4, distribute 10, max 10" spread is the
  reference; alternatives (rolled, fixed arrays) are easy variants.
- **More creation support data.** Additional backgrounds, more creation perks (with
  interesting tradeoffs), and more low-level / ability-only perks reachable by
  ambitious humans at level 1 would make creation richer. More starter-viable spells
  for the nine colors would also help new magic users.
