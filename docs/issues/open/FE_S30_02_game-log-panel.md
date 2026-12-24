#### FE_S30_02_game-log-panel The game log panel, shared with the table (frontend)
- Priority: high
- Needs: BE_S30_01_game-log, FE_S10_02_room-log-client
- Modified: 2026-12-06
- Delivery: Compare a displayed roll to the session log and replay, including the order of steps. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: A panel beside every play page lists the game log newest first, with each roll's dice, target, and outcome; a roll made on the sheet, a stat block, or the encounter tracker appears in it at once; in a room every player's and the GM's entries appear for all, and the GM may roll hidden.
- Keys: `rw-game-log`
- Files: ~10 (frontend/src/app/ui/game-log.* and spec, the shell, the play pages, locales, frontend/e2e/game-log.spec.ts, docs/backend/frontend.md)
- See: docs/backend/sessions.md
- Done when: a Playwright spec rolls from the sheet and from the tracker and sees both in the panel; with two browsers in one room each sees the other's roll, and not the GM's hidden one.
