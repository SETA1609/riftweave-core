#### QA_S10_12_verify-melee-tactics-module Verify core and `melee_tactics` across the servers
- Priority: high
- Needs: FE_S10_11_show-melee-tactics-module, FE_S01_24_register-page-tools
- Modified: 2026-12-29
- Delivery: Record the final comparison in the playtest report.
- Do: Run one scenario with the module absent, off, on and off again through the CLI, the page and MCP.
- Keys: `search`, `execute`
- Files: ~4 (docs/playtests/, backend/mcp/, frontend/e2e/)
- See: docs/backend/mcp.md
- Done when: Only the enabled run differs from core, and the interfaces agree.
