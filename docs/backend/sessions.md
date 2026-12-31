# Sessions

Modified: 2026-12-31

A session is one run of the game as [docs/core/state.md](../core/state.md) defines it: a starting actor and a log of commands, with the current snapshot beside them. The `session` command holds no rule. It fills a step's input from the actor, calls the same core command as any other caller, and writes the result back.

```
Session
  ruleset   { modules }      the modules the run started on
  start     a stored actor
  log[]     { command, input, as? }
  actor     the current stored actor
  dev?      true once a dev operation ran ([dev-mode.md](dev-mode.md))
  party?[]  { character, start, actor }   the characters the GM loaded (below)
  bestiary? { knowledge[] }               what the players know of each monster (below)
  encounter? { round, order[], turn, acted[], surprise[] }   the fight the GM runs (below)
```

| `operation` | Input | Result |
| --- | --- | --- |
| `start` | `start` (a stored actor) | a new `session` |
| `step` | `session`, `step` (`command`, `input`, optional `as`) | the new `session`, and the command's `result` |
| `replay` | `session` | the `session` rebuilt from `start` and `log`, and `matches`: whether it equals the saved `actor` |
| `log` | `session`, optional `log_filter` (`actor`, `kind`, `last`) | the `session` as given, and `entries`: the [game log](#the-game-log) |

The log holds a step's input as it was given, so a replay fills it the same way. A step that fails leaves the session as it was and adds nothing to the log. A session serializes to JSON, so it can be saved and replayed. [V 2026-11-11, `go test ./core`]

## The game log

Owner request (BE_S30_01): every roll and step as a line a person reads, as D&D Beyond's game log
shows the table each roll. The log stores each step's input, not its result, so `session log`
replays the session from its start, as `replay` does, and reads each step and its result as one
entry (`common.json#/definitions/log_entry`). It adds no state and changes nothing.

| Step | `kind` | `actor` | `roll` | `target` | `outcome` | `values` |
| --- | --- | --- | --- | --- | --- | --- |
| `combat` | `attack` | `actor`, or `opponent` with `as: defender` | `attacker.roll` | the result's | the result's (`hit`, `miss`, ...) | `damage`, `hp`, `crit` |
| `resolution` | `check` | `actor` | `roll` | the result's | `success` or `failure` | `skill`, and `margin` on a success |
| `casting` | `cast` | `actor` | `roll` | the check's | the result's (`cast`, `failed`, ...) | `spell`, `mana` (left) |
| `encounter` `start` | `turn` | `gm` | | | `start` | `round`, `current` |
| `encounter` `turn_end` | `turn` | the combatant whose turn ended | | | `end` | `round`, `current` |
| any other | `step` | `actor` | | | | none |

- **Words:** an entry's `message` is a locale key, `log.<kind>.<outcome>` or `log.step`, and its
  `values` fill the sentence. The words are the locale catalogs'; until the Go core reads them
  (BE_S11_05), the web app's panel (FE_S30_02) words them. [A]
- **Filters** (`log_filter`): `actor` and `kind` keep the entries that match; `last` keeps the last
  n after them. A kind that is not one of the five is bad input.
- **Every transport** answers the same, since each calls the core's `session` command; rooms
  (S45) carry the same entries to the table. [V 2026-12-10, `go test ./...` with
  `ruleset/tests/session_log.json`]

## The party

A GM's session may hold a **party**: the characters the GM loaded beside the session's own
actor and the GM's monsters (BE_S07_03, [files.md](files.md#the-hand-off)). Each member is the
character file's sync fields as loaded (`character`, with the `revision` it was loaded at, so a
replay knows which version it started from), its stored actor as loaded (`start`), and its
stored actor now (`actor`). `riftweave characters party add` loads one from the character list
and `party export` writes them back out, one file per player, a revision higher when `actor`
differs from `start`. The export also records itself in the session: each member's `character`
becomes the exported sync fields and `start` the exported actor, so a second export counts on
from the first instead of sending the same revision with other content.

The session carries the party through `start`, `step`, and `replay` unchanged and holds no rule
for it: no step reads or writes a member yet. The encounter tracker
(`BE_S08_07_encounter-tracker-cli`) will change members through steps. [A] [V 2026-11-20, a
`step` keeps the party, `characters_test.go`]

## Campaign state

Some steps change the campaign beside the actor. The session keeps that state and fills it into
the step, so the log holds the step as it was given and a replay rebuilds the state from it.
Each such command is one entry in `sessionStateAdapters` in `backend/core/session.go`.

