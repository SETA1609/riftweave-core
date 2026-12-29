#### QA_S26_09_verify-full-skills-module Verify core and `full_skills` across the servers
- Priority: high
- Needs: FE_S26_08_show-full-skills-module, FE_S01_24_register-page-tools
- Modified: 2026-12-29
- Delivery: Record the final comparison in the playtest report.
- Do: Run one scenario with the module absent, off, on and off again through the CLI, the page and MCP.
- Keys: `search`, `execute`
- Files: ~4 (docs/playtests/, backend/mcp/, frontend/e2e/)
- See: docs/backend/mcp.md
- Done when: Only the enabled run differs from core, and the interfaces agree.
