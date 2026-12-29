# BE_S32_10_mcp-two-tools `tools/list` shows `search` and `execute`, and nothing else (backend)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** `tools/list` answers `search` and `execute`, with or without `--dev`, a profile store, or a monster list. Every other tool stays in the server's table as a function: `search` finds it, `execute` calls it as a plan step through the same `call` method the tools used. `execute` over MCP runs `plan.Run` on the server's table and a Caller to `call`, so the held session, arena, profile, and monster functions work in a plan; a plan cannot call `execute`. `tools/call` by any other name is JSON-RPC `-32602`, `unknown tool "x": use `search` to find it, then `execute``. [A]
- **Breaking change:** a client that calls a tool by name stops working. The `mcp` docs say so. [A]
- **Tests are rewritten, not loosened:** the test helper `tool` now sends a one-step plan through `execute`, so every old case has a counterpart, and every vector runs through `execute`. Two differences, both from the plan's shape: a function's refusal comes back as a failed step holding its words (not the refusal's JSON), so the vector test checks the words are there, not the JSON; and `toolNames` became `hasFunction` (found by `search`). The two stdio tests in `cmd/riftweave` call through `execute` and read the step. [V 2026-12-16]
- **New tests:** `tools/list` is exactly two entries under 1 KB each (dev and not), the descriptions teach the loop, an old name gets the pointer, a plan cannot call `execute` or an unknown function, a held-session game plays in one plan and replays, and `search` finds the functions behind the two tools.
- **Left out:** the page tools (WebMCP, S32) and the CLI's own plan command; `BE_S32_03` follows.
- **Test change:** `hasFunction` asked `search` for 100 matches but the registry's maximum is 50; the worker clamped the limit in `search.go`, which no issue asked for, so the clamp is removed and the helper asks for 50. [V]
- **The mutex:** the Caller holds one mutex over every call, because the held session is shared; a plan's parallel waves therefore run their MCP calls one at a time. Safe, not fast; the core's own `execute` stays parallel. [A]
- **Open:** `session_replay` rewrites the held session but is not marked mutating (a registry test pins that), so a plan may order it beside a session step. [U]
