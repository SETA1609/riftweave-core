#### QA_S09_18_verify-module-choice Verify that only chosen modules change play
- Priority: high
- Needs: FE_S09_17_choose-full-or-beginner, FE_S01_24_register-page-tools
- Modified: 2026-12-29
- Delivery: Record the final comparison in the playtest report.
- Do: Run one action with the full preset, the beginner preset and one module removed, through the CLI, the page and MCP.
- Keys: `search`, `execute`
- Files: ~3 (docs/playtests/, backend/mcp/, frontend/e2e/)
- See: docs/backend/mcp.md
- Done when: All three interfaces agree in each configuration and only the chosen modules change a result.
