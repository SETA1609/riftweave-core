#### FE_S01_12_trained-skill-creation-step Pick the trained skill on the background step (frontend)
- Dropped: superseded by PO_S01_17_file-flat-background-issues: backgrounds give flat bonuses to at least three skills with no trained-skill choice, so there is no choice to take (owner, 2026-12-11).
- Priority: medium-high
- Needs: BE_S01_11_trained-skill-creation-command
- Modified: 2026-12-11
- Do: The browser half of `BE_S01_11_trained-skill-creation-command`: the background step of the creation flow shows the background's trainable skills and the player picks one; the skills step shows it at +20, marked as trained. Locales for every language the app ships.
- Keys: none
- Files: ~6 (frontend/src/app/creation/ (flow, step, spec), frontend/src/app/creation/locales/, frontend/e2e/creation.spec.ts, docs/decisions/FE_S01_12_trained-skill-creation-step.md)
- See: docs/backend/frontend.md#conventions, docs/issues/done/FE_S25_05_creation-flow-page.md
- Done when: a character made in the app with a trained skill is saved with it, the unit and end-to-end tests pass.
