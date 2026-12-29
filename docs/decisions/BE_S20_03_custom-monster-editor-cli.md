# BE_S20_03 Build and save a custom monster

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** the GM's monster list is a directory of written rows, `monsters/<key>.json` beside the settings file, kept by `backend/cmd/riftweave/monsters` (as `characters` keeps the character list). A row is checked before it is saved; the store holds no rule. [V 2026-12-11, `go test ./cmd/riftweave/monsters`]
- **Decision:** the check is the core's, `core.CustomMonster`: the same composition and refusals `print` and `bestiary` use (BE_S09_07), plus the stat block, `monster_sheet` with evasion and each attack's skill read, as the printed block reads them. A row with problems returns them all and is not saved. [V 2026-12-11, the store and MCP tests compare the block with the `monster_sheet` tool's]
- **Decision:** the agent CLI gets `riftweave monster new|edit|show|list|export|import`, and `riftweave mcp` the `monster_*` tools over the same list (served only with a settings directory, as the profile tools are). A refused row exits 1 with `{error, problems}`. [V 2026-12-11, `TestTheMonsterCommandsRoundTripAMonsterFile`, `TestTheMonsterToolsBuildSaveAndListACustomMonster`]
- **Decision:** `new` starts from a creature type or a core monster with a label made from the key (and, from a creature type, a placeholder description); "blank" is the humanoid creature type, since a monster row needs a base or every field of a flat row [A]. One derived from a core monster states that monster's level (the composer requires it), read from `catalog get`.
- **Differences from the issue:**
  - **No balance note yet:** the note for a monster outside its role's band is `GD_S20_11_monster-balance-guideline`, still open; nothing is refused for balance.
  - **No new contract command:** the editor is a store over the core's check, as the character list is, so no vector or Python twin; the contract's `file.json` needed no change since the `monster` kind exists (BE_S09_07).
  - **`edit` replaces the whole row** read from a file or stdin; an agent edits the JSON and saves it. There is no field-by-field editing.
  - The web page is FE_S20_04; the web app keeps its own list (BE_S09_07's decision).
- **Open:** a monster built on another custom monster is not supported (BE_S09_07) [U]; should `import` keep the device's monster when the file's is older, as the character sync rule does [U]?
