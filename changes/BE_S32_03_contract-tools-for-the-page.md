### BE_S32_03_contract-tools-for-the-page The registry and its two tools, for the page as well as the MCP server
- Added: `registry.Listed` builds the two tool definitions (`search`, `execute`, with annotations) from the contract once; the stdio MCP server lists them and `GET /v1/tools` serves the same value to the page.
- Changed: over stdio, `search` answers a contract function with the same summary and docs as the core's `search` command.
