#### BE_S33_16_physical-matchups Resolve physical matchups through combat and attack_sequence
- Priority: medium
- Needs: GD_S33_15_damage-type-triangle
- Modified: 2026-12-29
- Was: BE_S26_03_physical-matchups, BE_S38_03_physical-matchups
- Do: Read the selected cycle once per hit. For ranged attacks use the round. Exclude elemental damage.
- Keys: combat and attack_sequence
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. One type adjustment appears per eligible hit. Neutral attacks match core. Cover refusal, session replay and command discovery.
