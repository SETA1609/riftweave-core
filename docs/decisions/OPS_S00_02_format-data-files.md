# OPS_S00_02_format-data-files Format the data files

Date: 2026-12-29
Modified: 2026-12-29

- **Decision:** Format all of `ruleset/` in one pull request, over the 20-file limit, instead of one batch per collection (owner, 2026-12-29).
- **Why:** the change is mechanical; batches would have meant about 13 pull requests that have to merge in order.
- **Decision:** `format_paths.txt` lists `ruleset/` and leaves out `tests/fixtures/author/`, `files/` and `settings/` with `!` lines.
- **Why:** those files are compared byte for byte with what the Go and Python code writes (sorted keys, one member per line). Formatting them failed `test_contract.py` and three Go packages.
- **Verification:** [V 2026-12-29] Every changed file parses to the same values, key order and number spelling as before; `validate.py`, `run_tests.py` and `go test ./...` pass.
- **Risk:** an open branch that edits a JSON file will conflict; take its version and run `./scripts/format-json.sh`.
