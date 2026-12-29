# PO_S25_16_file-roster-prerequisites File what the roster needs

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** two issues come before the roster page: the stored actor keeps its race and background (`BE_S25_14`), and the character store writes the profile (`FE_S25_15`). [V 2026-12-12: `common.json#/definitions/stored_actor` has no race or background, and `CharacterStore` has `profile()` and no write]
  - The summary already reads `race` and `background` when an actor has them (`summaryOf`), so no store or index change is needed.
- **Not done here:** the roster itself (`FE_S25_06`) waits for both.
