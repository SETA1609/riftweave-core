# Game state

Modified: 2026-12-28

The ruleset and a running game are two different kinds of data, and they have two models.

| | Ruleset | Game state |
| --- | --- | --- |
| What | Rows: spells, monsters, formulas | One run: an actor, what happened to it |
| Changes | Between releases, by review | On every command |
| Model | Tables ([data-model.md](data-model.md)) | A snapshot and a log |
| Lives in | `ruleset/data/` | A session, saved as JSON |

## A session

```
Session
  ruleset   the ruleset version and the modules the run started on
  start     the actor snapshot when the run began
  log[]     every command, in order: { command, input }
  actor     the current snapshot
  summons[] the live summons and minions, oldest first (casting.md#the-summon-record)
```

## Rules

1. **The log is the truth.** `actor` is the result of running `log` from `start`, kept so a
   read does not replay. If they disagree, the log wins. [A]
2. **Every command is repeatable.** The rules never roll: a roll is an input
   ([resolution.md](resolution.md)), so a logged input holds it. The same start, log, and
   ruleset give the same actor.
3. **Nothing changes an actor outside the log.** A testing change, such as dev mode's
   inflicting a condition, is a logged entry like any other. [A]
4. **A session belongs to its ruleset version.** Replaying on another version is not promised
   to give the same result ([versioning.md](versioning.md)). [A]
5. **A log may be shortened.** A checkpoint makes the current `actor` the new `start` and
   drops the entries before it. Replay then starts at the checkpoint. [A]

What this gives: a save file, a replay, a bug report that reproduces, and a way to turn a real
run into vectors, all from one mechanism.

## Summon records in a session

A summon or a minion is its own entity, tied to its owner, so it is a record of the session and not a
field of the actor: a session still holds one stored actor. The record is `summon_instance` in
`backend/contract/common.json` (fields in [casting.md](casting.md#the-summon-record)), and `summons` holds
them oldest first. An arena fighter that is a record carries `owner` and `kind` too. A session is refused,
with the record named, when a record names a group `core:summon/<key>` the data does not define, a
monster its group does not list, or an owner that is not a fighter of the session: `actor` (the session's own
actor), a party character's `id` or `name`, or an arena fighter's `id`. [A: `actor` as the name of the session's
own actor, since a stored actor has no name; DE_S06_07]

## The stored actor

The stored actor follows the [contract](contract.md): primary facts only, with derived stats
computed. A row in `ruleset/data/` is a definition; the actor holds instances that point at
rows. One schema says what an actor stores: `stored_actor` in `backend/contract/common.json`.

| Stored | Field |
| --- | --- |
| Who it was made as | `sex`, `race`, `background` (optional refs, `core:race/<key>`, `core:background/<key>`; BE_S25_14) |
| Attributes, level, and experience | `attributes`, `level`, `xp` |
| Skills and tag skills | `skills` (value by key), `tags` (skill keys) |
| Growth from level-up rolls | `growth` (`hp`, `mp`, `sp`) |
| Current pools | `resources` (`hp`, `mp`, `sp`, `ap`) |
| Active conditions | `conditions` (`key`, `stacks`) |
| Active modifiers | `modifiers` (`modifier`, with its source and origin, and `turns_elapsed`) |
| Flags | `flags` (keys) |
| Perks | `perks` (rank by feature key) |
| Known spells and effects | `spells`, `known_effects` (keys) |
| Coins | `coins` (copper) |
| Item instances | `inventory` (`id`, `base`, optional `material` and `size`, `added_effects`, `quantity`) |
| What is equipped | `equipped` (an inventory `id` by slot) |

Computed, never stored: maximum pools and every derived stat, from the snapshot and the data
([derived.md](derived.md)). An `id` is unique in the inventory, and `equipped` names only ids
that exist. Pools use the derived keys, so stamina is `sp`. There is no actor `id`: a session
holds one actor. [A] The `stored_actor` vectors round-trip it through Python and Go.
[V 2026-11-11]

**A new actor** (BE_S23_03): `stored_actor` with `new` (`attributes`, and optionally `level`, default 1, and
`tags`) returns a whole stored actor: that level, `xp` 0, no skills, growth, conditions, modifiers, flags,
items, or equipment, and every pool full at the maximum `derived` gives. The web app's new character and
the terminal app's dev panel built this by hand; both read it from the core now, so a new pool or field is
one change. A call gives `actor` (to check it) or `new` (to make one), never both. [V 2026-11-24, the
`stored_actor` vectors in Python and Go]

A character in the character list holds one stored actor. When a saved game reads it and writes it back is in [sessions.md](../backend/sessions.md#playing-as-the-profile).

The session's JSON schema is `session` in the backend's contract, and its command is in [sessions.md](../backend/sessions.md).
