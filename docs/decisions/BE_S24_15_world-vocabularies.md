# BE_S24_15_world-vocabularies Named types for economy, hazards, loot, spellcraft, and the smaller packages

Date: 2026-12-14
Modified: 2026-12-16

- **Decision:** each of the eight packages names the words it compares: typed `Operation` in `economy`, `hazard`, and `spellcraft`, a typed `Side` in `economy`, untyped constants in `loot`, `settings`, `catalog`, `wuxing`, and `commandsummons`, and `data.TagFumble` (`vocabulary_world.go`) shared by economy and hazard. Their lines left the literals allow list. [V 2026-12-14: `go test ./...`, `go vet`, the literals check]
- **Economy:** `buy` and `sell` are the two sides of a trade, so they are a `Side`, not operations (the issue listed `buy` under operations). [A]
- **`area`:** the applied effect's target `area` reuses `data.DeliveryArea`; if the target vocabulary should be separate from delivery, a type is a small follow-up. [U]
- **`fumble`** here is a resolution tag, not the `Outcome` of a strike, so it is `TagFumble`. [V]
- **Reused:** `data.ModuleWuxing` for the wuxing module id.
- Six of the eight packages have no test files; the vectors cover them through `core_test.go`. [V]
