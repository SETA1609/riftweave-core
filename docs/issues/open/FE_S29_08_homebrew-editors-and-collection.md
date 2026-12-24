#### FE_S29_08_homebrew-editors-and-collection Homebrew editors and the collection (frontend)
- Priority: medium
- Needs: BE_S29_07_homebrew-author-and-module-files
- Modified: 2026-12-10
- Delivery: Round-trip one authored item through author and the collection. Verify the exported module loads independently. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: An editor per kind (item, perk, race, background), laid out as the spell editor is, each running `author check` on every change; "my homebrew" lists the custom rows of every kind, with export of a chosen set as a module zip (BE_S29_07) and import of one, which then shows on the modules page. Before exporting, the user ticks which homebrew creations this module keeps; the rest stay in "my homebrew" for a future module, and a creation can be marked for a module not yet exported (owner, 2026-12-10) [A]. An imported or made module opens from the modules page into its rows, which are edited and exported again as a new version of that module (owner, 2026-12-10) [A].
- Keys: the `homebrew` routes; the collection page
- Files: ~16 (frontend/src/app/homebrew/ editors and specs, the collection page, api.ts, app.routes.ts, the menu entry, locales, frontend/e2e/homebrew.spec.ts, docs/backend/frontend.md)
- See: frontend/src/app/spells.ts
- Done when: a Playwright spec makes one row of each kind, is shown a problem and fixes it, exports two of them as a module, imports it in a fresh browser, and finds them in the compendium.
