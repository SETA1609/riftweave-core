#### BE_S39_14_go-plays-table-module The core commands play the table module (backend)
- Priority: medium
- Needs: GD_S39_10_optional-defence-roll, GD_S39_11_result-bands-crit-doubles, GD_S39_12_milestone-levelling-turns, GD_S39_13_side-initiative-table-module
- Modified: 2026-12-29
- Was: BE_S32_16_go-plays-table-module, BE_S16_05_go-plays-table-module
- Do: Serve the rules of the table module through the command contract. Read them from data, so the core answers as before while the module is off.
- Files: backend/contract/, backend/core/, ruleset/tests/vectors/
- Done when: The rule vectors pass in Go and Python, and every core vector is unchanged with the module off.
