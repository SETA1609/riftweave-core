#### QA_S39_16_verify-table-module Verify the table module across the page and servers
- Priority: medium
- Needs: FE_S39_15_show-table-module
- Modified: 2026-12-29
- Was: QA_S32_18_verify-table-module, QA_S16_07_verify-table-module
- Do: Run the story’s Check it steps from one starting save: module absent, enabled and disabled again, by page, HTTP and MCP.
- Files: docs/playtests/, frontend/e2e/
- Done when: The report records the inputs and results, and a mismatch has a filed fix.
