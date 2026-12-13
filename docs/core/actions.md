# Actions

Author: SETA1609

Modified: 2026-12-10

One budget. Costs live in `ruleset/data/actions/core.json`. A turn spends AP. A real-time client spends stamina for the same actions, at a fixed rate. There is no bonus action and no reaction slot.

## Pool

```
pool  = 2 + floor(AGI / 3)
cap   = 10
carry = 2            at most 2 held AP carry into the next pool (held AP, below)
rest  = refill
floor = 1            the pool after its modifiers on ap is never under 1 nor over cap
start = max(pool - 1, 2), capped at pool    a fight's first turn (combat_start: less 1, minimum 2)
```

The size matches the derived `ap` function. A turn starts with at most `cap` AP, carried AP included.

**What changes the pool** (owner request, 2026-11-19, GD_S19_07; borrowed from Fallout's Action Boy and Bruiser, and Divinity's Glass Cannon and Haste). Before, only cost reducers existed: level never raised the pool, and AGI only at 3, 6, and 9. Modifiers on `ap` now do, in the derived `ap` and in the `actions` command's `pool` (the command reads them from its `modifiers`):

| Source | Kind | Emits | Trade |
| --- | --- | --- | --- |
| Battle Tempo | perk, level 12, once | `add ap 1` | none |
| Heavy Handed | creation perk | `multiply melee_damage 1.25`, `add ap -1` | the Bruiser's deal |
| Glass Frame | creation perk | `add ap 1`, `multiply hp 0.75` | the Glass Cannon's deal |
| Hasted | condition | `add ap 2` | from the `haste` effect |

- **Slowed** already makes every action cost 1 AP more (`action_cost`), so it gains no `ap` modifier: one penalty to AP, not two. [V 2026-11-23, `conditions/core.json`]
- **Floor and cap:** the pool after its modifiers is at least `pool.floor` (1) and at most `pool.cap` (10). [A]
 A short rest refills the pool. Fallout spends a small pool the same way.

**A fight starts on a partial pool** (owner request, 2026-11-19, GD_S19_06; borrowed from Divinity: Original Sin 2, which starts a fight on 4 of a maximum 6). Each actor's first turn of a fight has `pool - 1` AP, at least 2 and never more than the pool, and nothing carried from before the fight; an ambusher acting in a surprise round has the full pool, also with nothing carried. Before, the actor first in initiative also acted on a full pool and a bank. [A]

```
actions input   start: combat     the first turn of a fight: available = start, carried refused
                start: surprise   an ambusher's surprise round: available = pool, carried refused
```

- **The end of a fight** refills nothing: AP is per turn, and the next fight starts on the partial pool again. A short rest refills the pool, as before. [A]
- **Perks and surprise:** a perk that changes the start is a later issue; the encounter tracker's `encounter_start` step (`BE_S08_07`) reads this rule for each actor. [A]

## Held AP

AP left unspent at the end of your turn is **held** until your next turn (GD_S19_05). Fallout turns unspent AP into armor class, and Fallout Tactics into overwatch; here one rule does both:

```
held       = available − cost              available = min(pool + carried, cap)
guard      = (held − held_spent) × guard_per_ap      guard_per_ap = 5, on evasion
carry      = min(held − held_spent, carry)           carry = 2
next pool  = min(pool + carry, cap)
```

