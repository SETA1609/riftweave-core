#### QA_S08_46_verify-basic-craft Verify the basic craft across the page and servers
- Priority: medium
- Needs: FE_S08_29_craft-preview-page, FE_S32_05_register-page-tools
- Modified: 2026-12-24
- Delivery: Record the final HTTP and MCP comparison in the story’s playtest report.
- Do: Preview the S08 recipe, craft from the same starting inventory and replay the log. Repeat with a missing ingredient and a failed roll. Use core alone. Use the [delivery checks](../../../ROADMAP.md#feature-delivery). Record the input, seed, active modules, search pattern, execute plan, HTTP request, page result and replay in the QA report.
- Keys: `search`, `execute`, `session`, `POST /v1/commands/{command}`
- Files: ~6 (docs/playtests/, backend/mcp/, backend/cmd/riftweave-server/, frontend/e2e/)
- See: docs/backend/mcp.md, docs/backend/api.md, docs/backend/plan.md
- Done when: The preview spends nothing. The roll, resulting inventory and refusals match the rule vectors everywhere. A mismatch blocks completion and gets a regression test.
