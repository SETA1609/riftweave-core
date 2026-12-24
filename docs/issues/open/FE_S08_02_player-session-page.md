#### FE_S08_02_player-session-page A player's own session: level up, perks, spells, and crafting (frontend)
- Priority: low
- Needs: BE_S08_24_player-level-up-options, BE_S08_25_player-perk-list, BE_S08_26_player-spell-list, APP-27, APP-30
- Was: APP-31
- Do: Frontend half, split by role on 2026-11-18 (PO_S00_01_issue-splitting-by-role): the Angular screens of `BE_S08_01_player-session-cli` and their UX, over the same commands and session steps, built from the shared components (docs/backend/frontend.md#conventions). The behaviour, the keys, and the rules are specified in `BE_S08_01_player-session-cli`; this issue adds no contract or core change. Since the split of `BE_S08_01` (2026-12-04) its areas are `BE_S08_24` to `BE_S08_26`; FE_S08_29 owns the crafting view.
- Keys: the frontend screen and its route; no new contract keys
- Files: to split when started (frontend/src/app/play/character/)
- See: docs/issues/open/BE_S08_01_player-session-cli.md
- Modified: 2026-12-04
- Done when: Level up, choose a perk and learn a spell on the page. Match the options and resulting character to the session commands over HTTP, WASM and MCP. Verify the saved session replays.
