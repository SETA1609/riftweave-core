# FE_S28_02_play-sheet-rest-consume Rest and use items on the character in play

Date: 2026-12-04
Modified: 2026-12-07

- **The screen** is `play/character` (`rw-play-sheet`), a web-only entry under Start in `menu.json`; FE_S08_02 adds level up and perks to it [A].
- **Maxima** come from a `derived` session step whose session is dropped, so the actor's perks count and the log holds only what the player did [V 2026-12-04, unit spec].
- **Condition durations are an input.** A stored condition holds a key and stacks only, and `rest` clears by duration, so the player picks it; left blank, the condition is not sent and stays [V 2026-12-04, backend/contract/common.json].
- **Items** are every consumable of the catalog, not only the inventory, and using one does not remove it: `consume` changes pools only [V 2026-12-04, backend/core/session.go].
- **Open:** the session keeps no running effects or toxicity between steps, so an effect over time runs only for the seconds of its own step [A]. The pool bars are a plain `meter` until FE_S22_04's `rw-resource-meter`.
- **Checks:** `npm test` (295), Playwright on `chromium` and `chromium-wasm` (91 passed, 1 skipped), and `npm run build` [V 2026-12-04, Node 24.22.1].
