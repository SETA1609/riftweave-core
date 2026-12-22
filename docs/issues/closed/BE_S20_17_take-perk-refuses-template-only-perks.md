#### BE_S20_17_take-perk-refuses-template-only-perks The Go take_perk refuses a perk only a template grants (backend)
- Merged: #693, 2026-12-18
- Priority: high
- Needs: GD_S20_16_template-only-perks
- Modified: 2026-12-16
- Do: the Go half of `GD_S20_16_template-only-perks` (review finding R-012 of `docs/reviews/design.md`, PR #677): `take_perk` in the progression package refuses a feature marked as only a template's to grant, with the words the vector pins, and a character holding the template keeps the perk. Tests first, with the vectors of `GD_S20_16`.
- Keys: none
- Files: ~5 (backend/internal/progression/, backend/core/, their tests, docs/decisions/BE_S20_17_take-perk-refuses-template-only-perks.md, changes/BE_S20_17_take-perk-refuses-template-only-perks.md, this issue)
- See: docs/issues/open/GD_S20_16_template-only-perks.md
- Done when: the vectors of `GD_S20_16` pass in Go as in Python; `go test ./...` and the gates pass.
