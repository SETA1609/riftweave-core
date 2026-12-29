# PO_S24_11_file-string-constant-issues File the string constant gate and its conversion issues

Date: 2026-11-30
Modified: 2026-12-07

- **Decision** (owner, 2026-11-30): string literals used as meanings in Go become named types and constants, as AGENTS.md already says, behind a gate that stops new ones (QA_S24_12). Four conversion issues each empty one part of the gate's allow list:
  - `BE_S24_13`: attack and combat.
  - `BE_S24_14`: pools and progression.
  - `BE_S24_15`: the world packages.
  - `BE_S24_16`: command, MCP, and CLI names.
- **The count** [V 2026-11-30, a `go/ast` scan of every non-test file]: 269 literals in 83 functions in 24 packages, each compared with `==` or `!=`, used as a `case`, or looked up with `slices.Contains` or `slices.Index`. Only 12 named string types exist today, in the newer packages.
- **What is left out, and why:**
  - The frozen terminal app (`cmd/riftweave/play`): S23 deletes it, so converting it is wasted work.
  - Messages, JSON tags, and map keys, which AGENTS.md keeps as text.
  - `strings.HasPrefix` on a ref's prefix (`core:feature/`), a different rule that stays open [U].
- **Order:** each conversion lands before the S24 refactor that rewrites the same functions, so the state machine (BE_S24_04), the strike pipeline (BE_S24_05), the check lists (BE_S24_08), and the dispatch tables (BE_S24_06) are built on the typed constants and do not conflict with the conversion. [A]
- **Go has no enum:** a named string type and its `const` block is the form AGENTS.md names. Struct fields take the type, so the JSON is unchanged and a typo fails to compile.
