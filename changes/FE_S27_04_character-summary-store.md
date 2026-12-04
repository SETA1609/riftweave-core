### FE_S27_04_character-summary-store The roster's summary store and its indexes (frontend)
- Added: database `riftweave-characters` version 2: `character_summaries` (id, name, lowercased name, sex, race, background, level, revision, `changed_at`) with indexes on `name_lower`, `race`, `level`, `changed_at`, and `[race, level]`, and the `profile` and `drafts` stores; the upgrade from version 1 builds a summary for every saved character.
- Added: the character store reads a list through one index with a count (`summaries`), and one full character only when it is opened (`get`).
- Changed: saving a character writes `characters` and `character_summaries` in one transaction, and deleting one also clears the profile that names it, so a failed write changes neither store.
