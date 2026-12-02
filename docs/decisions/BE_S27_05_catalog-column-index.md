# BE_S27_05_catalog-column-index A measured column index for catalog lists (backend)

Date: 2026-12-02

- **Decision (the spec step):** measure before building. `BenchmarkCatalogList` lists every collection whole (the compendium) and runs the filtered lists the pages send (the bestiary's tag, level range, words, and level sort; a feature list by type with words, sorted by label; a spell list by color and level range, sorted by level), in Go and through the WebAssembly build, in `go-benchmarks.yml`. The column index of docs/theory/indexeddb.md#data-oriented-design is built only if a list is slower than a page needs: one frame, 16 ms, for the whole call [A].
