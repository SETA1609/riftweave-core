# FE_S08_44 plan and problem (deleted in the docs commit)

## Problem [V 2026-12-16, review R-014]

The Delete button of a saved game (`saved-games.html`) calls `saves.remove(record.id)` at once. The store deletes the header and every step row: a whole campaign log, no confirm, no undo, beside Resume, Download, and Export. The character list asks first (`character-list.ts` `confirming`, `askDelete`, `confirmRemove`).

## Plan

Contract (the names the tests use), in `SavedGames`:
- `confirming: Signal<string | null>`: the id of the one save being asked about.
- `askDelete(record)`, `confirmRemove(record)` (removes, then closes the question), `cancelDelete()`.
- Locale keys in `locales/saves/*.json`: `confirm_delete` ("Delete {{name}} and its {{count}} steps?"), `confirm_yes` ("Yes, delete"), `cancel` ("Cancel"), in en, de, es.

1. Red (commit 2): the Playwright spec first (`e2e/save-log.spec.ts`: Delete shows the confirm, Cancel keeps the save, Confirm removes it), the Vitest specs (`saved-games.spec.ts`, the old delete test now confirms), and stubs on `SavedGames` that throw.
2. Implementation (one Haiku worker): template, component, three locale files, a few lines of CSS from the design tokens.
3. Docs: sibling `saved-games.md`, decision, fragment, issue to `review`, delete this file.
