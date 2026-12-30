#### QA_S30_12_station-crafting Verify station crafting across the page and servers
- Priority: medium
- Needs: FE_S30_11_station-crafting
- Modified: 2026-12-29
- Was: QA_S23_09_station-crafting, QA_S34_04_station-crafting
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Forge the same sword at a valid station and without one. Compare to S29. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: The grade, time spent, steel count and refusal match the vectors. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
