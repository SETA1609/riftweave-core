# PO_S20_15_file-template-naming-issues File the template naming issues

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** keep the word `template` and name each by its slot: `element`, `power`, `nature` (and `minion` for monsters). A base is never a template, and an override is the row's own `overrides`, not a kind of template. A character template is a `nature` template held at run time. Order: `GD_S20_13_template-slot-naming`, then `BE_S20_14_template-slot-naming-backend`, then `BE_S20_12_custom-monster-template-choice`. [A, owner request 2026-12-12]
  - Rejected: `transformation` for the character kind (it would still need a second word for the same layer), and `overwrite_template` (a character template adds on top, and an override replaces a field, so the name says the opposite).
- **Open:** whether a character may hold two nature templates of different families (a vampire werewolf) stays as today, allowed. [A]
- **Not edited:** `BE_S20_08_templates-on-a-character-cli`, because its pull request moves it to review; the backend rename (BE_S20_14) takes its words over.
