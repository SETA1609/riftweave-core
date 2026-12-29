# BE_S20_14_template-slot-naming-backend One name for templates in the core (backend)

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** the Go core reads `core:template/<key>` for a character's held template, a monster's template in casting (`TemplateDamage`), and a feature's unlock; one held template per `family`, as `derived.py` does. [V 2026-12-12, `go test ./...`: every vector over HTTP and through the call, `template_ref_test.go`; literals check; `run_tests.py` 50 of 50]
  - **Old files keep working.** `HeldTemplate.UnmarshalJSON` reads `core:character_template/<key>` as the new ref, so every reader of a stored actor (a character file, a session, a command's input) gets the new one and writes the new one. The contract's pattern accepts only the new ref, so a command's input must already hold it. [A]
  - **`stored.HeldTemplate` is `derived.HeldTemplate`** (an alias), so there is one reader.
- **Differences from the issue:** none. The MCP tools carry a template as a ref and had no old-ref text; the shorthand of a bare key waits for the tools that take on a template (`BE_S20_08`).
