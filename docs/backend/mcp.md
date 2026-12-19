# MCP server

Modified: 2026-12-16

`riftweave mcp` is a third front end in the same binary (APP-09): a [Model Context
Protocol](https://modelcontextprotocol.io) server on stdio, for an agent in an MCP client. Like
the agent CLI and the HTTP API, it parses, calls `core.Run`, and formats; it holds no rule
([README.md](README.md)).

```
riftweave [--data <dir>] [--dev] mcp
```

The client starts the binary and talks JSON-RPC 2.0 on its stdin and stdout, one message per
line. Nothing else is written to stdout; a log line goes to stderr. [V 2026-11-12, `go test ./mcp`]

## Messages

| Method | Answer |
| --- | --- |
| `initialize` | the protocol version (the client's, when the server speaks it, else the newest it speaks), `capabilities.tools`, and `serverInfo` |
| `notifications/initialized` | none (a notification) |
| `ping` | `{}` |
| `tools/list` | two tools, `search` and `execute`, with or without `--dev` ([Two tools](#two-tools)) |
| `tools/call` | `search` or `execute` only; the tool's result as one `text` content block holding the JSON, and the same JSON as `structuredContent`; a rule error is a result with `isError: true` and the `{"error": ...}` JSON |

An unknown method is JSON-RPC error `-32601`, a line that is not JSON `-32700`, and arguments that
are not a JSON object `-32602`. Bad input to a command (an unknown field, a wrong type) is a tool
result with `isError: true`, as a rule error is, so the agent reads why. [A]

## Two tools

An agent that connects sees **two tools** (BE_S32_10, story S32): `search` finds a function, `execute` runs a [plan](plan.md) of calls to functions. Every other tool below is a **function** behind them: it keeps its name, input, and result, and is found by `search` and called as a plan step, so `{"steps":[{"id":"s","call":"session_step","input":{"step":{...}}}]}` does what `tools/call session_step` did. Each listed description is under 1 KB and teaches the loop: `search`'s says to match a function, read its schema, then call it through `execute`; `execute`'s says what a plan is, how `$ref` passes a result on, and gives a three-step example.

`tools/call` on any other name is JSON-RPC error `-32602`, `unknown tool "x": use `search` to find it, then `execute``. **This breaks a client that calls a tool by name.** [A] The held session, arena, profile, and monster functions run in one plan in plan order (they mutate, so the plan never runs two beside each other); a plan cannot call `execute`. A refused plan is an error result with the plan package's words, and a step a function refuses is `failed` with its words.

The sections below describe the functions, which `search` still lists under their old names.

## Tools

**One tool per contract command**, generated from `backend/contract/` at start-up as the OpenAPI
document is (docs/backend/api.md#openapi), never written by hand. The tool's `name` is the
command's, its `description` the contract's `summary` and the docs file that owns the rule, and its `inputSchema`
the contract's `input_schema` with every `$ref` it reaches (in `common.json` and the ruleset's
`schema.json`) copied into `$defs`, so the schema stands alone. Calling it runs the command on the
arguments: the same JSON the agent CLI gives for the same input. [V 2026-11-12, every vector through
`tools/call`]

**Session tools** hold one open session between calls, so an agent plays a run without passing the
session back each time ([sessions.md](sessions.md)):

| Tool | Arguments | Result |
| --- | --- | --- |
| `session_start` | `start`, a stored actor; optional with a profile store | the new session, now held |
| `session_step` | `step` (`command`, `input`, optional `as`) | the command's `result` and the held session's `actor` |
| `session_save` | none | the held session, the same JSON the `session` command returns (APP-04) |
| `session_load` | `session`, a saved session | the session, now held |
| `session_replay` | none | the held session rebuilt from its start and log, and `matches` |

A session tool other than `session_start` and `session_load` with no session held is an error
result. The session lives only as long as the process.

**Arena tools** run the `arena` command ([sessions.md](sessions.md#the-arena)) over the held session, so an agent fights turn by turn and passes nothing it already gave (BE_S08_33). They need a held session; the arena lives in it, so `session_save` and `session_replay` save and replay a fight unchanged:

| Tool | Arguments | Result |
| --- | --- | --- |
| `arena_start` | `seed`, `combatants`, optional `control` (the default for a fighter that names none) | the command's `{arena, current}`; every `auto` turn up to the first `manual` one is played |
| `arena_menu` | none | `{id, ap, entries}`: the actor on turn, its AP left, and its `action_menu` entries |
| `arena_act` | `entry` | the command's result and `ap`, the AP left |
| `arena_end_turn` | optional `pass` | the command's result; an affordable entry left without `pass` is refused, as the command refuses it |
| `arena_state` | none | `{round, turn, winner?, fighters}`: each fighter's `id`, `side`, `control`, `hp`, and `hp_max` |
| `arena_audit` | none | `{ok, ledger}`; `ok` is false, with `unspent: {round, id, affordable}`, when a ledger turn's verdict is `unspent` |

An agent calls `arena_audit` after every round. A refused end of turn is not in the ledger (the command refuses it), so the audit reads the ledger the command kept; the refusal itself is the tool's error result. [V 2026-12-12, `go test ./mcp`]

**Profile tools** exist when the server has the device's character list, as `riftweave mcp` does
([files.md](files.md#the-profile), BE_S25_04); the HTTP server's core has none:

| Tool | Arguments | Result |
| --- | --- | --- |
| `profile_get` | none | `{profile, character}`, the profile and its character's sync fields; `profile` is null when none is selected |
| `profile_select` | `character_id` | `{profile}`; an id the list lacks is an error result |
| `profile_clear` | none | `{profile: null}` |

**Monster tools** exist with the device's monster list, as `riftweave mcp` has it
([files.md](files.md#the-monster-list), BE_S20_03):

| Tool | Arguments | Result |
| --- | --- | --- |
| `monster_new` | `key`, `from` (a creature type, a core monster, or `custom:monster/<key>`), `templates` (`slot=key`), `overrides` | `{monster, composed, sources, sheet}` |
| `monster_options` | `from` | `{filled, slots, overrides}`: what a monster may choose on that base |
| `monster_save` | `monster`, a row (`key`, `base`, `overrides`) | `{monster, composed, sheet}`, or an error with the problems |
| `monster_list` | none | `{monsters: [{key, label, level, role}]}` |
| `monster_export` | `key` | the monster file |
| `monster_import` | `file`, a monster file | `{monster, composed, sheet}` |

With them, `session_start` may leave out `start` and starts from the profile's character, or is an
error result when none is selected. [V 2026-11-29, `go test ./cmd/riftweave ./mcp`]

**Dev tools** exist only when the server starts with `--dev` ([dev-mode.md](dev-mode.md)): the
`dev` command's tool, and `session_dev`, which runs one dev operation (`operation` and its fields)
on the held session. Without `--dev` they are not in `tools/list`, and calling one is an unknown
tool. [V 2026-11-12, `go test ./mcp`]

## `search`

`search` is a contract command, so the agent CLI, HTTP, and WebAssembly have it too, and over MCP it is a tool. It finds the functions an agent can call (BE_S32_07, story S32): `pattern` is a Go RE2 regular expression, case-insensitive, matched against a function's name, its summary, and the names of its input's properties; `limit` (1 to 50, default 10) cuts the list; `detail` is `full` (the default: each match carries its standalone `input_schema`) or `names`. `pattern` is required: an empty pattern is an error, never the whole list, so a search cannot fill an agent's context; a pattern such as `.` matches everything but is cut at `limit`. The answer is `{count, matches: [{name, summary, docs, mutates, input_schema}]}`: `count` is every match, name matches come first, then the rest, each by name. `mutates` says whether calling it changes the held session or a stored list. A pattern that does not compile is an error with the compiler's words. [V 2026-12-14, `go test ./core ./mcp ./internal/registry`]

Over MCP it searches every tool the server serves, so the session, arena, profile, monster, and dev functions are found too, and a function the server cannot run (no profile store, no `--dev`) is not. Through the CLI or HTTP it searches the contract's commands. The registry (`backend/internal/registry`) builds the contract's entries and holds the standalone-schema code the MCP server used to own. `tools/list` still lists every tool until `BE_S32_10` shows two.

## A bad call never ends the server

A panic in a tool or in a plan step (a plan runs its steps in goroutines) comes back as an error result with the panic's words (`<name> failed: ...`), and the server answers the next call. `arena_start` refuses a null combatant with words naming its index. [V 2026-12-16, `go test ./mcp -race`]

## Checks

`go test ./mcp` runs every vector in `ruleset/tests/vectors/` through `execute` (a one-step plan) and compares the
JSON with `core.Run` (a refusal comes back as a failed step with its words); it checks that `tools/list` is exactly `search` and `execute` under 1 KB each, that an old tool name gets the pointer, and that every contract command is a function with a standalone input
schema, that a session persists across calls and saves to the JSON the `session` command builds
from the same steps, and that the dev tools are absent without `--dev` and present with it.

## Page tools (WebMCP)

The web app offers an agent in the browser the same two tools, `search` and `execute`, through WebMCP
(story S32): `document.modelContext`, registered through Angular's experimental WebMCP providers.
The definitions are one value for both: `registry.Listed` builds them from the contract (name,
description, `inputSchema`, and `annotations`: `search` is read-only, `execute` is consequential,
since a plan may change a saved game), the stdio server lists exactly them, and the HTTP API serves
them at `GET /v1/tools` as `{ "tools": [...] }`. A tool's `outputSchema` is left out: each listed entry
stays under 1 KB. The page asks the person to confirm a consequential call. `search` answers the same
over HTTP and stdio for the contract's functions (stdio also finds the adapter's). The choices and
their sources are in [FE_S32_02](../decisions/FE_S32_02_webmcp-spec-spike.md), and the background in
[theory/webmcp.md](../theory/webmcp.md). The page's side is FE_S32_05; the WebAssembly build does
not serve the list yet.