| Command | Filled from the session | Written back |
| --- | --- | --- |
| `bestiary` | `knowledge`, from `bestiary.knowledge` | a `reveal`'s `knowledge` into `bestiary.knowledge`; a `view` writes nothing |
| `encounter` | `encounter`, from `encounter`, for `turn_end` | the result's `encounter` into `encounter` |

A replay's `matches` still compares the actor only; the rebuilt state replaces the saved one.
[A] [V 2026-11-23, `TestARevealStepKeepsTheMarksAndReplays`, BE_S08_05, [bestiary.md](bestiary.md)]

## Encounters

Owner request, 2026-11-16 (BE_S08_07): the GM runs a fight on one device with no connection, in
the web app or through the MCP tools. The `encounter` command holds the initiative list and whose
turn it is; as a session step it keeps the encounter in the session, so the fight replays and
exports with it. Damage, AP, and conditions stay the existing steps (`combat`, `actions`,
`conditions`) on each actor. No grid offline: positions are what the table says. [A]

```
encounter input    operation   start | turn_end
  start            combatants[]  { id, initiative, agi, lck, rolls?[], surprise? }
                                 initiative is the derived value, no roll (derived.md); agi and lck
                                 after modifiers; rolls the d100 roll-off, made when the encounter
                                 starts and kept in the step; surprise an ambusher
  turn_end         encounter     the state; a session step fills it from the session
result             encounter     { round, order[], turn, acted[], surprise[] }
                   current       { id, start? }   whose turn it is; start: surprise in the surprise
                                 round, combat on an actor's first turn of the fight, else absent
                   next          the id after the current one
refused            an id twice; a tie the rolls do not break
```

