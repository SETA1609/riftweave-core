#### OPS_S00_02_format-data-files Format the data files
- Priority: medium
- Needs: M5-51
- Was: M5-52
- Modified: 2026-11-15
- Do: Run the M5-51 formatter over `ruleset/schemas/` (44 files), `ruleset/tests/vectors/` (22), `ruleset/data/`, and `ruleset/modules/` and add each formatted folder to `ruleset/scripts/format_paths.txt`. About 180 files change, so this splits by collection, one PR per batch of at most 20 counted files (branches `M5-52-<collections>`); each PR is formatting only, no value changes, and a test compares the parsed JSON before and after. Start after the open data PRs merge, since every open branch touching a formatted file will need a rebase. The last PR replaces the list with the whole `ruleset/` tree.
- Keys: `ruleset/scripts/format_paths.txt`
- Files: ~20 per PR, splits by collection (ruleset/schemas/, ruleset/tests/vectors/, ruleset/data/, ruleset/modules/)
- See: docs/issues/done/M5-51.md (or done/ once merged)
- Done when: every JSON file under `ruleset/` passes `scripts/format-json.sh --check`, the format check covers all of `ruleset/`, and `validate.py` and `go test ./...` pass with unchanged results.
