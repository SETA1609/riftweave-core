### BE_S32_10_mcp-two-tools `tools/list` shows `search` and `execute`, and nothing else (backend)
- Changed: the MCP server lists two tools, `search` and `execute`; the other tools are functions run through `execute`, and calling one by name is an unknown tool with a pointer. This breaks clients that call a tool by name.