- **Guard.** While held, each AP gives +5 on `evasion`. A careful turn guards you; dodge (3 AP, double evasion) stays the stronger, deliberate choice.
- **Spend it.** Held AP may pay overwatch, the Trigger Watch maneuver (`GD_S17_06_ranged-maneuvers`). The guard drops by what you spend: 4 held, 3 spent, +5 guard and 1 to carry. An opportunity attack is a reaction and costs no AP ([combat.md](combat.md#opportunity-attacks)).
- **Carry.** At the start of your next turn at most 2 of what is still held join the new pool; the rest is gone. Two quiet turns no longer bank two casts. Divinity: Original Sin 2 keeps the maximum near what a turn recovers (recover 4, maximum 6); a pool of 4 here peaks at 6.

The `actions` command takes `carried` (at most `carry`) and `held_spent` (at most what is held) and returns `available`, `held`, `guard`, `carry`, and `next_pool`. [V 2026-11-21, `actions` vectors for pools 3, 4, and 5 in Python and Go]

Attacks per turn over six turns, attacking whenever the AP allows and holding the rest (`ap` from `attack_sequences/core.json`):

| Loadout | Attack AP | Pool 3 | Pool 4 |
| --- | --- | --- | --- |
| Both hands empty | 2 | 1 2 1 2 1 2 | 2 2 2 2 2 2 |
| One light weapon | 2 | 1 2 1 2 1 2 | 2 2 2 2 2 2 |
| One one-handed weapon | 3 | 1 1 1 1 1 1 | 1 1 2 1 1 2 |
| One weapon in both hands | 3 | 1 1 1 1 1 1 | 1 1 2 1 1 2 |
| Two light weapons | 3 | 1 1 1 1 1 1 | 1 1 2 1 1 2 |
| A one-handed weapon and a light off-hand weapon | 4 | 0 1 1 0 1 1 | 1 1 1 1 1 1 |
| Two one-handed weapons | 5 | 0 1 0 1 0 1 | 0 1 1 0 1 1 |

Every loadout attacks at least every second turn at pool 3, so no row needs a lower `ap`; two one-handed weapons at pool 3 is the slowest and lives on the carry. [V 2026-11-21, computed from `attack_sequences/core.json`] The numbers 5 and 2 are [A] until a playtest.

## Costs

```
attack 3, by loadout (2 to 5)
jab 2, by loadout (2 or 3, the off hand alone)
full_attack every AP left, at least attack + 1, by loadout
circle_cut every AP left, at least attack + 1 (Circle Cut perk, two-handed weapon)
cast 2 to 4, by the spell's level (cast AP by level, below)
move 1
disengage 1
dodge 3
item 2
block 2, reserved, refund if unused
command 2, an order to summons (commanding.md)
aimed +2 on the attack cost
draw 1, sheathe 1, drop 0, swap 1 (changing the loadout)
reload 2, one round into a loading weapon (combat.md#ammunition); +1 with the other hand full, and inside a full attack from its budget (combat.md#ranged-loadouts)
```

The attack, the jab, the full attack, and the circle cut cost what the loadout's row of `ruleset/data/attack_sequences/core.json` says (`by_loadout`); the `cost` in `actions/core.json` is the cost with one one-handed weapon, for a caller that knows no loadout. The full attack and the circle cut spend every AP left (`spends_all`). The strikes each makes are in [combat.md](combat.md#attacks-by-loadout) (GD_S05_01).

A perk changes a cost with `add` on the action's key: the Sidestep perk emits `add dodge -1`, and the cost is the row's cost after the actor's modifiers on that key, stacked by [modifier.md](modifier.md), never below 0. [V 2026-11-06]

A cast costs AP by the spell's level and also spends its mana ([cast AP by level](#cast-ap-by-level)). A perk that wants a cheaper cast emits `add` on `cast`. It does not edit the spell.

Dodge and block are stances, declared on your turn and in force until your next ([combat.md](combat.md#reading-the-steps)). A fighting stance a perk unlocks is another thing, a way of holding the weapons: it costs nothing at the start of your turn, 1 AP later in it, and stands together with dodge or block ([combat.md](combat.md#fighting-stances)). Dodge spends 3 and doubles your evasion rate. Block is a hold on this pool, not a reaction slot: declare it, spend 2, and the unused 2 comes back if nobody swings; while it holds, a block band of half your `shields` skill stops physical hits. Aimed is not a second attack. It adds 2 to the attack cost.

Dash is not an action. Double move is spending 1 AP twice.

## How far a move goes

```
squares per move = floor(speed / speed_divisor)      speed_divisor = 2 (move row)
```

A race's `speed` is not a distance per round any more; it says how far each `move` goes. At today's speeds of 5 to 7, one move covers 2 or 3 squares, and a pool of 4 spent on moving covers 8 to 12, close to Fallout's 7 to 10 hexes for the same budget. The divisor is the `speed_divisor` on the `move` row of `actions/core.json`, so a module changes it without code. Divinity: Original Sin 1 and 2 price movement the same way: an AP buys a distance that grows with speed. It differs here in that speed comes from the race, not from an attribute. [V 2026-11-21, `actions` vectors]

What raises the price of a move changes its AP, never its squares. Encumbrance and armor emit `add move +1` ([combat.md §8](../modules/combat.md#8-encumbrance-and-armor-action-costs)); difficult terrain doubles the cost ([combat.md §5](../modules/combat.md#5-cover-flanking-terrain-prone)). An encumbered human (speed 6) pays 2 AP for each move and still covers 3 squares. [V 2026-11-21, `actions` vectors]

The `actions` command takes `speed` and returns `squares`, the squares its moves cover; without a speed it returns no `squares`. A real-time client moves at `floor(speed / 2)` squares per `seconds_per_turn / pool` seconds, so a pool of 4 walks a human 3 squares every 1.25 seconds. [A]

## Changing the loadout

Since the loadout decides what an attack costs and strikes ([combat.md](combat.md#attacks-by-loadout)) and a loadout change ends a stance that no longer fits ([combat.md](combat.md#fighting-stances)), changing it is a priced choice. The four rows carry `changes_loadout`:

```
draw     1   one weapon or a shield into an empty hand
sheathe  1   one put away
drop     0   one let fall; it stays on the ground
swap     1   to the other of two loadouts set up before the fight, a primary and a secondary
```

Fallout Tactics charges 2 AP to swap and the Divinity board game 1 AP to equip; at a pool of 4 the cheaper price keeps a swap and an attack in one turn. [A] The Drilled Hands perk (AGI 5, ungated) emits `add swap -1`, so a swap costs 0; a draw is unchanged. [V 2026-11-21, `actions` vectors]

A `stance` loadout event names the action that paid for it in `by`; the step costs that action's AP after the held perks' modifiers on it, and `by` must be a row with `changes_loadout`. Without `by` the change is free, as when an effect disarms the actor. A paid swap to sword and shield costs 1 AP and ends Fencer's Measure. [V 2026-11-21, `stance` vectors] Reloading is not a loadout change: it is the `reload` action, 2 AP, which loads one round into a `loading` weapon; Fast Reload emits `add reload -1`, as Sidestep does on `dodge` ([combat.md](combat.md#ammunition)).

## Cast AP by level

```
level 1 to 5     2 AP
level 6 to 20    3 AP
level 21 to 30   4 AP          never below 1, after the caster's modifiers on cast
```

With every cast at 3 AP and a pool of 3 to 5, a minor buff took the whole turn, so at a table a caster cast only damage (GD_S19_08). Divinity: Original Sin 2 gives each skill its own AP; here the spell's `level` picks the band, so no spell row carries an AP of its own. The bands are `cast_ap` in `ruleset/data/casting/core.json`; the `cast` row in `actions/core.json` keeps 3 for a caller that knows no spell (`by_spell_level`). The `casting` command returns `ap` and `stamina` (AP times `stamina_per_ap`), so real time keeps the same proportion. [V 2026-11-21, `casting` vectors in Python and Go]

Fire Bolt (level 1) costs 2 AP, Cleanse (10) costs 3, and Meteor (24) costs 4. Quick Caster still emits `add cast -1`: Meteor 3, Cleanse 2, and Fire Bolt 1, since a cast never costs 0 (`minimum` 1). Mana still pays for the spell. The issue's alternative, a perk that cuts AP only up to a mana cost, was not taken: the level already says how big a spell is. [A]

## Maneuvers

A maneuver is a way of performing an action, today always an attack, for more or fewer AP. It
is a row of `ruleset/data/maneuvers/core.json` (`core:maneuver/<key>`), and the fighter's
counterpart of a spell: it draws its effects from the shared pool (`appliedEffect`), but costs
AP or stamina rather than mana (M3-24).

```
ap        = max(cost of `modifies` + the maneuver's ap, 1)      real time: ap × stamina_per_ap
attack    = the maneuver's attack, an add on the attack target, as a called shot's
damage    = floor(damage × damage_multiplier), after the called shot's multiplier
effects   = listed on a hit that is not evaded, for the caller to apply, as a called shot's riders
events    = listed with the effects (disarm), for the caller to apply
save      = with a save_bonus: on a hit, a maneuver attempt the defender saves against
            (#the-maneuver-attempt); the effects and events land only on a failed save
needs     = one of its ranges (any when it lists none), and a weapon with one of its
            weapon_properties (any weapon when it lists none)
```

| Maneuver | AP | Attack | Damage | Needs | On a hit | Unlocked by |
| --- | --- | --- | --- | --- | --- | --- |
| Heavy Swing | 4 (attack + 1) | −10 | ×1.5 | melee | staggered (4 s) | Wind-Up (STR 5) |
| Quick Strike | 2 (attack − 1) | 0 | ×0.5 | melee, a light weapon | — | Snap Cut (AGI 5) |
| Trip | 3 (attack) | −10 | ×0.5 | melee | knockdown (5 s, prone) on a failed save | Low Sweep (AGI 5, a melee skill 30) |
| Disarm | 3 (attack) | −15 | ×0.5 | melee | the `disarm` event (drops its weapon) on a failed save | Bind and Wrench (STR 5, a melee skill 30) |
| Tripping Shot | 3 (attack) | −10 | ×0.5 | ranged | knockdown (5 s, prone) on a failed save | Low Aim (PER 5, a ranged skill 30) |
| Disarming Shot | 3 (attack) | −15 | ×0.5 | ranged | the `disarm` event on a failed save | Knuckle Shot (PER 5, a ranged skill 30) |

- **AP follows the attack.** The totals are for an attack with one one-handed weapon, 3 AP. The
  maneuver stores only its difference (`ap`), so its AP moves with the loadout's attack AP: a
  Heavy Swing with two one-handed weapons is 5 + 1, a Quick Strike with one light weapon 2 - 1
  (the `combat` input's `loadout`, GD_S05_01).
- **Mana.** A maneuver may name a small `mana` cost, for one with a touch of magic; the two
  starting rows cost none. [A]
- **Effects** must declare the `maneuver` channel, which `validate.py` checks
  (`CHANNEL_REQUIREMENTS`), as it checks `ingredient` and `enchantment`.
- **Every maneuver needs a perk** (owner 2026-11-18). A character may attempt a maneuver only
  while holding a perk that lists it in `unlocks`; nobody knows one untrained. `validate.py`
  fails on a maneuver no perk unlocks. An unlock perk gives nothing else; a perk's skill
  bonus must cover two skills or be at least +10 (M5-78). The passive damage perk (`full_weight`,
  once `power_attack`) stays a passive bonus and does not unlock Heavy Swing. [A]
- **Monsters** list `maneuvers` on their row or template, and need no perk for them, so a troll
  swings hard with the same row a fighter uses ([monsters.md](../modules/monsters.md#maneuvers)).
  A monster may also hold the unlock and rider perks in its `perks`, as a player does: its
  maneuvers are the ones it lists plus the ones its perks unlock (`monster_sheet` reports both,
  GD_S05_04).
- **Trip and disarm** (GD_S05_04) trade half the damage and a harder roll for a control effect,
  in a melee line and a ranged line. Disarm is the same `disarm` event as the arms called shot
  (`combat/situations.json`). The attack resolves as a normal attack first; a hit then makes the
  [maneuver attempt](#the-maneuver-attempt).

## Ranged maneuvers

Owner request, 2026-11-18 (GD_S17_06): sniping, multishot, suppressing fire, and holding fire, each a
maneuver with its unlock perk. Names are our own (M5-67).

| Maneuver | Command | AP | Attack | Damage | Rounds | Needs | Unlocked by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Split Nock | `attack_sequence` | attack + 1 | −20, two strikes | as the weapon | 2 | a bow | Two on the String (Lv6, AGI 6, Bows 40) |
| Held Breath | `combat` | aimed + 1 (6) | +20, crit window +5 | ×1.5 | 1 | `range_normal` 16 or more, no move this turn | Still Hunter (Lv10, PER 7, Bows, Crossbows, or Guns 50) |
| Pinning Shot | `combat` | attack | −10 | as the weapon | 1 | ranged | Heads Down, tier 1 (Lv8, a ranged skill 40) |
| Pinning Fire | `overwatch` | all left, at least attack + 1 | strikes −10; foes in the zone −20 | as the weapon | 3 | no `loading`, or two hand guns | Heads Down, tier 2 (Lv14) |
| Trigger Watch | `overwatch` | attack, from held AP | −10 | as the weapon | 1 | ranged | Watchful Aim (Lv6, PER 6, a ranged skill 40) |
| Arrow Storm | `attack_sequence` | all left, at least attack + 2 | −20 each, 5 strikes | as the weapon | 5 | a `heavy` bow, long range | Arrow Storm perk (Lv12, Bows 60, Full Draw) |

```
unlock        with attacker.perks or attacker.maneuvers given, the maneuver must be one the perks
              unlock or the list names; a monster passes its sheet's maneuvers [A]
unlocks_at_rank  a perk's map of a maneuver to the rank that unlocks it (Heads Down: Pinning Fire
              at 2); read where ranks are known (overwatch, the monster sheet)
strikes       a maneuver of more than one strike goes through attack_sequence (Split Nock)
rounds        each maneuver states the rounds a use spends, so the ammunition count stays exact
crit_window   added to the attacker's crit window (resolution's crit_window modifier)
still         refused when the attacker moved this turn (combat's moved)
range_normal_min  the weapon's range_normal (combat's attacker.range_normal) is at least this
zone          Pinning Fire's radius 2: a foe in it attacks at −20 (for the caller); the first time
              each foe moves inside it or into it, it takes one strike at −10, while rounds last
hold          Trigger Watch reserves the attack's AP from held AP; the first foe that moves or
              attacks in range draws the shot at −10, and the AP comes back when none does
```

- **Arrow Storm** (GD_S17_07) is the longbow's artillery: all remaining AP, at least attack + 2, and 5 arrows on a
  radius-2 zone at long range. Each creature in the zone takes one strike at −20; the strikes are
  spread over the creatures in it, and a strike with no creature left goes to the first again. Split Nock is the
  shortbow's answer. [A]
- **A moved heavy bow** (GD_S17_07): a ranged attack with a `heavy` weapon, made after a move in the same turn
  (combat's `moved`), takes `moved_heavy_attack` (−10, `combat/pipeline.json`). The longbow stands and hits hard; the
  shortbow moves. [A]

- **Pinning Shot's rider** is the new `pinned` effect: the target loses 2 AP on its next turn and cannot
  disengage. The caller applies it, as every maneuver's effects. [A]
- **Overwatch** is `overwatch`'s job: it takes the maneuver, the shooter, the held AP or the AP left,
  the foes, and the events the table saw (`move` or `attack`, in range or in the zone), and returns
  each shot and what was spent. It is no opportunity attack and spends no reaction
  ([combat.md](combat.md#opportunity-attacks)). [A]
- **Monsters** may list these rows with no perk (a bandit crossbowman with Pinning Shot), as for melee
  maneuvers; they pass them as `attacker.maneuvers`.

## The maneuver attempt

A trip or disarm is a normal attack, then a maneuver attempt the defender saves against
(GD_S05_04). A maneuver with `save_bonus`, or a [rider](#rider-perks), makes one on a hit that is
not evaded; a miss, an evade, or a block makes none.

```
attribute = the weapon's attribute, the attack's damage.ability (AGI for a blade, STR for a
            mace, PER for a bow); an attempt without one is an error
DC        = attribute × maneuver_save_multiplier (10, combat/pipeline.json)
            + the maneuver's save_bonus (20 for trip and disarm; a rider adds none)
target    = max(100 − DC, 0): the defender's d100 save; the caller rolls it
```

- **The result** reports `save` as `{attribute, dc, target}` with the `effects` and `events`. The
  caller rolls the save and applies them only when it fails. The kernel does not roll it, as it
  does not roll the attack. [A]
- **The attacker's attribute + mods.** The attributes the caller passes are the attacker's
  modified ones, so a buff to AGI raises a blade's DC. The maneuver's `save_bonus` is what its
  −10 or −15 on the attack and its half damage buy: a dedicated maneuver lands more often than a
  rider. No perk or situation modifies the DC or the save yet. [A]
- **It replaces the clear margin.** The first draft let a rider ride only on a hit that cleared
  the bands by 20. A save does that job better: every hit makes the attempt, and the attacker's
  attribute against the defender's save decides it, so the margin rule is gone. [A]
- **Heavy Swing and Quick Strike** have no `save_bonus`: their effects land on any hit, as before.

## Rider perks

A rider perk puts a maneuver's attempt on the holder's plain attacks (GD_S05_04). It names the
maneuver in `rider` and needs the maneuver's unlock perk. Each range has a trip line and a disarm
line, and the two lines of a range exclude each other: with the trip line you cannot take the
disarm line, and the other way round ([progression.md](progression.md#excluded-perks)). The melee
lines do not exclude the ranged ones. [A]

| Line | Unlock perk | Rider perk | Rides | Excludes |
| --- | --- | --- | --- | --- |
| Melee trip | Low Sweep (AGI 5, a melee skill 30) | Hooking Blows (level 8, AGI 6) | Trip | the melee disarm line |
| Melee disarm | Bind and Wrench (STR 5, a melee skill 30) | Wrenching Blows (level 8, STR 6) | Disarm | the melee trip line |
| Ranged trip | Low Aim (PER 5, a ranged skill 30) | Hamstring Shots (level 8, PER 6) | Tripping Shot | the ranged disarm line |
| Ranged disarm | Knuckle Shot (PER 5, a ranged skill 30) | Stripping Shots (level 8, PER 6) | Disarming Shot | the ranged trip line |

- **A plain attack only.** The `combat` input's `attacker.perks` names the held perks. With no
  `maneuver`, a held rider whose maneuver fits the attack rides: the attack keeps its own AP,
  attack, and damage, and a hit makes the attempt with no save bonus. The result reports `rider`
  and, on a hit, `save`, `effects`, and `events`. An attack performed as a maneuver uses only
  that maneuver. A melee rider stays off a ranged shot, and a ranged rider off a melee blow.A Boss Strike shield bash carries no rider: a shield has no weapon attribute for the attempt (GD_S05_03). [A]
- **Two riders that fit one attack are an error.** The exclusions keep it from happening to a
  built actor; `combat` still fails on it, and `monster_sheet` and `validate.py` fail a monster
  or template that holds two perks that exclude each other.
- **Names** are our own, not feat names from other games (CONTRIBUTING.md).

## One rule set, two clocks

There is one set of rules. A table counts turns and AP; a real-time client counts seconds and
stamina. Each action keeps one cost, and the two convert by fixed rates in `actions/core.json`:

```
turns            = ceil(duration / seconds_per_turn)      seconds_per_turn = 5
real-time cost   = AP cost × stamina_per_ap               stamina_per_ap   = 5
AP at a table    = stamina restored / stamina_per_ap, rounded down
```

- **Mana pays for magic in both.** A spell costs its mana and the `cast` AP at a table, its mana
  and the `cast` stamina in real time. An aura is magic, so it costs mana. No spell costs stamina.
- **Physical actions.** At a table an attack spends 3 AP; in real time it spends 15 stamina. A
  real-time client may also show the cost as a cooldown in the same proportion.
- **Durations.** An effect's `duration` is seconds. At a table it lasts
  `ceil(duration / seconds_per_turn)` turns, and a modifier's `turns` and an effect's seconds use
  the same conversion. A tick covers the seconds that remain, so a 12-second regeneration gives
  the same total over 3 turns as over 12 seconds ([modifier.md](modifier.md#effects-over-time)).
- **Restoring stamina at a table.** An effect that restores stamina restores AP instead:
  stamina divided by `stamina_per_ap`, rounded down, with the remainder kept toward the next AP.
  That AP arrives at the start of the actor's next turn, never the current one, and the pool
  stays capped at its `cap` of 10. Without the delay a Stamina Potion (30 stamina is 6 AP, for
  an `item` costing 2) or Vigor (20 stamina is 4 AP, for a `cast` costing 3) would pay for
  itself and the turn would never end. There is no separate one-item-per-turn cap: the delay
  removes the loop, and toxicity (M2-09) limits drinking again.
- **Food** is never eaten in combat (M2-07), so at a table it fills the carried pool before a
  fight.

[A] for `stamina_per_ap` 5. [V 2026-11-12, `actions` and `consume` vectors]

## The action menu

What an actor can do on its turn, and what each costs, as one list (GD_S08_14). The kernel
function `action_menu` reads the actor (attributes, perks, known spells, flags from conditions),
its loadout, the AP left, the current stamina and mana, the active summons, and whether the turn
has just started; it lists every action the actor holds. It decides nothing: picking an entry
is the caller's next command (`attack_sequence`, `combat`, `casting`, `stance`, ...).

```
input   actor     { attributes, perks: [ref], spells: [ref], flags: [key] }
        loadout   { main, off, optional main_skill, off_skill, weapon_properties }
        ap        AP left this turn
        stamina   optional; mana optional
        summons   active summons, a count (default 0)
        turn_start true at the start of the actor's own turn (a stance is free then)
        modifiers optional, on top of the perks' own
output  entries   [{ key, kind, ap, stamina, mana?, attack?, available, why? }]
        end_turn  { held, guard }   the AP held and the guard if the turn ends now
```

What it lists, by `kind`:

| Kind | Entries | AP |
| --- | --- | --- |
| `action` | every row of `actions/core.json` except the loadout attacks, `cast`, and `command`; `aimed` is the attack's AP plus its own | the row's `cost` |
| `attack` | `attack`, `jab`, `full_attack`, and `circle_cut` | the loadout's row of `attack_sequences/core.json`: `ap`, the jab's `ap`, and `ap + min_extra_ap` for the full attack and the circle cut (the least they spend; they spend every AP left) |
| `maneuver` | each maneuver a held perk unlocks, with its `attack` penalty | `maneuver_cost` with the loadout |
| `stance` | each fighting stance a held perk unlocks | `turn_start_ap` (0) at the start of the turn, `mid_turn_ap` (1) later |
| `spell` | each known spell, with its `mana` (the spell's cost from its effects) | the cast AP band of its level (`casting/core.json`), after the modifiers on `cast`, at least `minimum` |
| `order` | `command`, when a held perk carries a `command` block | the `command` row's cost |

- **A perk changes a cost** with `add` on the entry's key, as in `actions`, never below 0:
  Sidestep shows dodge at 2. A spell takes the modifiers on `cast`, a maneuver none of its own.
- **Stamina** is the AP times `stamina_per_ap`, the real-time cost of the same entry.
- **Not unlocked means not listed** [A]: `circle_cut` needs a perk that grants
  `can_circle_cut`, a maneuver or a stance a perk that unlocks it, `command` a perk with a
  `command` block. The menu is the character's own. Whether locked entries should show, with
  the perk that unlocks them, is open.
- **Why not.** An entry the actor holds but cannot take now has `available: false` and a
  `why`, the first that applies, in this order:

  | `why` | When |
  | --- | --- |
  | `loadout` | the hands do not fit: a jab with no off-hand weapon (the row has no `jab`), a circle cut without a `circle_cut.main` weapon, a block without a shield or buckler in the off hand, a stance its `stance_misfit` refuses, a maneuver whose `ranges` miss the loadout's range (ranged when the main hand is in `ranged_hands`) or whose `weapon_properties` the loadout's do not meet |
  | `condition` | `stand_up` without the `prone` flag |
  | `no_summon` | `command` with no summon out |
  | `ap` | the AP left is under the entry's AP |
  | `mana` | a spell whose mana is more than the mana given |
  | `stamina` | the stamina given is under the entry's stamina |

  An available entry has no `why`.
- **Order:** by `kind` in the table's order, then the order of `actions/core.json`, then by
  key [A].
- **Ending the turn:** `end_turn.held` is the AP left and `end_turn.guard` is
  `held × guard_per_ap` ([held AP](#held-ap)), so the player sees what passing buys.
- A loadout no row of `attack_sequences/core.json` covers, or a perk or spell that is not
  defined, is an error.

The Python reference is `run_action_menu` in `kernel_reference.py`; the vectors are in
`ruleset/tests/vectors/action_menu.json`. The `action_menu` command (BE_S08_15,
`backend/internal/actionmenu`) runs the same vectors in Go through every transport: the agent
CLI (`riftweave action_menu`), HTTP, WebAssembly, and its MCP tool. [V 2026-12-11]
