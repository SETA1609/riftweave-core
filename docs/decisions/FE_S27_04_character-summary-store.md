# FE_S27_04_character-summary-store The roster's summary store and its indexes (frontend)

Date: 2026-12-02
Modified: 2026-12-07

- **Decision:** `riftweave-characters` goes to version 2 with `character_summaries` (keyed by `id`, indexes `name_lower`, `race`, `level`, `changed_at`, and `race_level` on `[race, level]`), `profile` (one record under the key `current`, BE_S25_04's shape), and `drafts` (keyed by `id`). The rules are in frontend/src/app/characters.md.
- **Reads:** a query picks one index by its filter (race and levels, race, levels, then a name prefix) or, with none, by its sort; `getAll` and `count` run over the same range. A filtered result is sorted in memory by the query's sort, ties by id as an index orders them; `limit` caps the records read in index order, so a limited, filtered page is the first records of the index, then sorted [A, the roster decides whether it needs a cursor].
- **Writes:** one `readwrite` transaction over every store a write changes; a request that throws aborts it, so a failed summary write leaves the character unchanged too [V 2026-12-02, `characters.spec.ts`]. Deleting reads `profile` in the same transaction and clears it when it names that character.
- **The upgrade 1 to 2** builds the summaries with a cursor in the `versionchange` transaction, which `openDatabase` now passes to an upgrade as its third argument.
- **Open:** the stored actor has no race or background, and `sex` arrives with BE_S25_03. A summary leaves out what the actor does not have, which keeps the record out of that index, so filtering real characters by race needs the actor to keep its race and background, which no issue files yet [A]. The specs use actors that carry them.
- **Review (differences):**
  - `character-list.ts` still reads every full character through `Characters.load()` for the page it is today; the roster (FE_S25_06) is the page that reads summaries. Intended: changing the old list is that issue's work.
  - `profile` and `drafts` are created with no write API; FE_S25_07 and FE_S25_05 add them, with no upgrade of their own.
  - The specs stub the global `IDBKeyRange` with fake-indexeddb's, as the spec environment has none.
  - Seen, not fixed here: `api.spec.ts` needs a running API and the built wasm, and `app.spec.ts` fails 20 tests on `development` in this environment (`localStorage` is undefined) [V 2026-12-02, the same 20 with this change stashed].
