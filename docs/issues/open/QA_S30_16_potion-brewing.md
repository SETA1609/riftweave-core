#### QA_S30_16_potion-brewing Verify potion brewing across the page and servers
- Priority: medium
- Needs: FE_S30_15_potion-brewing
- Modified: 2026-12-29
- Was: QA_S23_13_potion-brewing, QA_S34_08_potion-brewing
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Brew and drink one healing mixture. Try a missing reagent. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: The discovered effects, duration, toxicity and remaining doses agree. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
