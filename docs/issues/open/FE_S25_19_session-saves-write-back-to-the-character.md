#### FE_S25_19_session-saves-write-back-to-the-character A session's changes are written back to the profile's character (frontend)
- Priority: medium
- Needs: FE_S25_18_play-pages-start-from-the-profile
- Modified: 2026-12-16
- Do: the write-back half of `FE_S25_07` (split 2026-12-16, PO_S00_14): when the player saves, the session's changes go to the character with a new `revision`, as `GD_S25_17` says, and a stale revision is refused with words.
  - **Blocked by (stories):** S25 (`FE_S25_18`, `GD_S25_17`) and S27 (browser storage, `FE_S27_03` the append-only save log, done).
- Keys: the write-back from a session to `CharacterStore`
- Files: ~8 (frontend/src/app/characters.ts and saves.ts and their specs, frontend/e2e/profile.spec.ts, docs/backend/frontend.md, docs/decisions/FE_S25_19_session-saves-write-back-to-the-character.md, changes/FE_S25_19_session-saves-write-back-to-the-character.md, this issue)
- See: docs/issues/open/GD_S25_17_play-as-the-profile-rules.md
- Done when: a Playwright spec plays a character, saves, reloads, and finds the change on the character in the roster with the revision one higher; a second tab with the older revision is refused.
