#### FE_S13_13_player-session-page Advance the saved character in the player session
- Priority: low
- Needs: BE_S08_24_player-level-up-options, BE_S08_25_player-perk-list, BE_S08_26_player-spell-list, APP-27, APP-30
- Modified: 2026-12-29
- Was: FE_S10_08_player-session-page, FE_S08_02_player-session-page, APP-31
- Do: Use the level, perk and spell options from BE_S08_24 to BE_S08_26. Spend one level, try an ineligible choice and reload. Keep recipe selection in S29.
- Keys: the frontend screen and its route; no new contract keys
- Files: frontend/src/app/play-sheet/, frontend/e2e/, locales
- See: docs/backend/sessions.md, backend/contract/progression.json
- Done when: Compare a legal level-up and a refused choice over the page, HTTP and MCP search and execute. Record the starting save, learned spell, perk and remaining points as the core fixture for S38.
