# FE_S27_06 plan and problem (deleted in the docs commit)

## Problem [V 2026-12-16, review R-013, read not run]

`Saves.record(session)` writes the session under whichever save is `current` when it runs. A step is read, awaited, then recorded; if `current` changed in between (Playthrough's loop is not stopped on leaving the page, and its button is never disabled), the step's session replaces another save's log and its later steps are deleted.

## Contract

- `Saves.record(id, session)`: writes under `id` when `id` is the current save; otherwise it rejects with words (`... is not the current save`) and writes nothing. No current save also rejects. The one-argument form is refused with words that name the id, so every caller must pass the id it started with.
- `Playthrough`: `running` signal, the Run button is disabled while it runs, and the loop stops when the page is destroyed (`DestroyRef`): no `step` and no `record` after destroy.
- Callers pass the id they started with: `playthrough.ts`, `play-sheet/play-sheet.ts`, `encounter/encounter.ts` (two), `bestiary/bestiary.ts` (two), `play-sheet/spellbook-page.ts`. The id is read before the first await.

## Plan

1. Red (commit 2): the Playwright spec first (`e2e/save-log.spec.ts`: run the playthrough, resume another save, its log is unchanged), Vitest in `saves.spec.ts` and `saves-log.spec.ts` (the 200-step test now passes an id), and a stub on `Saves`: the two-argument overload throws; the one-argument form keeps working until the implementation removes it.
2. Implementation (one Haiku worker): `record`, the seven call sites, Playthrough.
3. Docs: `saves.md`, `playthrough` note, decision, fragment, issue to `review`, delete this file.
