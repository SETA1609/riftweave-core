# BE_S25_10_session-derived-with-creation-perks A session's `derived` counts a creation perk's modifiers, like the check and the stored resources (backend)

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** a stored character's `resources` never pass the `derived` maximum a session reports, for a creation perk, a racial trait, and a starting perk; the check, the finish, and the session agree. [V 2026-12-09, `TestEveryKindOfPerkKeepsTheCheckTheFinishAndTheSessionInAgreement`, `go test ./...`, `run_tests.py`]
  - **The cause, by kind:** a creation perk and a racial trait already agreed (BE_S25_09 counts them in the session's `derived`, and the test for `gifted` passes). The starting perk did not: the check computed `derived` before the starting perks were taken, so `finish` stored hp 91 while the session, which emits every held perk, reported 106 (Hardened Hide, +15).
  - **The fix:** `creation.check` computes `derived` after the starting perks, counting each taken perk's modifiers at rank 1 (`derivedWithStartingPerks`); the Python reference does the same, from the stored attributes as Go does. The session was right; `finish` stored the check's `derived`, which was short. [V 2026-12-09]
- **Differences from the issue:** the issue guessed the session's `derived` was wrong (hp 75 against 83); by this branch BE_S25_09 had fixed that for `gifted`. The vector is a `creation` check, since a session is not a kernel function with a Python runner; the Go test runs the finish-to-session chain for all three kinds.
- **Open:** the check's `attributes` sheet still leaves a starting perk's attribute modifiers out, because the perk is checked against the sheet before it. [A]
