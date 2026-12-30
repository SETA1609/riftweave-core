# S48 Play the rules from a native host

Modified: 2026-12-30

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S48 Play the rules from a native host

**Goal:** A native program, such as a game engine written in C++ or Zig, loads Riftweave as a library and runs any core command with JSON in and JSON out, without a server and without porting the rules.

**Type:** core

**Check it:**

1. **Rules:** `cd backend && go test ./...` passes.
2. **Backend:** A C program linked to the library gets the same result as `core.Run` for every vector.
3. **Page:** n/a (no web change).
4. **Agent:** n/a (no new command).

**Checked:** not yet

**Delivery:** Start with a Linux library and one call. The library adds no rules; it only forwards to the core.

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S48_01_c-interface-library` | BE | Build the core as a library with a C interface | — | — |

**Done when:** every issue above is done, and a C++ program resolves a seeded check through the library.

**Closed issues:**
