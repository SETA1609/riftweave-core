#### QA_S35_27_persistent-companion Verify persistent companion across the page and servers
- Priority: medium
- Needs: FE_S35_26_persistent-companion
- Modified: 2026-12-29
- Was: QA_S28_20_persistent-companion, QA_S35_04_persistent-companion
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Recruit once, command, reload and fight again. Attempt an order from another owner. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: One follower returns with the same owner. Dismissal removes it from the next fight. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
