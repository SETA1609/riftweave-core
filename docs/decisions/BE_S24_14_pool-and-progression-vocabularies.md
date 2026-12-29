# BE_S24_14_pool-and-progression-vocabularies Named types for pools, rest, consumables, and progression

Date: 2026-12-14
Modified: 2026-12-16

- **Decision:** `data.Pool` (hp, mp, stamina, ap, xp, toxicity) and named constants for the rest, consume, formula, start, duration, and tag words, in `internal/data/vocabulary_pools.go` and `vocabulary.go`. `consume.Tick.Pool` is typed. The allow list has no line for `casting`, `consume`, `derived`, `formula`, `modifier`, or `rest`; `progression.Run` left it in BE_S24_06. [V 2026-12-14: `go test ./...`, `go vet`, the literals check]
- **Import cycle:** `data` imports `formula` and `modifier`, so those two define their own words (`formula.OperationAdd` and the rest, `modifier.DurationWhileSummoning`, `DurationTurns`) and `data` refers to them: one source for each word. [V]
- **`crit`** is a resolution tag, not a modifier condition as the issue grouped it: `data.TagCrit`. [V]
- **Untyped on purpose:** the consumable effect keys (`restore_resource`, `resist`) and the delivery words (`drink`, `eat`) are untyped constants, because the decoded fields in `data.go` are plain strings; typing them is a follow-up in the loader. Literals the checker does not flag (map index by `"food"`, `Duration` assignments, the operation names in `modifier`) are left. [U]
- **Benchmarks:** `Command/casting` ran 710,341 and 693,086 ns/op on the base in two runs and 729,874 and 711,458 on the branch: within 3%, inside the base's own 2.5% run-to-run spread; `derived` and `actions` level. The change is constants and one retyped field, so no runtime change is expected. [A]