- **Order:** highest initiative first; a tie breaks by [derived.md](../core/derived.md#initiative-ties).
  Each actor's `rolls` are its roll-off, compared first to first, then second to second for a
  tie on the roll, lowest first. [A]
- **The surprise round:** with any ambusher, the fight opens on round 0, in which only the
  ambushers act, in initiative order, each on `start: surprise`. Round 1 is everyone's. [A]
- **The first turn:** an actor's first turn of round 1 or later that it has not acted in reads
  `start: combat`: the caller passes it to `actions` for the partial pool
  ([actions.md](../core/actions.md#pool)). An ambusher that acted in the surprise round has a
  normal turn in round 1. [A]
- **A turn ends** with `turn_end`: the current actor joins `acted`, the turn moves on, and after the
  last actor the round goes up by one and the order starts again.
- **The web app's tracker** (GM tools, Encounter tracker; FE_S08_08) adds saved characters,
  monsters by key, and anyone at the table, makes the roll-off when the fight starts (rolling
  again for everyone while a tie stands), and with a game in play runs `start` and `turn_end` as
  steps of its session. The terminal app has no tracker. [V 2026-11-27, `app.spec.ts` and
  `e2e/encounter.spec.ts` against the Go command, over both transports]

## The arena

Owner request, 2026-12-11 (BE_S08_32): a place to playtest a fight one turn at a time, outside a
campaign, with every turn's AP written down. The `arena` command is a fight over three commands
that already exist: `encounter` (who is on turn), `action_menu` (what the actor may take and what
it costs), and `attack_sequence` (what an attack does). It adds no rule. As a session step it is
state beside the encounter (`session.arena`), so a fight saves and replays from its log.

| `operation` | Input | What it does |
| --- | --- | --- |
| `start` | `seed`, `combatants` | Orders the fighters with `encounter`, opens the first turn at that fighter's pool, and plays every `auto` turn up to the first `manual` one. |
| `act` | `arena`, `entry` | Takes one menu entry of the actor on turn: refused unless the menu lists it and it is available (the refusal gives `why`); then spends its AP. |
| `turn_end` | `arena`, optional `pass` | Closes the turn in the ledger, opens the next living fighter's, and plays `auto` turns. |

- **A fighter** (`common.json#/definitions/arena_combatant`) brings what the three commands read:
  its `side` (`party` or `foes`), `control` (`manual` by default, or `auto`), its initiative, AGI
  and LCK, the `ap` pool a turn starts with, `hp`, the action menu's `menu` input (without `ap`),
  the `attacker` and `damage` of `attack_sequence`, a `dice` expression (`1d6`), and the `defender`
  numbers a foe's strike reads. Building them from who a fighter is, not by hand, is
  [below](#building-the-fighters).
### Building the fighters

Owner request, 2026-12-16 (GD_S08_41): `arena start` will also take the two sides as who they are,
and build each `arena_combatant` from commands and tables that already exist. The builder adds no
number; every field below names where it comes from. `combatants` as given keeps working.
[A: the builder is BE_S08_36 for foes and BE_S08_42 for the party]

**The entries.**

| Side | Entry | Meaning |
| --- | --- | --- |
| `party` | `{ actor, weapon?, off?, control? }` | `actor` a stored actor; `weapon` a `core:weapon/<key>` ref for the main hand (none: unarmed, `empty`); `off` an `offHand` word, default `empty`, and always `two_handed` with a two-handed weapon; `control` as a fighter's |
| `foes` | `{ monster, count?, control? }` | `monster` a `core:monster/<key>`; `count` how many, default 1 |

**The numbers.** One row per field of the fighter:

| Field | Source |
| --- | --- |
| `id` | a party fighter's is the actor's `name`; a foe's is the monster key, with `-1`, `-2`, ... when `count` is more than 1 |
| `initiative`, `hp`, `ap` | `derived` on the actor (a party fighter), `monster_sheet` on the monster row (a foe) |
| `agi`, `lck` | the actor's or the monster's attribute; a missing one reads 0 (`docs/core/actor-sheet.md`) |
| `menu.actor` | the attributes (and perks, spells, flags the actor holds) |
| `menu.loadout` | `main`: `two_handed` when the weapon has that property, else `light` when it has `light`, else `one_handed`; `off`: `two_handed` beside a `two_handed` main hand, since the weapon fills both ([attacks by loadout](../core/combat.md#attacks-by-loadout)), else the entry's, and `empty` for a foe; `main_skill` the weapon row's `skill`; `weapon_properties` the weapon row's |
| `attacker.skill` | the rating of the weapon's skill: `progression` read-skill on the sheet (a party fighter), `monster_sheet`'s `read_skills` (a foe) |
| `attacker.attributes`, `.weapon_properties` | the same attributes and properties |
| `damage.type`, `dice` | the weapon row's `weapon.damage.type` and `dice`, after its base and material overrides (a base that is an item is its own row) |
| `damage.ability` | `agi` when the weapon has `finesse`, else `str` (`docs/modules/monsters.md`, a finesse weapon) |
| `defender.evasion_skill` | the rating of Evasion, read as the attack skill is |
| `defender.armor_dr` | the sum of the worn pieces' DR (`dr_base` + the material's `armor.defense`, `docs/modules/armor.md`); 0 for a fighter that wears none |

A monster's weapon is the `weapon` of the first of its `attacks`. [A] A party `armor` list of pieces
and a shield (`shield_dr`) are the next step: `BE_S08_42` files them with the worn-armor rules, and
until then `armor_dr` is 0 or given by hand. A monster's `effects` (the bandit's `damage_force` 6 and
`knockdown`) are not part of the arena's strike yet: the arena resolves an attack as `attack_sequence`
does, with the weapon's dice, so those effects are left out and no number stands in for them. [U]

**Ties.** `encounter` orders by initiative, then AGI, then LCK, then the fighter's `rolls`. Fighters
the builder makes from one entry are identical, so it gives them `rolls` that put the lower number
first (`bandit-1` before `bandit-2`) and uses no random roll. Two different fighters that tie on all
three are refused with `encounter`'s words. [A]

**Refusals,** each in words that name the thing: `unknown monster "x"`; `"x" is not a weapon`; an
actor the menu cannot read (an attribute that is not a number), with `action_menu`'s words; a `count`
below 1; and two party fighters with the same name, `two fighters are named "Mara"`. A skill the
actor has not written is not a refusal: it reads its start, as `progression` does.

**Worked fighters.** `ruleset/tests/fixtures/arena_fighters.json` holds two: a level 1 actor with
STR 6 and Blades 40 and a longsword (59 HP, AP 3, initiative 5, Blades 40, Evasion 15 from AGI 5,
`1d8` slashing on STR), and two bandits (23 HP, AP 3, initiative 4, Blades 30 and Evasion 30 from the
level 1 monster pool, a shortsword `1d6` slashing on AGI). `scripts/test_arena_fighters.py` builds both
from `derived`, `monster_sheet`, the skill read, and the weapon rows, and compares; the Go builder is
checked against the same file. [V 2026-12-16, `python test_arena_fighters.py`]

- **Rolls come from the seed.** The roll after `draws` rolls is SplitMix64 at
  `seed + (draws + 1) * 0x9E3779B97F4A7C15`, reduced to `1 + value mod sides`: a d100 for the
  attack, then each damage die. An attack draws for the most strikes one entry can make and keeps
  only the strikes made, so `draws` goes up by the rolls those used. The state carries `seed` and
  `draws`, so a step needs no hidden generator and a run replays byte for byte.
- **Entries the arena resolves** are the attack kind: `attack`, `jab`, `full_attack`, and
  `circle_cut`. Other kinds are refused by name for now. [A]
- **The AP ledger.** Each turn records `ap_start`, every action with its AP, `ap_end`, and a
  verdict:

| `verdict` | When |
| --- | --- |
| `spent` | No AP is left, or no entry that costs AP can be taken. |
| `held` | AP is left, no entry can be taken, and a rule holds it (`action_menu`'s `end_turn.held`). |
| `passed` | An entry that costs AP could be taken, and the turn ended with `pass: true`. |
| `unspent` | The same without `pass`. The arena refuses that end and names the entry, so a stored ledger holds none; an audit reads the refusal. |

  An entry that costs 0 AP (drop) never keeps a turn open.
- **An `auto` fighter** takes the first available attack of the menu that costs AP, again and
  again, then ends its turn. If an entry is still affordable it ends with `pass: true`, so the
  ledger shows `passed` where its pool did not divide into attacks. Whether monsters need a
  written turn rule is a GD question. [U]
- **The end.** A fight ends when a side has no fighter above 0 HP: `winner` is the other side.
  After 50 rounds it ends as `draw`. A step after the end is refused. A fighter at 0 HP is skipped.

## Playing as the profile

The profile is the current character of a single player ([files.md](files.md#the-character-list)). These are the web app's rules for the play pages (GD_S25_17); `FE_S25_07`, `FE_S25_18`, and `FE_S25_19` build them. The core, the contract, and the backup file are unchanged. [A]

A saved game started from a character keeps a **link** beside its session, in the save's header: the character's `id` and the `revision` it last read or wrote.

**What opens.** A play page takes the profile's character and looks for the saved games linked to it, the latest played first.

| The character has | The play page |
| --- | --- |
| no linked game | starts a session from the character's stored actor, linked at its revision |
| a linked game at the character's revision | resumes it |
| a linked game at another revision | asks: **start a new game** from the character as it is now, or **resume the game**, whose actor replaces the character's at the next save |

**New game** starts from the character's stored actor whatever games exist; the older games stay in the list. Choosing **resume the game** in the last row sets the link to the character's revision, so the next save is not refused. A game with no link (made before these rules, or restored from a backup file, which holds the session only) stays in the saved-games list and is never picked up or written back.

**What is written back, and when.** Only when the player saves: a step autosaves the game and leaves the character alone. The character's stored actor becomes the session's `actor` (level, experience, pools, conditions, inventory, and the rest), `revision` goes up by one, `changed_by` is `player`, and `changed_at` is the time. The name and portrait stay. An actor equal to the stored one writes nothing and keeps the revision. The link takes the new revision.

**A character that changed elsewhere.** The write compares the stored revision with the link's in the same transaction. If they differ (another tab, an import, an edit outside the game), nothing is written and the page says the character changed, naming who changed it and when; the game is kept. A link to a deleted character writes nothing and says the character is gone.

**No profile.** A play page asks the player to pick a character from the roster or make one, selects it, and returns to the page it came from.

One character, made, played, saved, and played again:

```
characters.select(id)                          profile = id, revision 1
start      { start: character.data }           save linked (id, 1)
step …                                         autosave; the character is still revision 1
save                                           character.data = session.actor, revision 2; link (id, 2)
(reload) open a play page                      revision 2 = link 2: the game resumes
step …, save                                   revision 3; link (id, 3)
```

The agent CLI and MCP already fill a `session` `start` with no actor from the profile (BE_S25_04). Their games carry no link and write nothing back to the character list. [V 2026-12-27, `docs/decisions/BE_S25_04_current-character-profile.md`]

## The rules version

`rules_version` names the rules a session ran on. `start` records the core's `RulesVersion`
(`backend/core/session.go`, `0.1.0` before the 1.0 release [A]), a step keeps it, and `replay`
stamps the rebuilt session with the current one, whatever the saved session said, so a caller
that compares the two knows a save came from other rules. A save from other rules is replayed
under the current ones; `matches` says whether the result is the same character. [V 2026-11-16,
`go test ./core`]

## What a step reads and writes

A field the step names wins; the session fills only what is missing. [A] A step with no input, or `"input": null`, runs as `{}`; an input that is not a JSON object is refused as bad input, naming the command. [V 2026-12-16, `go test ./core`]

| Command | Filled from the actor | Written back |
| --- | --- | --- |
| `derived` | `actor`, `modifiers` (the actor's, below), and `templates` (the held character templates, when any) | nothing |
| `combat` | `attacker.attributes`, `attacker.skill` (the equipped weapon's skill), and `modifiers` (the actor's on that skill); or with `as: defender` `defender.hp`, `defender.attributes`, `defender.armor_dr` (the worn armor), and `defender.modifiers` (the actor's) | with `as: defender`, HP |
| `rest` | `actor`, `current`, `max.stamina` | HP, MP, SP, AP, and any condition the rest cleared |
| `casting` | `caster.skills`, `caster.attributes`, `caster.mana`, `modifiers` (the actor's) | MP |
| `progression` | `actor` for `level_up`; for `spend` with `key`, `skill` (the skill's value, as `read_skill` reads it) and `tagged` (whether `key` is a tag); for `take_perk`, `actor` and `perks` | `level` sets XP and level; `level_up` adds its rolls to `growth`; `spend` with `key` adds the bought `ranks` to that skill; `take_perk` sets the perk to its new `rank` when `taken` |
| `spellcraft` | for `learn`, `caster.known` (the effects the actor knows) | `learn` adds the spell to `spells` and sets `known_effects` to `known` |
| `consume` | `current`, `max` | HP, MP, SP |
| `conditions` | `conditions` | the conditions and flags |
| `character_template` | `templates` (the templates held) | `templates`: the held list after a `take` or a `remove` (BE_S20_08) |
| `dev` | nothing | what the operation names ([dev-mode.md](dev-mode.md)); only with `--dev` |

### What the actor brings to a step (APP-13)

The session fills a step with what the stored actor holds, so a perk or a piece of armor changes a
command's result without the caller restating it. A field the step names still wins.

- **The actor's modifiers** are its perks and its held modifiers, in that order. A perk at rank
  `r` emits each of its `modifiers` as [progression.md](../modules/progression.md#perks-and-traits)
  says: an `add` at `value × r`, a `multiply` of `m` at `1 + (m − 1) × r`, a `grant` or a `set`
  once. A held modifier is the stored `modifier` as it is. The commands stack them by origin
  ([modifier.md](../core/modifier.md#origin)), so the session adds no rule.
- **Which reach which command:** `derived`, `casting`, and the defender's side of `combat` read
  each modifier's target themselves, so they get all of them. The attacker's side of `combat`
  treats every modifier as one on the attack, so it gets only those whose target is the attack's
  skill.
- **The attack's skill** is the equipped weapon's `skill` (the first equipped item that is a
  weapon, by slot name, since the stored actor does not name its slots [A]), read as
  `read_skill` reads it: the written value, else its start. With no weapon it is `unarmed`.
- **Armor DR** is the sum over every equipped armor piece of `dr_base` plus the piece's material
  `armor.defense` ([armor.md](../modules/armor.md)); a piece with no material takes the first of
  its `default_materials`.
- **Not filled:** the stored actor has no race or background, so their modifiers are not added;
  a caller passes them. [A]

[V 2026-11-14, the playthrough vectors through `go test ./core`: Toughness at rank 2 adds 30 HP,
the attack reads the shortsword's Blades (17), and the iron breastplate gives DR 7]

A level-up therefore plays with no dev step: `progression` `level_up` for the pool, `spend` with each skill's `key`, `take_perk`, and `spellcraft` `learn` for each new spell, all logged and replayed as any other step. A perk whose requirements fail is logged with `taken: false` and changes nothing. The session does not count the pool or the perks a level grants; the caller does. [A] The playtest driver plays all eight M5-18 builds to level 30 this way, with the binary run without `--dev`, and each session replays to the same actor. [V 2026-11-14, `go test ./core`, `playtest_driver.py`]

Each row is one entry in `sessionAdapters` in `backend/core/session.go`, so adding a command to sessions is one entry. Other commands run and are logged, and change nothing on the actor. The stored actor has no coins, and loot does not add to the inventory yet. [U]
