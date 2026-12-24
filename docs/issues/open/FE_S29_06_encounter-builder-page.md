#### FE_S29_06_encounter-builder-page The encounter builder: pick monsters, see the difficulty, save, and run (frontend)
- Priority: medium
- Needs: BE_S29_05_saved-encounters
- Modified: 2026-12-06
- Delivery: Use identical party levels and monsters to compare difficulty and the starting turn order with encounter. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: A GM picks monsters from the bestiary with counts, sees the difficulty change for the current party as they add each one, saves the encounter by name, and starts it in the encounter tracker; saved encounters list beside saved characters.
- Keys: the `play/encounter_builder` route
- Files: ~10 (frontend/src/app/encounter-builder/ components and specs, api.ts, app.routes.ts, the menu entry, locales, frontend/e2e/encounter-builder.spec.ts, docs/backend/frontend.md)
- See: frontend/src/app/encounter, frontend/src/app/bestiary
- Done when: a Playwright spec builds an encounter of two kinds of monster, sees its difficulty for a party, saves it, reloads, and starts it in the tracker.
