# FE_S25_15_profile-store-write Select and clear the current character in the web app

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** `CharacterStore` gains `select(profile)` and `unselect()`; `Characters` gains `select(id)`, `unselect()`, and a `current` signal that `load()` fills. IndexedDB writes the one key `current` in the `profile` store; the in-memory store keeps it too and clears it when its character is removed. [V 2026-12-12, `characters.spec.ts` 30 of 30 over both stores, the full unit suite 461 passed, `tsc`]
- **`select` loads first,** so a page that has not loaded the list still finds the character; an unsaved id throws before anything is written.
- **Made with the test-first flow:** Sonnet wrote the spec and three hidden specs; two Haiku workers passed the gate with near-identical code, and the compact one was kept. One test change: my spec built the IndexedDB store's status by injecting `StorageStatus` before `overrideProvider`, which Angular refuses; it now passes a stand-in status.
- **No page here:** the roster (FE_S25_06) and the switcher (FE_S25_07) call these methods, so there is no Playwright spec. [A]
- **Open:** `openapi.d.ts` does not have `race` and `background` on the stored actor yet (BE_S25_14); it is regenerated from a running server by the next change that needs them. [U]
