# FE_S08_44_confirm-before-deleting-a-save Deleting a saved game asks first (frontend)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** the character list's two-step confirm, inline in the row: Delete becomes the question naming the save and its step count, with Yes, delete and Cancel. One save at a time (`confirming` holds its id). No undo; the question is the protection. [A]
- **Why:** review R-014: one click lost a whole campaign log. [V 2026-12-16, `saved-games.spec.ts` 16/16, `e2e/save-log.spec.ts` 3/3 on chromium, `ng build`; full Vitest 49 of 50 files, the one failing file is `api.spec.ts`, which needs the wasm build]
- **Open:** the German and Spanish strings are machine-written and not reviewed by a native speaker [U]. The wasm project of Playwright was not run [U].
