# BE_S02_09_go-loader-reads-collection-files The Go loader reads every file of a collection

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** `loadTable` merges every `*.json` file of the directory that holds the collection's array when the array is named like the directory; `MergeCollection` is the Go port of `collection.py` and passes its 15 shared cases. The whole ruleset loads unchanged from `core.json`. [V 2026-12-13: `go test ./...`, `go vet`, the literals check]
- **Other readers:** only the keyed tables go through `loadTable`. Steps that read a file of their own (`effects` refs, `conditions`, `spells`, `hazards`, the monster and item loaders) still name one file, so splitting those collections needs them moved to the same reader first. [U]
- **Module collections:** the Go loader reads no module collection yet (only the wuxing manifest's data), so there is nothing to merge for a module; the `overrides` replacement of the Python rule has a Go parameter (`replaces`) that no caller passes. [V]
- **Browser:** `scripts/build-wasm.sh` packs the data directory, not one file per collection [U: not read in this change]; a split costs the page no fetch if it does.
- **Edges the spec did not fix:** a row whose `key` is not a string reads as "has no key" (Python accepts any value); a row that fails to decode is reported under the collection's nominal `core.json`; "no file of X in dir" is my wording. [A]
- **Test change:** the duplicate-key loader test decoded the string `$schema` into a list; it now decodes the wrapper by raw value.
