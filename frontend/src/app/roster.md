# The roster (`roster.ts`)

Modified: 2026-12-16

`roster.ts` holds the pure functions behind the character roster on the `/characters` page (FE_S25_06). It reads saved characters from the `Characters` service and never changes them.

## Filter

`rosterRows` keeps a character when every part of the filter passes:

- **Name**: a case-insensitive substring of the character's name. The input is trimmed and matched as plain text, so no pattern characters are special. An empty name part matches everyone.
- **Race** and **background**: an exact ref match on the stored `race` and `background`. `''` means any. A character with no race (or no background) fails a race (or background) filter.
- **Level**: `levelMin` and `levelMax` are inclusive bounds on the stored `level`. `0` means no bound on that side.

`NO_ROSTER_FILTER` is the filter with every part open.

## Sort

The sort is one of `SUMMARY_SORT` from `characters.ts`:

| Sort | Order |
| --- | --- |
| `SUMMARY_SORT.Name` | name ascending, ignoring case |
| `SUMMARY_SORT.Level` | level descending, equal levels by name |
| `SUMMARY_SORT.ChangedAt` | last change, latest first, equal times by name |

Every order ends with the name and then the id, so the same list always reads the same way. The input array is never sorted in place: `rosterRows` filters first into a new array and sorts that. It returns the same `SavedCharacter` objects it was given.

## Options and words

- `rosterOptions(list, field)` gives the distinct non-empty refs of `race` or `background` among the characters, sorted as strings. The page builds the select options from them.
- `refWord(ref)` turns a ref into the word shown for it: the part after the last `/` (or the whole string when there is no `/`), underscores as spaces, and only the first letter capitalised. `core:race/half_elf` reads `Half elf`; `''` reads `''`.

Until the content catalog supplies display labels for races and backgrounds, the page shows these words. Once the catalog exists, the labels should come from it, and `refWord` is the fallback for refs it does not know.
