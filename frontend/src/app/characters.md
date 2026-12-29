# characters.ts

Modified: 2026-12-29

The character list in the browser (FE_S07_04, [files.md](../../../docs/backend/files.md#the-character-list)):
every saved character with its sync fields, in IndexedDB. Importing follows the sync rule, and its
outcomes and notes are the Go CLI's (`backend/cmd/riftweave/characters`), so a file passes between
a player's browser and a GM's CLI and back without either side merging anything.

## The database

`riftweave-characters`, version 2 (FE_S27_04, [indexeddb.md](../../../docs/theory/indexeddb.md#the-stores-and-what-for-what-and-why)):

| Store | Key | Holds | Indexes |
| --- | --- | --- | --- |
| `characters` | `character.id` | the full saved character: sync fields, stored actor, rules, modules | none |
| `character_summaries` | `id` | what a list shows: id, name, `name_lower`, sex, race, background, level, revision, `changed_at` | `name_lower`, `race`, `level`, `changed_at`, `[race, level]` |
| `profile` | the fixed key `current` | the current character: `character_id`, `selected_at` (BE_S25_04) | none |
| `drafts` | `id` | one creation draft each (FE_S25_05) | none |

`upgradeCharacters` takes the database from the version it had, one `case` per step:

- **0 to 1** creates `characters`.
- **1 to 2** creates the other three stores and builds a summary for every saved character, in the
  upgrade's own transaction, so a reload never sees characters without summaries.

## The current character

`profile` holds one record under the fixed key `current`. `Characters.select(id)` checks the id is
saved (it throws `no saved character` otherwise, and writes nothing), then writes `character_id` and
`selected_at` through `select`; a second select replaces the first, so there is only ever one.
`unselect()` deletes the key. `Characters.current` is a signal that `load()` refreshes from the
store, so it reads back after a reload, and `remove(id)` clears the profile in the same transaction
when it names that character (FE_S25_15).

## Writes

Saving, importing, and deleting are one transaction over every store they change: a put writes
`characters` and `character_summaries`; a delete removes both and clears `profile` when it names
that character. A write that fails in either store aborts the transaction, so neither changes.

`writeBack(id, revision, data, changedAt)` writes a game's actor back to its character in one
transaction over the `characters` and `character_summaries` stores (FE_S25_19). It reads the
character inside the transaction, so the comparison and write cannot race another tab: a missing
character is `{ outcome: 'gone' }`; a stored revision other than the one given is
`{ outcome: 'changed', character }`, with the stored sync fields; an actor equal to the stored one
(the same values, whatever their key order or undefined fields) is `{ outcome: 'unchanged',
character }`; otherwise the actor is stored at `revision + 1` with `changed_by: 'player'` and the
given `changed_at`, keeping the name, portrait, `rules_version`, and `modules`, and the summary is
updated with it. `Characters.writeBack(id, revision, data)` calls the store with `now()`, reloads
the list, and returns the result.

An import checks the file before it writes (FE_S07_10, [character-block.md](character-block.md)): the `character` block and the `modules` entries, in the Go CLI's words, so a bad file is refused with the field named and never reaches a transaction. A file that fails there says what is wrong with it, not that storage is unavailable.

## Reads

`summaries(query)` reads `character_summaries` only, through one index, and counts with it:

| Query | Index | Range |
| --- | --- | --- |
| race and levels | `[race, level]` | `[race, min]` to `[race, max]` |
| race | `race` | the race |
| levels | `level` | `min` to `max` |
| name | `name_lower` | the lowercased prefix |
| nothing | the sort's index | all |

A filtered result is sorted by the query's `sort` (name, level, or last change) in memory, since
it is already small; `limit` caps the records read, and `count` is the index's count over the same
range. A full actor is read only by `get(id)`, when one is opened.

**Race, background, and sex** are read from the stored actor when it has them, and left out of the
summary when it does not, which leaves the record out of that index. The stored actor holds `sex`
from BE_S25_03 on, but no race or background yet [A].

## Notes moved from the code

### `upgradeCharacters.cursor`

Every saved character gets its summary in the upgrade's own transaction.

### `CHARACTER_STORE.factory.summaries`

A list the database cannot answer is answered from what memory holds.

### `Characters.import`

At `switch (options.keep) {`:

A divergence: the person keeps one side, or is asked. Never merged.

### `Characters.put`

At `void this.storage.persist();`:

once, from the first character saved ([docs/theory/indexeddb.md](../../../docs/theory/indexeddb.md), rule 10)
