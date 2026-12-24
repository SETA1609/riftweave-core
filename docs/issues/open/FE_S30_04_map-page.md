#### FE_S30_04_map-page The map page: tokens, fog, and templates (frontend)
- Priority: medium
- Needs: BE_S30_03_map-state, FE_S10_06_battle-grid-page
- Modified: 2026-12-06
- Delivery: Check that a token move survives replay and a hidden token stays hidden from players. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: The GM loads a map image, places tokens from the encounter, reveals fog by drawing, and drops an area template whose actors go to the area roll; tokens show HP, AC, and conditions, the current turn is highlighted, and a ping shows for everyone; players see only revealed cells and move their own token. Works on a TV or a projector for a table in one room.
- Keys: the `play/map` route
- Files: ~14 (frontend/src/app/map/ components and specs, api.ts, app.routes.ts, the menu entry, locales, frontend/e2e/map.spec.ts, docs/backend/frontend.md)
- See: docs/backend/maps.md
- Done when: a Playwright spec loads a map, places two tokens from an encounter, reveals fog, drops a burst over one token and starts its area roll, and a second browser in the room sees only the revealed cells.
