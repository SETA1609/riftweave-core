# S38 Online rooms

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S38 Online rooms

**Goal:** A GM and up to four players share one session log online, with GM approval and a shared battle grid.

**Type:** core

**Check it:**

1. **Rules:** `cd backend && go test ./...` passes; the room vectors replay a log.
2. **Backend:** The room commands accept, approve, and replay steps.
3. **Page:** `./scripts/app.sh`, then five browsers in one room share the log, the GM approves a step, and the grid stays in sync.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "room"}`; `execute` reads the room's log and replays it to the same state.

**Checked:** not yet

**Delivery:** Shared play extends local sessions. Verify local replay first. Use one log entry in the room, approval and grid issues, then compare the same session through the servers. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S38_09_room-log-supabase` | BE | Rooms: a GM and up to four players share one session log (backend) | BE_S37_05_room-log-supabase, BE_S10_01_room-log-supabase, APP-17 | APP-15, APP-16 |
| `FE_S38_10_room-log-client` | FE | Rooms: a GM and up to four players share one session log (frontend) | FE_S37_06_room-log-client, FE_S10_02_room-log-client, APP-17 | BE_S38_09_room-log-supabase, APP-15, APP-16, FE_S18_02_frontend-build-environments |
| `BE_S38_11_gm-approval-supabase` | BE | Rooms: the GM approves steps, and the table sees who is there (backend) | BE_S37_07_gm-approval-supabase, BE_S10_03_gm-approval-supabase, APP-18 | BE_S38_09_room-log-supabase |
| `FE_S38_12_gm-approval-table` | FE | Rooms: the GM approves steps, and the table sees who is there (frontend) | FE_S37_08_gm-approval-table, FE_S10_04_gm-approval-table, APP-18 | BE_S38_11_gm-approval-supabase, FE_S38_10_room-log-client |
| `BE_S38_13_battle-grid-steps` | BE | Online table: a shared battle grid, and the initiative list in sync (backend) | BE_S37_09_battle-grid-steps, BE_S10_05_battle-grid-steps, APP-35 | BE_S38_11_gm-approval-supabase, BE_S08_07_encounter-tracker-cli, GD_S19_02_movement-distance-per-ap |
| `FE_S38_14_battle-grid-page` | FE | Online table: a shared battle grid, and the initiative list in sync (frontend) | FE_S37_10_battle-grid-page, FE_S10_06_battle-grid-page, APP-35 | BE_S38_13_battle-grid-steps, FE_S38_12_gm-approval-table, FE_S08_08_encounter-tracker-page |

**GitHub:** story [#267](https://github.com/SETA1609/riftweave-core/issues/267); tasks [`BE_S38_09_room-log-supabase` #322](https://github.com/SETA1609/riftweave-core/issues/322), [`FE_S38_10_room-log-client` #323](https://github.com/SETA1609/riftweave-core/issues/323), [`BE_S38_11_gm-approval-supabase` #324](https://github.com/SETA1609/riftweave-core/issues/324), [`FE_S38_12_gm-approval-table` #325](https://github.com/SETA1609/riftweave-core/issues/325), [`BE_S38_13_battle-grid-steps` #326](https://github.com/SETA1609/riftweave-core/issues/326), [`FE_S38_14_battle-grid-page` #327](https://github.com/SETA1609/riftweave-core/issues/327).

**Done when:** every issue above is done, and five browsers in one room share the log, the GM approves steps, and the grid stays in sync.
