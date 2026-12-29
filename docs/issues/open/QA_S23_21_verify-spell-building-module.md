#### QA_S23_21_verify-spell-building-module Verify core and `spell_building` across the servers
- Priority: high
- Needs: FE_S23_20_show-spell-building-module, FE_S01_24_register-page-tools
- Modified: 2026-12-29
- Delivery: Record the final comparison in the playtest report.
- Do: Run one scenario with the module absent, off, on and off again through the CLI, the page and MCP.
- Keys: `search`, `execute`
- Files: ~4 (docs/playtests/, backend/mcp/, frontend/e2e/)
- See: docs/backend/mcp.md
- Done when: Only the enabled run differs from core, and the interfaces agree.
