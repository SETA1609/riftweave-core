# FE_S27_02_versioned-storage-upgrades Versioned IndexedDB upgrades, tabs, failures, and persistent storage (frontend)

Date: 2026-11-29
Modified: 2026-12-07

- **Decision (the spec step):** one `openDatabase` in `storage.ts` for both databases; each database's file names its version and its upgrade. The names, stores, and key paths are unchanged, so today's records open as they are [V 2026-11-29, `storage.spec.ts`: a version-1 database with a record opens with it].
- **The upgrade is a loop with a `switch` per version**, not a fall-through `switch`: the issue asks for cases "falling through to the newest", but `noFallthroughCasesInSwitch` (`tsconfig.json`) refuses a fall-through with code in it, so each step ends in `break` and the loop runs the next. Same order, one case per step.
- **`strict` for a moving step:** the issue asks for a `strict` transaction. An upgrade's only transaction is the `versionchange` one, which the page cannot open with a durability; it is atomic, so a half-done move is not kept. No step moves records yet [U: the durability a browser gives it].
- **Failed writes keep working from memory** through `withMemory` around each IndexedDB store, not by catching in each page: every page that writes through `Saves` or `Characters` gets it [V 2026-11-29].
- **Persistent storage** is asked on the first save of a game or a character, once per page, without waiting on the answer before the write; it moved from `Saves` to `StorageStatus`, and `Saves.persisted` reads the same signal, so the saved-games note still shows [V 2026-11-29, `e2e/storage.spec.ts`].
- **Where the alerts show:** `rw-storage-alerts` in the shell above the screen header, so every route says it; the settings page has a Storage card.
- **Stacked:** the branch is on FE_S11_08_split-locale-files, since its words go into the split locale folders (`app`, `settings`); FE_S11_08 merges first.
- **Dependency:** `fake-indexeddb` 6.2.8 (released 2026-11-08), a dev dependency for Vitest only.
