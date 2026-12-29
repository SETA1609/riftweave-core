#### BE_S32_16_go-plays-table-module The core commands play the table module (backend)
- Priority: medium
- Needs: GD_S32_12_optional-defence-roll, GD_S32_13_result-bands-crit-doubles, GD_S32_14_milestone-levelling-turns, GD_S32_15_side-initiative-table-module
- Modified: 2026-12-28
- Was: BE_S16_05_go-plays-table-module
- Do: Serve the rules of the table module through the command contract. Read them from data, so the core answers as before while the module is off.
- Files: backend/contract/, backend/core/, ruleset/tests/vectors/
- Done when: The rule vectors pass in Go and Python, and every core vector is unchanged with the module off.
