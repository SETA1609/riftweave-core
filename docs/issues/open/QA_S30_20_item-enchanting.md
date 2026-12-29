#### QA_S30_20_item-enchanting Verify item enchanting across the page and servers
- Priority: medium
- Needs: FE_S30_19_item-enchanting
- Modified: 2026-12-29
- Was: QA_S23_17_item-enchanting, QA_S34_12_item-enchanting
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Enchant one eligible item and try to enchant a full one. Reload a wand after use. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: The slot count, spell reference, remaining uses and refusal agree. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
