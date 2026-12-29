# BE_S24_03_modifier-applier One helper applies a target's modifiers, with one error

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** `modifier.On(mods, policies)` returns an `Applier`; `To(target, base)` is `Value(base, Target(mods, target), policies, 0, nil)`, the first error is kept and read with `Err()`, and `Has(flag)` reads a set of live grants built on first use. 26 call sites in 13 files moved; the one `Value` call left outside the package (`core.go`, elapsed turns and removed sources over a variable list) is not a pair. [V 2026-12-13: `go test ./...`, `go vet`, the literals and complexity checks, `applier_test.go` including the call-site scan]
- **Error order:** each site reads `Err()` where the old code returned on the error, so a modifier error is never masked by a later one. Where the old code returned 0 with an error, it still does. [V]
- **Benchmarks:** `BenchmarkCommand/casting` averaged 706,648 ns/op before and 702,173 after over six runs; single short runs differed by up to 13% either way. [V 2026-12-13]
- **Not done:** `slices.Contains(Flags(...))` sites were not moved to `Has`; each is a different list. [A]
- **Side effect:** `creation`'s check closure moved to `targetValue` to stay under the complexity gate.
