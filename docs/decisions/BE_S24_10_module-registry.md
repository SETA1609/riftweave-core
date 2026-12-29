# BE_S24_10_module-registry One module registry that discovers, orders, and loads every module

Date: 2026-12-15
Modified: 2026-12-16

- **Decision:** `internal/module` holds `Parse`, `Discover`, `Modules`, `Enabled`, and `FileSystems`; `core.Open`, `openRuleset` (WebAssembly), the CLI's `moduleIDs` and `moduleVersions`, the catalog's `layerModule`, and `data.loadModule` use it, so `manifest.json` is named in the registry and the module build tool only. `data.Load` fills `Ruleset.ModuleRows` from `extends.collections`, and Wuxing is a handler in `moduleLoaders`, not an `if` on the id. [V 2026-12-15: `go vet`, `go test ./...` (module tests, module rows, the two scans, CLI and WebAssembly suites), the literals and complexity checks, `test_contract.py`]
- **Order:** modules come in rounds: each round is every module whose requirements are done, by id (a requirement of `a` on `c` with `b`, `z` free gives `b z c a`). A plain "smallest ready id first" would give another order for some graphs; the tests fix this one. [V]
- **`Enabled`:** nil enables all, an empty list none; the settings file's list feeds it (the CLI's `files` export lists the enabled modules in registry order, which can differ from the old directory order when a module requires another). [A]
- **A broken manifest or registry error:** `core.Open` returns it; `moduleIDs` and `moduleVersions` (the CLI's listing) return nothing instead, as they skipped a bad manifest before. [A]
- **Known rough edges:** a broken data file of a module with a handler (Wuxing) is reported twice, once by the rows reader and once by the handler; `Enabled(nil)` returns the registry's own slice; `catalog.layerModule` is still over the complexity limit and stays on the allow list (BE_S24_08 does not cover it). [V]
- **Not done:** `data.Load` still takes the enabled modules as plain file systems (`Load(core, modules...)`), so the enabled filter is applied by the caller; no command reads `ModuleRows` yet (the issue's "a factions row is readable by a command" is met as a rows table in the ruleset, a command that uses it is the next step). [U]
