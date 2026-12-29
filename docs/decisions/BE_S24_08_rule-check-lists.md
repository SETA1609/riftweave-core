# BE_S24_08_rule-check-lists The casting and creation checks as lists of named rules

Date: 2026-12-15
Modified: 2026-12-16

- **Decision:** `casting.Run` builds a `castState` and walks `castRules`, 18 plain named functions in `casting/checks.go` (`known`, `summoning`, `colorSkill`, `instantSave`, `minionCount`, `startResult`, `apCost`, `prevention`, `manaCost`, `reagents`, `castRoll`, `castEffects`, `saveRoll`, `damageTarget`, `concentration`, `minionsJoin`, `summonLimit`, `dispel`); `creation.check` builds a `creationState` and walks `creationRules`, 15 rules in `creation/checks.go`. `Run` is about 20 lines and `check` about 30; `casting.Run` left the complexity allow list. Same order as the inline code, so the same errors and problems. [V 2026-12-15: `go vet`, `go test ./...` (every casting and creation vector), the literals and complexity checks, the tests of `rules_test.go`]
- **An early stop is not an error:** a rule that ends the cast (prevented, no mana, no reagents, failed) sets `state.done`; `Run` returns the partial result with a nil error, as the inline code did. An error still returns an empty result. [V]
- **Names:** the race rule is `raceStep` (a type `raceRule` exists). The outcome words of a cast are constants (`outcomeCast`, `outcomePrevented`, ...). [V]
- **Benchmark:** `Command/casting`, three runs of six each: base 740,401 / 715,042 / 704,132 ns/op, branch 734,353 / 767,123 / 757,101: the branch is about 5% slower on average (one state allocation per call plus calls through a list), noisy at that size. No creation benchmark exists. [A]
- **Not done:** no differential test of old against new; the vectors are the proof. [U]
