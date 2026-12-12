# character-page.ts

Modified: 2026-12-11

`rw-character-page` (FE_S08_21), the page for one saved character at `/characters/:id`. It adds no rule: the character is the saved one the character list holds, and its numbers are `derived`'s.

- **The id** is the character's UUID from the URL, read from the saved characters (the sync rule and the store are `characters.ts`'s), so a URL opened by itself loads it. An id no saved character has shows "Not found" and a link back to the list.
- **What it shows:** `rw-entity-card` open (portrait, name, level, HP, AP, initiative, attributes), then the sheet read-only: the skills, perks, spells, and equipment a stored actor holds (`sheetOf`). **Play as** begins a game with the character (`startSession`, then `Saves.begin`) and goes to `/play/character`. There is no Edit button: no page edits a saved character yet. [A]
- **Back** goes to the list: `parentPath` reads `/characters/<id>` as a child of `/characters`, and the header is titled by its list. The browser tab is the character's name.
- **Getting there:** "Open the page" on a card of the list.
