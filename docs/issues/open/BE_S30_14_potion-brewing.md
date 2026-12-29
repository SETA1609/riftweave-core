#### BE_S30_14_potion-brewing Resolve potion brewing through craft and consume
- Priority: medium
- Needs: GD_S30_13_alchemy-module
- Modified: 2026-12-29
- Was: BE_S23_11_potion-brewing, BE_S34_06_potion-brewing
- Do: Resolve known ingredients, discovery, potency and toxicity in one brew. Keep the two effects on the resulting item. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: craft and consume
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. The discovered effects, duration, toxicity and remaining doses agree. Cover refusal, session replay and command discovery.
