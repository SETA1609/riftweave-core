#### FE_S25_18_play-pages-start-from-the-profile The sheet, the attack form, the playthrough, and a new session start from the profile (frontend)
- Priority: high
- Needs: FE_S25_07_current-character-profile-page, GD_S25_17_play-as-the-profile-rules
- Modified: 2026-12-16
- Do: the playing half of `FE_S25_07` (split 2026-12-16, PO_S00_14): these pages start from the profile's character without asking which one, as `GD_S25_17` says; with no profile a play page asks the player to pick one from the roster or make a new one, and goes back where it was after. The Playwright spec is the first commit.
  - **Blocked by (stories):** S25 (`FE_S25_07`, `GD_S25_17`) and S08 (`FE_S08_16` action menu and the play pages it touches). `FE_S25_13` (drop the Quick sheet) is also waiting on S25.
- Keys: the profile guard on the play routes
- Files: ~10 (frontend/src/app/sheet.ts, attack.ts, playthrough.ts, a route guard and its spec, frontend/e2e/profile.spec.ts, frontend/src/locales/*.json, docs/decisions/FE_S25_18_play-pages-start-from-the-profile.md, changes/FE_S25_18_play-pages-start-from-the-profile.md, this issue)
- See: docs/issues/open/GD_S25_17_play-as-the-profile-rules.md
- Done when: a Playwright spec makes a character, plays as it from the end of the flow, opens the attack form and the sheet with it, and with no profile is asked to pick one and returns to the page.
