#### BE_S37_13_survival-needs Resolve survival needs through consume and rest
- Priority: medium
- Needs: GD_S37_12_survival-needs-module
- Modified: 2026-12-29
- Was: BE_S30_06_survival-needs, BE_S37_02_survival-needs
- Do: Advance both meters from elapsed time. Apply the threshold condition once and read nutrition by consumable reference. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: consume and rest
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. Meter values, remaining food and active penalties agree with the nutrition vectors. Cover refusal, session replay and command discovery.
