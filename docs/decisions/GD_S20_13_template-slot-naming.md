# GD_S20_13_template-slot-naming One name for templates (ruleset)

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** a template is named by its slot (`element`, `power`, `nature`, `minion`), a base is never a template, and an override is the row's own `overrides`. A monster's template and a character's are one category, `core:template/<key>`. [V 2026-12-12, `run_tests.py`: 50 of 50 test files; `validate.py`: 58 of 58]
  - **The slot is a field, not part of the ref.** `core:template/<slot>/<key>` was the first plan, and `core:template/<key>` replaced it: refs everywhere are `core:<category>/<key>`, and a third segment would need its own resolver. A key is unique across both tables, which `validate.py` now fails. [A]
  - **A character's `family` replaces its old slot.** `undeath` and `lycanthropy` were slots (one held per slot); they are `family` now, one held per family, and every character row is a `nature` template. Behavior is the same: a revenant and a ghoul refuse each other, a vampire and a werewolf may be held together. [A]
  - **The `derived` vectors are the same sheets** with the new refs; only the refs and the refusal's words (`share the undeath family`) changed.
- **Differences from the issue:** the ref has no slot (above).
- **Not done here:** the Go core, the contract's generated files, and the MCP tools read the new refs in `BE_S20_14_template-slot-naming-backend`; until it merges the Go vectors fail on `core:template/`, so the two merge back to back. A saved character with an old ref is read as the new one there.
- **Open:** a monster row naming a character template, now one ref away. [U]
