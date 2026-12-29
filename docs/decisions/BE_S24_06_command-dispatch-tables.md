# BE_S24_06_command-dispatch-tables Dispatch tables for commands, operations, routes, and dev steps

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** the seven named functions pick their handler from a map built once: `run` (`subcommands`), `charactersCommand` (`characterActions`, `partyActions`), the server's `ServeHTTP` (`routes`), `progression.Run` (`operations`), `rest.Run` (`resourcePools`, `restoreModes`), and `applyDev` (`devHandlers`). A gate test (`backend/core/dispatch_gate_test.go`) fails on a `switch`, a type switch, or an `else if` in any of them. [V 2026-12-13: `go test ./...`, `go vet`, the literals and complexity checks]
- **Unknown names:** `progression.Run` answers an unknown operation with the `NotDefinedError` it gave before, now carrying `Known`, the table's sorted keys, so the message ends `; known: ...`. Other `NotDefinedError` messages are unchanged. The other tables keep their old words. [V]
- **`devHandlers` is filled in `init()`**, not as a package variable: `devRest` calls `applyStep`, which calls `applyDev`, and a package variable would be an initialization cycle. [V]
- **Allow lists:** `progression.Run` and `charactersCommand` left the literals and complexity lists; `rest.Run` fell from 14 to 8 literals and stays. I removed the stale complexity line myself after the worker's report. [V]
- **Stricter than the issue:** the gate bans every switch in those functions, not only dispatching ones, so result classification (`commandAnswer`) and flag parsing (`dataFlagValue`) moved into helpers. [A]
