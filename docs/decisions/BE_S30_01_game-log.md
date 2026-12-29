# BE_S30_01_game-log The game log: a readable line for every roll and step (backend)

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** the log replays the session to read each step's result, since the session keeps only the inputs; it stores nothing. [V 2026-12-10, `TestReadingTheLogChangesNothing`]
- **Decision:** an entry carries a locale key (`log.<kind>.<outcome>`) and its values, not a sentence: the Go core has no locale catalogs yet (BE_S11_05), so a client words it. [A]
- **Decision:** who acted is `actor` (the session's own), `opponent` (a combat step played as defender), `gm` (an encounter's start), or the combatant id whose turn ended; the stored actor has no name. [A]
- **Differences from the issue:**
  - The vectors are `ruleset/tests/session_log.json`, outside `ruleset/tests/vectors/`: that folder is run by the Python reference too, which has no `session`. They run in Go only, as BE_S08_27's did. [V 2026-12-10]
  - `frontend/src/api/openapi.d.ts` is regenerated, with only the session changes.
- **Built with:** the test-first flow: contract, stub, and vectors first, two Haiku attempts against them. One vector was wrong (a first, failed cast leaves 37 mana, not 32) and was fixed before the second attempt.
- **Open:** combat entries do not name the target, since a combat step carries no defender id. [U]
