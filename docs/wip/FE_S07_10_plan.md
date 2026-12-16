# FE_S07_10 plan and problem (temporary, deleted before the PR merges)

## Problem

Review finding R-001 (`docs/reviews/frontend.md`): `parseFile` checks `riftweave`, `rules_version`,
`modules` (an array) and that `data` exists. `Characters.import` then casts `file.character` to
`CharacterSync` and `file.modules` to `FileModule[]` unchecked. A file whose `character.id` is
missing, whose `name` is not a string, or whose `revision` is not a number goes on: `summaryOf`
(`name.toLowerCase()`) or the key path throws inside the write transaction, the in-memory fallback is
poisoned, and the page tells the person their storage is unavailable, which is false. The portrait's
`media_type` and its 256 KiB cap are not checked either.

## Plan

1. `frontend/src/app/character-block.ts`: `checkCharacter(value)` and `checkModules(value)` return
   `null` or a message. The words are the Go CLI's (`backend/cmd/riftweave/files/files.go`,
   `CheckCharacter`), so a file refused by one app is refused by the other in the same words; a
   wrong type is worded `<field> <value> is not a <type>`.
   - `id` is a lowercase UUID, `name` a non-empty string, `revision` a whole number of at least 1,
     `changed_by` gm or player, `changed_at` an RFC 3339 time, a portrait's `media_type` one of the
     three, its `data` base64 and at most 256 KiB decoded.
   - Problems join with `; ` after "the character's sync fields do not match the contract: ".
   - Each `modules` entry has a lowercase `id` and a string `version`.
2. `Characters.import` calls both before `checkActor` and before any write, and throws the message.
   A file with no `character` block still imports as a new character.
3. The page shows the message, not the storage banner (`character-list.ts` already shows a thrown
   message); nothing is written, the list is unchanged.
4. Playwright spec first (this commit's red), then Vitest, then the code, then `character-block.md`
   and the `characters.md` paragraph, the decision, the fragment, the issue to `review`.

## What the red tests lock

- `e2e/characters.spec.ts`: a file with no `character.id`, one with a text revision, one with an
  oversized portrait: each is refused with words naming the field, the list is unchanged, the
  storage banner is absent; the good fixture still imports.
- `src/app/character-block.spec.ts`: each rule, the words, the join, the modules.
- `src/app/characters.spec.ts`: the three bad files throw before a write and leave the store unchanged.

## Contract

`checkCharacter(value: unknown): string | null`, `checkModules(value: unknown): string | null`,
`MAX_PORTRAIT_BYTES`, `PORTRAIT_MEDIA_TYPES` in `character-block.ts`; the stubs throw.

## Open

- [A] The Go words are reused; the issue says "id a non-empty string", the Go CLI says a lowercase UUID, and parity wins.
- [U] Whether the core could check `file.json` as a whole; this issue checks in the page.
