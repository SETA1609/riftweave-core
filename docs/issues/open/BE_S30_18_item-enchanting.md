#### BE_S30_18_item-enchanting Resolve item enchanting through craft and catalog
- Priority: medium
- Needs: GD_S30_17_enchanting-module
- Modified: 2026-12-29
- Was: BE_S23_15_item-enchanting, BE_S34_10_item-enchanting
- Do: Apply an eligible enchantment or make a stock-spell item. Reject a full slot or a custom spell on a fixed recipe. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: craft and catalog
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. The slot count, spell reference, remaining uses and refusal agree. Cover refusal, session replay and command discovery.
