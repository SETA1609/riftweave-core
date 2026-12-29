# GD_S25_17_play-as-the-profile-rules How play starts from the profile and writes back to the character

Date: 2026-12-27
Modified: 2026-12-28

- **Decision (owner, 2026-12-27):** a play page resumes the character's latest saved game, with **New game** beside it, and asks when the character changed since that game.
- **Decision (from FE_S25_19 and FE_S25_18):** the character is written when the player saves, a stale revision is refused, and a play page with no profile asks for one and returns.
- **Decision:** the link (character `id` and `revision`) lives in the save's header, not in the session, so neither the contract nor the backup file changes. [A]
- **Cost:** a game restored from a backup file has lost its link and is not written back. Carrying the link in the session needs a `BE` issue.
- **No new vector:** the only number is the revision rising by one, which the character file rules already state ([files.md](../backend/files.md#the-character-list)).
