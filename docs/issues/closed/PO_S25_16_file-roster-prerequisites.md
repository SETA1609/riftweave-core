#### PO_S25_16_file-roster-prerequisites File what the roster needs: race and background on the actor, and a profile write
- Merged: #632, 2026-12-12
- Priority: high
- Needs: —
- Modified: 2026-12-12
- Do: starting FE_S25_06 found two gaps: a stored actor has no `race` or `background`, so the roster's race filter and card have nothing to read, and the web app's character store cannot write the profile. File `BE_S25_14_race-and-background-on-the-stored-actor` and `FE_S25_15_profile-store-write`, and put them in `Needs` of FE_S25_06 and FE_S25_07.
- Keys: none
- Files: ~8 (docs/issues/open/BE_S25_14_race-and-background-on-the-stored-actor.md, FE_S25_15_profile-store-write.md, FE_S25_06, FE_S25_07, this issue, docs/stories/S25-*.md, docs/decisions/PO_S25_16_file-roster-prerequisites.md, changes/PO_S25_16_file-roster-prerequisites.md)
- See: docs/issues/open/FE_S25_06_character-roster-page.md
- Done when: both issues are filed and FE_S25_06 and FE_S25_07 need them.
