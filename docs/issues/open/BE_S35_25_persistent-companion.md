#### BE_S35_25_persistent-companion Resolve persistent companion through command_summons and arena
- Priority: medium
- Needs: GD_S35_24_companions-module
- Modified: 2026-12-29
- Was: BE_S28_18_persistent-companion, BE_S35_02_persistent-companion
- Do: Store one persistent follower under its owner and restore the same identity when a new fight starts. Reject another player’s orders. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: command_summons and arena
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. One follower returns with the same owner. Dismissal removes it from the next fight. Cover refusal, session replay and command discovery.
