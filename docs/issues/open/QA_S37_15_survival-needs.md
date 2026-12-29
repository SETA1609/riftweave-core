#### QA_S37_15_survival-needs Verify survival needs across the page and servers
- Priority: medium
- Needs: FE_S37_14_survival-needs
- Modified: 2026-12-29
- Was: QA_S30_08_survival-needs, QA_S37_04_survival-needs
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Start below a threshold. Rest across it, eat, drink and try to eat in combat. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: Meter values, remaining food and active penalties agree with the nutrition vectors. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
