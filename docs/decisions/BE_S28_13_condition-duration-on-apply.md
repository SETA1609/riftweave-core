# BE_S28_13_condition-duration-on-apply A condition holds its duration from the moment it is applied

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** the `conditions` apply event takes `duration` and `count`; `conditions` and `rest` carry and answer a `held` object (`{ key: { duration, count } }`); `rest` clears by `held` and reads its `conditions` list only as an override. The Python reference and the Go core agree. [V 2026-12-09, `run_tests.py` 42 files, `go test ./...`, complexity and literal gates, `validate.py`]
  - **A separate `held` object, not a change to `conditions`:** `conditions` stays `{ key: stacks }`, so every existing caller and vector is unchanged; a new field is additive. [A]
  - **No duration means `permanent`:** the issue said "a duration the effect's own data names, else permanent", and no effect names one (`default_duration_type` is a fortify stacking rule). [V 2026-12-09]
  - **Count rules are errors, not clamps:** `turns` and `uses` need a count, the others refuse one, an unknown duration is refused.
  - **A reapplied condition keeps its duration** unless the new event names one. [A]
- **Open:** turns are not counted down by any command yet, so `count` is carried, not decremented (the pass-turn command is the place, a later issue). [U] The web app still sends a `conditions` list from its Status card; moving that select into the conditions panel is a frontend issue.
