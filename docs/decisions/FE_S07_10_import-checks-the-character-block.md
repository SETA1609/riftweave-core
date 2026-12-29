# FE_S07_10_import-checks-the-character-block Importing a character file checks its sync block before anything is stored (frontend)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** `Characters.import` checks the file's `character` block and its `modules` entries before `checkActor` and before any write, with `checkCharacter` and `checkModules` (`frontend/src/app/character-block.ts`), and throws the one sentence they return. The words and the rules are the Go CLI's (`backend/cmd/riftweave/files`, `CheckCharacter`): a lowercase UUID `id`, a non-empty `name`, a whole `revision` of at least 1, `changed_by` gm or player, an RFC 3339 `changed_at`, a portrait of one of three types in standard base64 and at most 256 KiB decoded. A file with no `character` block still imports as a new character. [V 2026-12-16, `character-block.spec.ts`, `characters.spec.ts`, and `e2e/characters.spec.ts` on `chromium` and `chromium-wasm`]
- **Why:** review finding R-001: a file with no `character.id`, a text `revision`, or an oversized portrait went on to `summaryOf` or the key path, threw inside the write transaction, poisoned the in-memory fallback, and made the page say the person's storage was unavailable, which was false.
- **Parity over the issue's wording:** the issue says "id a non-empty string"; the CLI requires a lowercase UUID, so the page does too, and a file one app refuses the other refuses in the same words.
- **Open:** [U] sending the whole envelope through the core (a `file.json` check) instead of the page would remove the duplicate rules; not done here.
- **Test note:** two spec helpers that built base64 of an exact length were fixed in the implementation commit (they did not decode to the length the assertion named); the assertions were not changed.
