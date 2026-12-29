# FE_S25_06_character-roster-page The character roster

Date: 2026-12-13
Modified: 2026-12-28

- **Decision:** the roster is the existing character list page (`/characters`) with filters, a sort, race and background on each card, a profile mark and select button, and a delete that asks first. [V 2026-12-13: `roster.spec.ts` 19 tests, `character-list.spec.ts` 18, hidden 13, `e2e/characters.spec.ts` on `chromium` and `chromium-wasm`]
- **No new `roster-card` component.** The issue named `ui/roster-card.*`; the existing `rw-entity-card` (FE_S08_20) already shows a character with its meta slot, so race, background, the mark, and the buttons go in that slot. A second card would copy it. [A]
- **Filters:** a name part (case-insensitive, trimmed, plain text), race and background (exact refs, "Any" is none), level from and to (inclusive, 0 is no bound). The race and background lists are the refs the saved characters have. [V 2026-12-13]
- **Sort directions:** name ascending, level highest first, last change latest first, ties by name then id. The issue only named the three sorts, so the directions are mine. [A]
- **Words for a race or background are made from the ref** (`core:background/town_watch` is "Town watch"), because no catalog label is loaded on this page. A module race shows the same way. A catalog label can replace `refWord` later. [A]
- **Delete asks in the page**, not with `window.confirm`: one card asks at a time, "Yes, delete" or "Cancel". The existing Playwright test `entity-card.spec.ts` that deleted at once now confirms. [V 2026-12-13]
- **The profile:** a character is selected through `Characters.select`; removing the profile's character already cleared the profile in both stores (FE_S25_15), and a test now pins it through `Characters.remove`. [V 2026-12-13]
- **Not done:** the empty page offers the creation flow (a "New character" link, always shown) but no prebuilt character, because `GD_S34_16_prebuilt-characters` does not exist yet. The `Import` button is unchanged. [U]
- **Not checked:** the German and Spanish words are machine-written and need a native reader. The look follows the bestiary's filter bar, with no roster mockup to follow. [U]
