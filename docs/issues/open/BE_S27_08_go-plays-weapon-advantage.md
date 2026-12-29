#### BE_S27_08_go-plays-weapon-advantage The core commands play weapon advantage (backend)
- Priority: medium
- Needs: GD_S27_07_weapon-advantage-module
- Modified: 2026-12-28
- Was: BE_S39_02_go-plays-weapon-advantage
- Do: Serve the rules of weapon advantage through the command contract. Read them from data, so the core answers as before while the module is off.
- Files: backend/contract/, backend/core/, ruleset/tests/vectors/
- Done when: The rule vectors pass in Go and Python, and every core vector is unchanged with the module off.
