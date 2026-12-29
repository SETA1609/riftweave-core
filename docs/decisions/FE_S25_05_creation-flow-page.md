# FE_S25_05_creation-flow-page Character creation as a step-by-step flow

Date: 2026-12-04
Modified: 2026-12-07

- **The old one-page sheet moves to `play/quick_sheet`** ("Quick sheet", web only), so its derived stats, quick session, export, and print stay; the tests that used it moved with it [A].
- **Next** goes to `check`'s `next` when it lies further on, else to the following step: an optional step left empty stays `next` and would otherwise hold the flow [V 2026-12-04, `creation.spec.ts`].
- **Back asks before dropping the draft:** on the first step it is "Discard draft", which asks; leaving the page keeps the draft [A].
- **Starting perks** are found by checking each `catalog` perk (150) as the draft's perk. **Open (backend):** a `creation` answer that lists the eligible perks.
- **Open (backend):** `rules.races` lists the abstract parents (Dwarf, Elf); choosing one is left to `check` [V 2026-12-04, screenshot].
- **Play as this character** starts a game with it; the profile waits for FE_S25_07, and the sexless race for the first one [A].
- **Test change after the red commit:** the end-to-end spec's attribute names are lowercase as the app labels them, it waits for the points to reach 0 before reloading, and one extra Next on a phone was removed.
- **Size:** over 20 counted files (the page, two `ui` components, and the moved tests).
- **Checks:** `npm test` (342), Playwright on `chromium` and `chromium-wasm` (111 passed, 1 skipped), `npm run build`, and `go test ./...` [V 2026-12-04].
