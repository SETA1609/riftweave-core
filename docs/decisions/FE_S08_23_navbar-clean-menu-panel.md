# FE_S08_23_navbar-clean-menu-panel A clean navbar: every entry in one menu panel

Date: 2026-12-04
Modified: 2026-12-07

- **Views** are character creation, spell creation, and the bestiary, flagged `nav` in `menu.json` [A].
- **A flagged entry without an icon** in `VIEW_ICONS` shows with a dot and no second line, so a new flag needs no code; an icon and a line are a small code and locale change [A].
- **The tile is hidden under 400px**, which the issue's "the name gives up room first" does not ask for: without it the name was cut at 375px [V 2026-12-04, screenshots].
- **Changed tests:** the FE_S08_17 navbar specs of inline links, the rules version under the name, and the 64px bar are replaced.
- **Checks:** `npm test` (332), Playwright on `chromium` and `chromium-wasm` (127 passed, 1 skipped), `npm run build`, and `go test ./...` [V 2026-12-04]. Screenshots at 320, 375, and 1280px were looked at [V 2026-12-04].
