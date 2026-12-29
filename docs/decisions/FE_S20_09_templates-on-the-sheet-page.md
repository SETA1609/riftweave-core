# FE_S20_09_templates-on-the-sheet-page A character's templates on the sheet

Date: 2026-12-13
Modified: 2026-12-28

- **Decision:** the panel is `rw-templates-panel` on the play sheet (`play/character`), beside the conditions panel, and runs `character_template` as a session step the sheet saves. [V 2026-12-13: `templates-panel.spec.ts` 16 tests, hidden 9, `play-sheet.spec.ts`, `e2e/templates.spec.ts` and `e2e/play-sheet.spec.ts` on `chromium` and `chromium-wasm`]
- **Not on `sheet.ts`.** The issue names `rw-sheet`, which is the Quick sheet that `FE_S25_13_drop-the-quick-sheet` removes. The play sheet is the page that holds a character in play, and its saved session is what the command fills from. [A]
- **Outside the rules:** a take sets `by: player` and `outside_rules: true`; the button stays off until the box is checked, and the box clears after each take. A template taken that way shows "Outside the rules" on the sheet. A granted one (a GM's grant) shows "Granted by the GM"; the page has no way to grant one. [V 2026-12-13]
- **The rows come from the data file** (`character_templates/core.json`, imported as the rest panel imports `rest/core.json`), because the `catalog` command has no `character_templates` collection. A module's template would not show until the catalog has it. [U]
- **What it adds:** attributes, skills, pools (hp, mp, ap), other modifiers, perks, and tags, each marked as a drawback when it costs the character. The issue named "pools and drawbacks"; stamina is left out as everywhere (FE_S25_12). The words are from the row's keys, not catalog labels. [A]
- **Where each number came from:** every addition sits under the template that gave it, so it is shown with its source. A per-number origin on the derived sheet is the derived command's `modifiers` output, which the page does not show yet. [U]
- **Not done: change form.** The issue lists "change form (for a werebeast)". No form model exists (`GD_S16_10_werebeast-templates` is parked on that decision), so there is nothing to change. [V 2026-12-13]
- **Test changes:** the "shows the held templates" play-sheet test first checked the last step sent; the sheet also re-reads its pool maxima after each step, so it now checks the `character_template` steps. The e2e picks the select by element, not by label, because a select's accessible name includes its chosen option.
