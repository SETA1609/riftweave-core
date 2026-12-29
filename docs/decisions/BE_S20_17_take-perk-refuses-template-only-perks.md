# BE_S20_17_take-perk-refuses-template-only-perks The Go take_perk refuses a perk only a template grants

Date: 2026-12-17
Modified: 2026-12-23

- **Decision:** Go `takePerk` follows the Python reference: a feature with `template_only: true` adds the unmet entry `{needs: template}`, after the exclusion entries, so a refused perk lists every other failure first. `data.Feature` reads the flag, and the progression contract's `needs` enum lists `template`. [V 2026-12-17, `go test ./...`, `run_tests.py` 64/64, `validate.py` 65/65]
- **Vectors:** three shared vectors in `progression.json` (`phylactery`, `night_sight`, `fed_regeneration`) run in Python and in Go, over the core, the CLI, the server, and the wasm transports. GD_S20_16 added none, because a vector would have failed the Go runner.
- **Differences from the issue:** the contract file `backend/contract/progression.json` changed too (`template` in the `needs` enum of both result shapes); `test_contract.py` caught the missing value.
- **Open:** [U] the perk-options listing shows a template-only perk as not taken with the same entry, as GD_S20_16 noted; it is not hidden.
