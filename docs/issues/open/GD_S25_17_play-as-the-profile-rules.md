#### GD_S25_17_play-as-the-profile-rules How play starts from the profile and writes back to the character (rules)
- Priority: high
- Needs: BE_S25_04_current-character-profile, FE_S25_15_profile-store-write
- Modified: 2026-12-16
- Do: split out of `FE_S25_07` (2026-12-16, PO_S00_14): the play pages run on a saved game today (`saves.current()`), and the profile is a separate record (`characters.current`). Write in `docs/backend/sessions.md` and `docs/core/state.md` (or the doc that holds the stored actor): **(1)** what "play as the profile" starts: a new session from the profile's stored actor, or the saved game that character last had, and what the player is asked when both exist; **(2)** what a session writes back (the actor's level, pools, inventory) and when (on save, on a step), with the new `revision` and `changed_by`; **(3)** what two devices or two tabs do when the character's revision moved (refuse and name it, as `BE_S25_14` does for a stale write); **(4)** what a play page with no profile does, and how it returns to where it was.
  - **Blocked by (stories):** S25 (`BE_S25_04`, `FE_S25_15`, both done) and S08 (the session model it writes into). It blocks `FE_S25_07`, `FE_S25_18`, `FE_S25_19`, and `FE_S25_08` (inventory).
- Keys: the start and the write-back of a profile session, in `docs/backend/sessions.md`
- Files: ~5 (docs/backend/sessions.md, docs/core/state.md, docs/decisions/GD_S25_17_play-as-the-profile-rules.md, changes/GD_S25_17_play-as-the-profile-rules.md, this issue)
- See: docs/issues/open/FE_S25_07_current-character-profile-page.md, docs/backend/files.md#the-character-list
- Done when: the four questions above are answered in the docs, with a sequence of calls for a character made, played, saved, and played again; a core vector pins any write-back rule that is a number.
