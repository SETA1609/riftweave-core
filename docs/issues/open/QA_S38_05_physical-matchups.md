#### QA_S38_05_physical-matchups Verify physical matchups across the page and servers
- Priority: medium
- Needs: FE_S38_04_physical-matchups
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Try an advantage, its inverse, a tie and a neutral elemental round against one target. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: One type adjustment appears per eligible hit. Neutral attacks match core. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
