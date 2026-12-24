#### QA_S42_04_verify-split-armor Verify split armor and the return to core
- Priority: medium
- Needs: FE_S42_03_armor-slots-and-layers, FE_S32_05_register-page-tools
- Modified: 2026-12-24
- Delivery: Record the final HTTP and MCP comparison in the story’s playtest report.
- Do: Run S42 on a fresh install with unspecified settings, then repeat from the same actor with the module absent, disabled, enabled and disabled again. Compare a legal mix, a duplicate layer, a mixed set and pieces, separate shield DR and a save whose required module is missing. Use the [delivery checks](../../../ROADMAP.md#feature-delivery). Record the input, seed, active modules, search pattern, execute plan, HTTP request, page result and replay in the QA report.
- Keys: `search`, `execute`, `session`, `POST /v1/commands/{command}`
- Files: ~6 (docs/playtests/, backend/mcp/, backend/cmd/riftweave-server/, frontend/e2e/)
- See: docs/backend/mcp.md, docs/backend/api.md, docs/backend/plan.md
- Done when: The module changes only the specified outcomes. Errors preserve state and the original core fixture still matches S41 after disabling. A mismatch blocks completion and gets a regression test.
