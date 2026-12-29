#### QA_S29_15_mounted-movement Verify mounted movement across the page and servers
- Priority: medium
- Needs: FE_S29_14_mounted-movement
- Modified: 2026-12-28
- Was: QA_S36_04_mounted-movement
- Do: Repeat the core fixture with the module absent, enabled and disabled again. Ride to the last legal square, try one beyond and dismount. Reuse the same input and rolls from the page over HTTP and WASM, then call the command over HTTP and stdio MCP via `search` and `execute`. Check WebMCP where supported.
- Files: docs/playtests/, frontend/e2e/, backend/mcp/, backend/cmd/riftweave-server/
- Done when: Distance, AP and final squares agree with the movement vector. Record the fixture, plan and observed results. Verify a refused operation leaves state intact.
