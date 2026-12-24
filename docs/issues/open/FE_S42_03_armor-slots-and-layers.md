#### FE_S42_03_armor-slots-and-layers Show slots and compatible layers on the sheet
- Priority: medium
- Needs: BE_S42_02_resolve-armor-layers
- Modified: 2026-12-24
- Delivery: Hand the page scenario and starting save to `QA_S42_04_verify-split-armor`.
- Do: Use the active policy returned by the command to present slot and layer choices in the existing inventory panel. Show protection, blocked combinations and module requirements for an incompatible save. Keep the whole-set view when disabled.
- Keys: Existing equipment panel and module settings
- Files: ~10 (frontend/src/app/play-sheet/, locales, frontend/e2e/)
- See: docs/backend/frontend.md, docs/stories/S42-split-armor-module.md
- Done when: Vitest and Playwright exercise core, enabled and disabled states over both transports. A rejected layer keeps the last valid loadout. Reload restores the right controls and numbers.
