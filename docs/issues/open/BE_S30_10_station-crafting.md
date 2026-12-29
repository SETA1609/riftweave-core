#### BE_S30_10_station-crafting Resolve station crafting through craft_preview and craft
- Priority: medium
- Needs: GD_S30_09_crafting-module
- Modified: 2026-12-29
- Was: BE_S23_07_station-crafting, BE_S34_02_station-crafting
- Do: Read the station, time and quality formula from the enabled recipe policy. Reject an absent station before spending ingredients. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: craft_preview and craft
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. The grade, time spent, steel count and refusal match the vectors. Cover refusal, session replay and command discovery.
