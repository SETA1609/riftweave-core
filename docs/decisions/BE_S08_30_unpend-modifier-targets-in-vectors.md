# BE_S08_30_unpend-modifier-targets-in-vectors The modifier targets the perk-list vector applies are no longer pending

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** remove `pending` from `medicine_healing`, `skill_point_pool`, and `tag_skills`; a golden vector now holds the implementations to them, which is what the flag waits for (`docs/core/modifier.md#pending`). No vector or rule changes. [V 2026-12-10, `validate.py`: 58 of 58 files]
- **Decision:** regenerate `docs/backend/contract-diagram.md` from the contract; it adds the game log's `log_entry` and the `session` fields `log_filter` and `entries`. [V 2026-12-10, `run_tests.py`: 46 of 46 test files; 43 of 46 on `development` before]
- **Risk:** each of BE_S08_25 and BE_S30_01 passed CI alone; a branch that adds vectors or contract fields is not re-checked against what merged before it. Out of scope here.
- **Not here:** the Frontend workflow on `development` fails on and off in different specs (`if-module`, `condition-name`, `storage`), with a saved language or module from one spec file leaking into another; it does not reproduce locally. A separate issue.
