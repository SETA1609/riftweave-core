# BE_S11_05_shared-locale-catalogs One set of locale catalogs for the Go core and the frontend

Date: 2026-12-19
Modified: 2026-12-23

- **Decision:** the eleven shared areas moved (`git mv`, content unchanged) to `backend/contract/locales/<area>/<language>.json`, embedded as `contract.Locales`; `internal/i18n` reads them with `encoding/json`, `x/text/language`, and `x/text/feature/plural` (both already in `go.mod`, which is unchanged). [V 2026-12-19, `go test ./...`, `i18n.spec.ts` 117/117, `validate.py` 65/65, `run_tests.py` 64/64]
- **The vectors are not in `ruleset/tests/vectors/`**, as the issue says, but in `ruleset/tests/i18n/vectors.json`: every file in `vectors/` is a kernel command and `test_vectors.py` and the vectors checklist demand a Python runner and a contract file for it, which a text lookup does not have. The Go test reads the file and Vitest will (FE_S11_06). [V: a placeholder file there failed `test_vectors.py` and `test_contract.py`]
- **A new shared area, `count`** (`day_one`, `day_other` in en, de, es): no catalog had a plural, and the issue asks for vectors of the plural forms at 0, 1, 2, and 5. `i18n.ts` loads it and `i18n.spec.ts` lists it. The vectors cover all three languages at the four counts. [V]
- **Test change:** `i18n.spec.ts` reads the shared folders from `backend/contract/locales` (the issue says the import paths change; the spec's folder walk had to follow). The frontend suite otherwise passes except `api.spec.ts` "over WebAssembly", which needs the generated `public/wasm_exec.js` that a fresh worktree lacks. [V, 33 tests, all in that block]
- **Behaviour chosen** [A]: a plain key wins over its plural forms; a number's plural form comes from its whole part (1.5 reads as one) and a negative count reads as its absolute value; an unfilled `{{name}}` stays as written; a key that is an object, not text, is returned as the key. A language is matched by `x/text/language`, so `de-AT` reads German and `fr` reads English.
- **Not done:** `BE_S11_07` (printouts), `FE_S11_06` (Vitest reading the vectors), and `BE_S11_02`, an older open issue whose `backend/locales/<lng>.json` plan this replaces [U: it may now be closable].
