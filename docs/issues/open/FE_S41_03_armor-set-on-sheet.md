#### FE_S41_03_armor-set-on-sheet Equip a complete set from the inventory
- Priority: medium
- Needs: BE_S41_02_equip-armor-set, FE_S25_08_inventory-and-coins
- Modified: 2026-12-24
- Delivery: Hand the page scenario and starting save to `QA_S41_04_verify-armor-set`.
- Do: Offer a single body selection on the current character’s inventory panel. Show the returned protection and penalties. Replace and remove through the same command, leave the shield alone and display errors without changing the selection.
- Keys: Existing play sheet and inventory controls
- Files: ~10 (frontend/src/app/play-sheet/, locales, frontend/e2e/)
- See: docs/backend/frontend.md, docs/stories/S41-whole-set-armor.md
- Done when: Vitest and Playwright cover equip, swap, remove, refusal and reload over HTTP and WASM. The sheet agrees with the combat result without computing DR.
