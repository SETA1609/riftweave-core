#### BE_S38_03_physical-matchups Resolve physical matchups through combat and attack_sequence
- Priority: medium
- Needs: GD_S38_01_damage-type-triangle, GD_S38_02_weapon-advantage-module
- Do: Read the selected cycle once per hit. For ranged attacks use the round. Exclude elemental damage and prevent a second adjustment from the guard example. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: combat and attack_sequence
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. One type adjustment appears per eligible hit. Neutral attacks match core. Cover refusal, session replay and command discovery.
