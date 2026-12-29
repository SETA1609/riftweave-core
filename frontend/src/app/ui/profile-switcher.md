# profile-switcher.ts

Modified: 2026-12-28

`rw-profile-switcher` (FE_S25_07): the header's current-character switcher — every saved character with its level, the current one (the profile) selected, and picking another makes it the profile.

- **Loads on creation** (`Characters.load()`), tracked as pending work so a test's `whenStable` waits for it; a store that cannot be read leaves the list empty, and it then renders nothing at all.
- **One native select** (not `rw-select-field`, whose stacked label makes the header too tall; the label is visually hidden) named `nav.character`, one option per saved character worded `nav.character_option` with `{ name, level }` (`saved.data.level`), in the list's order (by name). While no saved character is the profile the first entry is `nav.pick_character` (value `''`), and it disappears once one is.
- **Choosing** a character calls `characters.select(id)`; choosing the `''` entry does nothing. The value follows `characters.current()`, so the profile shows after a reload too.
- **Words** are the `nav.*` locale keys in en, de, and es, read through `I18n` and the `t` pipe, so they change with the language.
- **In the navbar** it sits in the bar from 768px and in the menu panel below it ([navbar.md](navbar.md)).

References: [FE_S25_07](../../../../docs/issues/open/FE_S25_07_current-character-profile-page.md), [i18n.md](../i18n.md), [characters.md](../characters.md). [V] 2026-12-27, `profile-switcher.spec.ts`
