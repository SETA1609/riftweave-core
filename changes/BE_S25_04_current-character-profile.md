### BE_S25_04_current-character-profile The profile: the current character of a single player (backend)
- Added: the profile, `common.json#/definitions/profile`: `riftweave characters select <id>`, `current`, and `unselect`, kept per device beside the character list; deleting the profile's character clears it; a `session` start with no actor starts from the profile's character.
- Added: the MCP tools `profile_get`, `profile_select`, and `profile_clear`; `session_start` may leave out `start` to begin from the profile.
