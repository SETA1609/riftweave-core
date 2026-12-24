#### QA_S41_04_verify-armor-set Verify one armor set across the sheet and servers
- Priority: medium
- Needs: FE_S41_03_armor-set-on-sheet, FE_S08_34_arena-page, FE_S32_05_register-page-tools
- Modified: 2026-12-24
- Delivery: Record the final HTTP and MCP comparison in the story’s playtest report.
- Do: Run the S41 combat scenario with identical starting actors through the CLI, sheet, arena, HTTP, stdio MCP and browser tools. Discover the command and execute the same session steps with a fixed roll. Use the [delivery checks](../../../ROADMAP.md#feature-delivery). Record the input, seed, active modules, search pattern, execute plan, HTTP request, page result and replay in the QA report.
- Keys: `search`, `execute`, `session`, `POST /v1/commands/{command}`
- Files: ~6 (docs/playtests/, backend/mcp/, backend/cmd/riftweave-server/, frontend/e2e/)
- See: docs/backend/mcp.md, docs/backend/api.md, docs/backend/plan.md
- Done when: The saved loadout, armor DR, shield DR, damage and refusal match the vectors. A legacy save replays as specified. A mismatch blocks completion and gets a regression test.
