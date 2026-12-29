# FE_S00_08_sibling-docs-for-code Move the frontend's code comments into sibling Markdown files

Date: 2026-12-29
Modified: 2026-12-29

- **Decision:** only comments inside function bodies move to the sibling `.md`. Docstrings (`/** */`) and comments outside functions stay in the code (owner, 2026-12-29). This narrows the request of 2026-11-22 ([frontend.md](../../backend/frontend.md#conventions)).
- **Why:** docstrings belong with the declaration they describe.
- **Decision:** `frontend/scripts/sibling-docs.test.mjs` (`npm run check:docs`) keeps the rule; tool directives stay, and the generated `src/api/openapi.d.ts` is left alone.
- **Verification:** [V 2026-12-29] The changed `.ts` files have the same code tokens as before and `check:docs` passes.
