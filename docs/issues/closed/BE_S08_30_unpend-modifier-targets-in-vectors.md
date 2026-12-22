#### BE_S08_30_unpend-modifier-targets-in-vectors The modifier targets the perk-list vector applies are no longer pending, and the contract diagram has the game log
- Merged: #602, 2026-12-10
- Priority: high
- Needs: BE_S08_25_player-perk-list, BE_S30_01_game-log
- Modified: 2026-12-10
- Do: Validate Ruleset has failed on `development` since BE_S08_25 (#597). Each branch passed on its own; together they fail.
  - **Pending flags:** the perk-list vector (`list_perks.json`) is the first golden vector to apply modifiers to `medicine_healing`, `skill_point_pool`, and `tag_skills`, which `modifier_targets/core.json` still marks `pending: true`. `validate.py` fails a pending target a vector uses (`docs/core/modifier.md#pending`). Remove the three flags.
  - **Contract diagram:** `docs/backend/contract-diagram.md` predates the game log (BE_S30_01: `log_entry`, `session` `log_filter` and `entries`), so `test_contract_diagram.py` fails. Regenerate it with `contract_diagram.py --write`.
- Files: 6 (ruleset/data/modifier_targets/core.json, docs/backend/contract-diagram.md, the story row, this issue, the decision, the changelog fragment)
- Done when: `validate.py` and `run_tests.py` pass on the branch rebased onto `development`.
