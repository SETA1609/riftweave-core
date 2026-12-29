# S39 The game log and maps

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S39 The game log and maps

**Goal:** Every roll and step reads as a line of a game log the whole table sees, and a map with tokens, fog of war, and area templates is shared through a room (S38), as D&D Beyond's game log and Maps VTT do, while each change stays a replayable session step.

**Type:** core

**Check it:**

1. **Rules:** `cd backend && go test ./...` passes; a map's steps replay.
2. **Backend:** The game log command gives a readable line for every roll of a session.
3. **Page:** `./scripts/app.sh`, then a GM and two players in one room see each other's rolls in the log and play an encounter on a shared map.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "log|map"}`; `execute` reads the same lines.

**Checked:** not yet

**Delivery:** Show one replayed session step in the log before adding map movement. Compare the step order, rolls and token state after reconnecting. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S30_01_game-log` | BE | The game log: a readable line for every roll and step (backend) | — | — |
| `FE_S39_07_game-log-panel` | FE | The game log panel, shared with the table (frontend) | FE_S38_06_game-log-panel, FE_S30_02_game-log-panel | BE_S30_01_game-log, FE_S38_10_room-log-client |
| `BE_S39_08_map-state` | BE | Maps: an image, tokens, fog of war, and templates as session steps (backend) | BE_S38_07_map-state, BE_S30_03_map-state | BE_S38_13_battle-grid-steps |
| `FE_S39_09_map-page` | FE | The map page: tokens, fog, and templates (frontend) | FE_S38_08_map-page, FE_S30_04_map-page | BE_S39_08_map-state, FE_S38_14_battle-grid-page |

**GitHub:** story [#559](https://github.com/SETA1609/riftweave-core/issues/559); tasks [`BE_S30_01_game-log` #555](https://github.com/SETA1609/riftweave-core/issues/555), [`FE_S39_07_game-log-panel` #556](https://github.com/SETA1609/riftweave-core/issues/556), [`BE_S39_08_map-state` #557](https://github.com/SETA1609/riftweave-core/issues/557), [`FE_S39_09_map-page` #558](https://github.com/SETA1609/riftweave-core/issues/558).

**Done when:** every issue above is done, and a GM and two players in one room see each other's rolls in the log and play an encounter on a shared map.

**Closed issues:**

- [x] `BE_S30_01_game-log` The game log: a readable line for every roll and step (backend) (#598, 2026-12-10)
