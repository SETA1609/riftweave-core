# BE_S24_07_table-driven-data-loader A table-driven ruleset loader

Date: 2026-12-02

- **Decision (the spec step):** `data.Load` reads every keyed collection through one generic, `loadTable[Row](loader, file, collection, keyOf, check)`: it reads the file, decodes the named array, runs the row check, and builds the table. The files are a list, `tableFiles`, one row each with its file, its collection, its key, its check, and the ruleset field it fills, in load order, so a new data file is one row. The files that are not one keyed table (resolution, actions, rest, economy, progression, the combat pipeline, origins, casting) keep a small function each, called in the same order as today.
- **One decode:** the collection is decoded through a wrapper struct built for its name with `reflect.StructOf`, so the file is parsed once, as the hand-written wrappers did. Decoding into a `map[string]json.RawMessage` first would scan each file twice [A, measured below].
- **`loadItems`** splits into equipment, ammunition, materials, and monster levels and loot, each its own function, so `Load` and `loadItems` are each under 80 lines.
- **Baseline** [V 2026-12-02, `go test -bench BenchmarkLoad -count 6 ./internal/data/` on `development`, AMD Ryzen AI 9 HX 470]: 4.72 ms per load at best (4.72 to 5.53), 2.45 MB and 28.7 thousand allocations.
