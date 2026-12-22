#### FE_S08_29_craft-preview-page See what a craft is expected to give (frontend)
- Priority: low
- Needs: BE_S08_28_craft-preview-command, FE_S08_04_item-lookup-page
- Was: split from FE_S08_04_item-lookup-page (APP-32)
- Modified: 2026-12-04
- Do: The expected crafting view split from `FE_S08_04`: pick a recipe, a base, and a material, and show the resulting item and its odds as `craft_preview` returns them, with the shared components (docs/backend/frontend.md#conventions). No rule in the page.
- Keys: the frontend view and its route; no new contract keys
- Files: ~10 (frontend/src/app/items/, app.routes.ts, locales, an end-to-end spec)
- See: docs/issues/open/BE_S08_28_craft-preview-command.md
- Done when: a recipe previewed in the page shows the command's item and odds; the Vitest and Playwright specs pass over both transports.
