#### BE_S36_18_mounted-movement Resolve mounted movement through actions and arena
- Priority: medium
- Needs: GD_S36_17_mounts-vehicles-ships-module
- Modified: 2026-12-29
- Was: BE_S29_13_mounted-movement, BE_S36_02_mounted-movement
- Do: Resolve the rider and mount as one move and charge the rider exactly once. Reject an occupied destination. Read the active policy from the module registry. Keep the core response unchanged when disabled.
- Keys: actions and arena
- Files: backend/contract/, backend/core/, backend/internal/, ruleset/tests/vectors/, frontend/src/api/
- Done when: Run the rule fixtures in Go and Python. Results must agree. Distance, AP and final squares agree with the movement vector. Cover refusal, session replay and command discovery.
