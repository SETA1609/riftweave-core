### BE_S27_05_catalog-column-index A measured column index for catalog lists (backend)
- Added: `BenchmarkCatalogList` measures every catalog collection listed whole and the filtered lists the bestiary and the tables send; `go-benchmarks.yml` runs it in Go and through the WebAssembly build.
- Changed: no column index is built: the slowest list takes 0.54 ms in WebAssembly, under the 16 ms a page needs (docs/decisions/BE_S27_05_catalog-column-index.md has the numbers).
