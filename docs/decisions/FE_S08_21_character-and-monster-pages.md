# FE_S08_21_character-and-monster-pages A page for one character and one monster (frontend)

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** two pages, `/characters/:id` ([character-page.md](../../frontend/src/app/character-page.md)) and `/play/bestiary/:monster` ([monster-page.md](../../frontend/src/app/bestiary/monster-page.md)), each reached by "Open the page" and by its URL, each with "Not found" and a way back. [V 2026-12-11, `ng test`: 462 passed; Playwright, all projects: 183 passed, with the two specs in `characters.spec.ts` and `bestiary.spec.ts` in the API and the WebAssembly app]
  - **A monster's URL** is `core.skeleton` for `core:monster/skeleton` and the encoded ref for anything else, since `:` and `/` in a path segment are awkward. [A]
  - **The viewer is the bestiary's.** The page asks `bestiary view` for the one monster, so a player's view hides what the page hides in the list: a monster the table has not seen shows no name and no sheet. [V 2026-12-11, `bestiary.spec.ts`]
  - **The header is titled by the list.** `ScreenHeader` titles a path with no menu entry by its parent's entry, so `/characters/<id>` reads "Characters" and Back is the list.
- **Differences from the issue:** no Edit button, because no page edits a saved character; "Play as" is there. Selecting an entity in the encounter tracker does not link to its page yet (the tracker's rows are `FE_S08_08`'s and need an entity ref each); the cards and the bestiary link. A monster's reactions and loot show where the row has them; the bestiary's reveal rules decide who sees the row.
- **Not done here:** the links from the encounter tracker; the bestiary modal (`FE_S22_08`).
