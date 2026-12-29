# BE_S24_13_combat-vocabularies Named types for the attack and combat vocabularies

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** `internal/data/vocabulary.go` holds the types `Action`, `Hand`, `Delivery`, `Stance`, `Outcome`, `Range` with the JSON words as constants, plus untyped constants for the property, kind, operation, module, and hazard words that live in string lists. Fields that held these words take the type (JSON unchanged). The allow list has no line for `attack.go`, `combat.go`, `grenade.go`, or `data.go`. [V 2026-12-13: `go test ./...`, `go vet`, the literals check, `vocabulary_test.go`]
- **Renames:** `data.Action` and `data.Stance` were row structs; they are now `ActionRow` and `StanceRow` so the names go to the vocabularies (touches `actionmenu` and `stance`). [V]
- **Kept as strings, converted at the call:** `Maneuver.Ranges`, `Modifies`, `Fits`, `Situation.RangeModifiers`, and the casting input's stance and delivery, because retyping them would spread into more packages. [A]
- **Left as literals:** outcomes the vocabulary does not list (`evaded`, `blocked`) are still assigned as text; the literals check does not flag an assignment. `OutcomeEvaded` and `OutcomeBlocked` would be a follow-up. The property words are untyped constants, not a `WeaponProperty` type. [U]
- **Benchmarks:** `Command/combat` 1.539 ms before and 1.502 ms after over six runs; `attack_sequence` level. [V]
