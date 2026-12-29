#### FE_S00_08_sibling-docs-for-code Move the frontend's code comments into sibling Markdown files
- Merged: #734, 2026-12-29
- Priority: low
- Needs: FE_S11_01_frontend-i18next
- Modified: 2026-12-29
- Do: Owner request, 2026-11-22, narrowed 2026-12-29: a comment inside a function body under `frontend/src/` that explains behavior moves to the sibling `<name>.md` with a `Modified:` line, and the `.ts` file gets one pointer line (`// See <name>.md.`). Docstrings (`/** */`) and comments outside functions stay. Specs (`*.spec.ts`) keep their comments and get no sibling (owner, 2026-11-22). A refactor: no behavior changes, and no comment is dropped without its content moving to the `.md` ([frontend.md#conventions](../../backend/frontend.md#conventions)).
- Keys: one `<name>.md` beside each `<name>.ts`
- Files: ~30 (frontend/src/app/*.ts and their .md)
- See: docs/backend/frontend.md#conventions, frontend/src/app/i18n.md
- Done when: no function body in a `.ts` file under `frontend/src/` but a spec has a comment other than a docstring or a tool directive; every file with a pointer line has its sibling `.md`; `ng build`, the Vitest specs, and the Playwright specs pass unchanged.
