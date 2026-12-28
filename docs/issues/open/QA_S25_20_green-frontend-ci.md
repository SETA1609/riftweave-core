#### QA_S25_20_green-frontend-ci The frontend check passes again (frontend)
- Priority: high
- Needs: —
- Modified: 2026-12-28
- Do: the `frontend` workflow fails on `main`: `openapi.d.ts` is behind the contract, and the play sheet's end-to-end helper reads the log from the `saves` store, though `FE_S27_03` moved it to `steps`.
- Keys: `frontend/src/api/openapi.d.ts`, `savedSession` in `frontend/e2e/play-sheet.spec.ts`
- Files: 5
- Done when: the types match the server and every frontend test passes.
