# BE_S24_16_command-and-cli-names Named constants for command names, operations, MCP methods, and CLI words

Date: 2026-12-02

- **Decision (the spec step):** every string the code in `core`, `mcp`, `cmd/riftweave` (with `characters` and `files`), and `cmd/riftweave-server` compares, switches on, or looks up is a named constant (AGENTS.md#code-dispatch-and-string-literals), so `backend/tools/literals/allow.txt` loses every line of those packages. 111 uses on 2026-12-02 [V, `go run ./tools/literals -allow /dev/null`], three more than the issue counted: BE_S25_04's `profile select`, `current`, and `unselect`, merged after the gate, which is why `development` failed it.
- **Where each vocabulary lives:**
  - `core/names.go`: `Command` (`session`, `dev`), the dev operations (`DevOperation`) and pools, the print kinds (`PrintKind`), a session step's side (`defender`), and the progression and spellcraft operations a session fills and writes back.
  - `mcp`: the protocol methods (`initialize`, `ping`, `tools/list`, `tools/call`) and the session tools, beside its existing tool names.
  - `cmd/riftweave`: the agent CLI's subcommands, its flags, and the `characters` and `profile` words.
  - `cmd/riftweave/files`: the file kinds (`character`, `session`, `settings`, `spell`, …), which `characters` reads too; `characters`: the sides a divergence keeps.
  - JSON Schema's keywords (`$schema`, `$ref`), in `mcp` and `cmd/riftweave-server`, and the server's two routes.
- **Typed where the value is typed:** a field the code owns becomes a named type (`DevOperation`, `PrintKind`, the dev pool). A value read from a `map[string]any` stays an untyped constant: a typed constant in an interface comparison never equals the decoded `string`, so a named type there would silently never match [V 2026-12-02, Go spec, "Comparison operators": interface values are equal only with identical dynamic types].
