# turns.ts

Modified: 2026-12-09

The one helper that shows a time as turns (FE_S25_11). The core and the data count an effect's time in seconds, for real-time clients; a table counts turns, so a page never shows seconds. `turnsOf` is `ceil(seconds / seconds_per_turn)` (`actions/core.json`, 5), `secondsOf` is its inverse for a field a person types, and `inTurns` walks an answer or a row: a numeric `duration` becomes `turns`, an instant one (1 second) reads `duration: instant`, and `seconds_left` becomes `turns_left`. A `duration` that is a word (`turns`, `permanent`) stays.

Every page that shows an answer or a row of the core goes through `inTurns`; what a page sends stays as the command takes it (`consume` takes `turns`, the spell editor stores seconds). [A]
