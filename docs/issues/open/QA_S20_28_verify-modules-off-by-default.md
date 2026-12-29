#### QA_S20_28_verify-modules-off-by-default Verify that only chosen modules change play
- Priority: high
- Needs: FE_S20_27_choose-modules, FE_S01_24_register-page-tools
- Modified: 2026-12-29
- Delivery: Record the final comparison in the playtest report.
- Do: Run one action with no settings, with a module chosen and with it removed again, through the CLI, the page and MCP.
- Keys: `search`, `execute`
- Files: ~3 (docs/playtests/, backend/mcp/, frontend/e2e/)
- See: docs/backend/mcp.md
- Done when: All three interfaces agree in each configuration and only the chosen module changes a result.
