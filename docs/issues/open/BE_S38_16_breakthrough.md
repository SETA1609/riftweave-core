#### BE_S38_16_breakthrough Resolve breakthrough through progression
- Priority: medium
- Needs: GD_S38_15_breakthrough-advancement-module
- Modified: 2026-12-29
- Was: BE_S31_04_breakthrough, BE_S15_10_breakthrough
- Do: Resolve the optional breakthrough trigger and its modifiers once for the saved actor. Keep ordinary level costs intact. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: progression
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. The benefit occurs once, and disabling the module restores the ordinary level-up. Cover refusal, session replay and command discovery.
