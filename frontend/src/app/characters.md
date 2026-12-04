# characters.ts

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

## Writes

Saving, importing, and deleting are one transaction over every store they change: a put writes
`characters` and `character_summaries`; a delete removes both and clears `profile` when it names
that character. A write that fails in either store aborts the transaction, so neither changes.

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
