# BE_S25_04_current-character-profile The profile: the current character of a single player (backend)

Date: 2026-11-29
Modified: 2026-12-07

- **Decision (the spec step):** the profile is `common.json#/definitions/profile`, `{character_id, selected_at}`, kept in `profile.json` beside the character list's directory (`<config>/riftweave/`), not in the settings file, as the issue says [V 2026-11-29, `TestTheProfileIsTheCurrentCharacter` reads the file and finds only those two fields].
- **Never a dangling profile:** `characters delete` clears the profile when it names the deleted character; `Current` also clears a profile whose character is gone by other means (a file removed by hand), so readers never see a missing id [V 2026-11-29].
- **Session start:** the agent CLI fills a `session` input with `operation: start` and no `start` from the profile in the adapter (`withProfileStart`), so the core and the contract are unchanged and the HTTP server, which has no device, behaves as before [A]. A `start` given wins.
- **MCP:** `mcp.Server.UseProfiles` adds `profile_get`, `profile_select`, and `profile_clear` and drops `start` from `session_start`'s `required`; `riftweave mcp` uses it with the device's character list. Without a store (no settings directory) the tools are not listed [V 2026-11-29, `go test ./mcp`, and the same flow over stdio in `go test ./cmd/riftweave`].
- **Results:** `characters current` and `profile_get` return `{profile, character}` with the character's sync fields; `profile_get` with none returns `{profile: null}` rather than an error, since an MCP client asks before it knows [A]. `characters current` with none exits 2 with "no profile".
- **The complexity gate:** the three subcommands sit in `profileCommand`, reached from a new `charactersEntry` before `charactersCommand`, which keeps its allowance of 41 (`backend/tools/complexity`) [V 2026-11-29].
- **Regenerated:** `docs/backend/contract-diagram.md` (`contract_diagram.py --write`) and `frontend/src/api/openapi.d.ts` (`npm run generate` against a server built from this branch), which CI checks against the contract.
