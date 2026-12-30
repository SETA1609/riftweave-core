#### QA_S38_18_breakthrough Verify breakthrough across the page and servers
- Priority: medium
- Needs: FE_S38_17_breakthrough
- Modified: 2026-12-29
- Was: QA_S31_06_breakthrough, QA_S15_12_breakthrough
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Advance just below and exactly at a threshold. Try to take the same benefit twice. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: The benefit occurs once, and disabling the module restores the ordinary level-up. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
