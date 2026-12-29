# BE_S24_04_attack-sequence-state-machine The attack sequence as a state machine with a per-action table

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** `attack.Run` (was 383 lines, complexity 133) is about 30 lines: it looks its action up in `actionTable` once, sets a `sequence` up (`begin`, `bashSetUp`, `decodeFoes`, `aimStrikes`, `reloadSetUp`), loops `step` while a strike is ready, and `finish`es. A strike goes through `retarget`, `load`, `roll`, `strike`, and `after` (a record, a free strike, Long Guard, a carry). `hand` (`isLoading`, `rangeOf`, `reloadCost`, `reaches`) holds the hand checks. The `Run` line of `tools/complexity/allow.txt` is gone, so no function of the package is over 40. [V 2026-12-16, `go test ./... -race`, the literal and complexity gates, `run_tests.py` 56 of 56]
- **Behaviour is pinned by the `attack_sequence` vectors** run by `backend/core` and passing unchanged; `structure_test.go` pins the shape (a `Run` of at most 60 lines, the five `sequence` steps, four `hand` methods, an action table of five entries, at most 8 uses of an action constant outside `actions.go`).
- **Benchmark:** `BenchmarkCommand/attack_sequence`, nine runs each way on this machine: before 1.2 to 1.36M ns/op, 726,012 B and 5,721 allocs per op; after 1.16 to 1.37M ns/op (about 1.28M on average), 724,900 B and 5,677 allocs. No slower, and 44 allocations fewer, because the old `Run`'s four maps (ranged hands, loading hands, softening, struck by main) are fields and slices of the sequence. [V]
- **Why it does not repeat the 12% loss of `BE_S24_05`:** the steps are plain methods called directly, not a slice of functions, and the sequence holds the `Input` and the modifier applier by value, so neither escapes to the heap. A first version holding a pointer to the `Input` cost one allocation per call. [V, the worker's runs]
- **One dead branch dropped:** the old code set a local flag in a Scissor Cut `else` that nothing read. No output changes. [V]
- **Hands are `main` or `off` only,** as the strike schema's hand enum says, so `hand` has two cases. [V]
- **Not done:** the files are `attack.go`, `actions.go`, `sequence.go`, `hand.go`, and `plan.go` (the issue named three); `plan.go` and `hand.go` hold what the old `Run` planned and read. [A]
