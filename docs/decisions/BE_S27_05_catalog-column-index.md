# BE_S27_05_catalog-column-index A measured column index for catalog lists (backend)

Date: 2026-12-02
Modified: 2026-12-07

- **Decision (the spec step):** measure before building. `BenchmarkCatalogList` lists every collection whole (the compendium) and runs the filtered lists the pages send (the bestiary's tag, level range, words, and level sort; a feature list by type with words, sorted by label; a spell list by color and level range, sorted by level), in Go and through the WebAssembly build, in `go-benchmarks.yml`. The column index of docs/theory/indexeddb.md#data-oriented-design is built only if a list is slower than a page needs: one frame, 16 ms, for the whole call [A].
- **The numbers** [V 2026-12-02, `go test -bench BenchmarkCatalogList -benchmem`, Go 1.27.4, AMD Ryzen AI 9 HX 470; the WebAssembly run through `go_js_wasm_exec` on Node 25], time per `catalog list` call, before JSON encoding:

  | List | Rows in the collection | Go | WebAssembly |
  | --- | --- | --- | --- |
  | whole collection, fastest (backgrounds) | few | 0.3 µs | 1.4 µs |
  | whole collection, slowest (features) | 180 | 6.9 µs | 32 µs |
  | bestiary: undead, level 1 to 5, by level | 59 monsters | 46 µs | 255 µs |
  | bestiary: words, by level | 59 monsters | 13 µs | 33 µs |
  | features: perks with words, by label | 180 features | 136 µs | 541 µs |
  | spells: red, level 1 to 3, by level | 75 spells | 19 µs | 108 µs |

- **Outcome: no column index.** The slowest list is 0.54 ms in the WebAssembly build, about 30 times under the 16 ms a page needs; a whole collection is a copy of the row slice. An index would add a second form of every row, kept in step with module layering, to save at most half a millisecond, and S24's rule keeps only what the benchmark shows faster where it matters [A].
- **Where the time goes:** a filtered list allocates per row (760 allocations for the undead bestiary list), because `field` splits the dotted path and `matches` converts the value on every row; splitting each filter's path once per call would cut that without an index [A, not measured]. Encoding the rows to JSON is outside the benchmark and the index would not change it.
- **When to look again:** the rows scale linearly, so a module that made features ten times larger would bring that list to about 5.4 ms in WebAssembly, still under a frame [A]. `go-benchmarks.yml` now runs the catalog in both builds, so a slowdown shows in a PR's table.
- **Review (differences):** the issue's files listed `catalog.go`, which does not change, since no index is kept; the workflow file changes instead, as the issue's "done when" asks. The WebAssembly step in `go-benchmarks.yml` is not run yet: it is started by hand (`workflow_dispatch`), and whether `env -i` keeps the runner's Node on `PATH` there is [U] until the first run.
