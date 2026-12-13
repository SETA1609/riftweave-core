### BE_S20_08_templates-on-a-character-cli Take on and remove a template on a saved character (backend)
- Added: the `character_template` command, `take` and `remove`, in Python and Go, through the agent CLI, HTTP, WebAssembly, and its MCP tool: the GM grants a template, a player takes one only outside the rules, and one per family always holds.
- Added: `character_template` as a session step: it reads the actor's held templates and writes them back, so the sheet shows the template while it is held and the sheet before once it comes off.
