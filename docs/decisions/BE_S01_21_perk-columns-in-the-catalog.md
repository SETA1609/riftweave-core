# BE_S01_21_perk-columns-in-the-catalog The perk table shows a perk's level and what it changes

Date: 2026-12-19
Modified: 2026-12-23

- **Decision:** the `features` table gets the columns `prerequisite.level` ("Level") and `changes` ("Changes"). `changes` is computed in `backend/internal/catalog/changes.go` when the table is built: the `target` of each modifier, then the key of each unlock (the part of its ref after the last `/`), each word once, in the data's order; an empty list when there are none. Display only. [V 2026-12-19, `go test ./...`, `validate.py` 65/65, `run_tests.py` 64/64]
- **Filters and sort** needed no change: a dotted path, a range, and "equals one item of a list" already existed. Tests pin a level filter of 5 to 10 sorted by level, and a filter of `changes` on `heavy_swing` and on `hp`. [V 2026-12-19]
- **Differences from the issue:** the issue asks for a vector in Python and Go. `catalog` has no Python reference and no vector file, so the cases are Go tests (`changes_test.go`). The `rider` of a perk is not in `changes`: the issue lists modifiers, then unlocks, and no perk in the data has a rider that is not also an unlock [U, not checked for every perk]. The unlock word drops its category (`core:stance/phalanx` shows `phalanx`), so a stance and a maneuver of one key would look alike [A].
- **Open:** a perk with several modifiers on one target shows it once, so the column does not say how many; the compendium reads the row for that.
