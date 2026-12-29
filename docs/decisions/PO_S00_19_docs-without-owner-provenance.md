# PO_S00_19_docs-without-owner-provenance The rules documents state rules, not who asked for them

Date: 2026-12-17
Modified: 2026-12-23

- **Decision (owner request, 2026-12-17):** `docs/core/` and `docs/modules/` carry no owner request or decision as prose; that history lives in issues, stories, and decision files. [V 2026-12-17, searched `docs/core` and `docs/modules` for `owner request`, `(owner`, and `owner decision`]
- **Differences:** the same lead-ins remain in `docs/design/`, `docs/backend/`, `docs/reviews/`, `docs/playtests/`, and `docs/decisions.md`, which are for builders. [U] whether the generated SRD (S21) should also strip `[V]`, `[A]`, `[U]` tags and issue ids is its own issue (the SRD generator already does).
- **Risk:** a lead-in named the issue that added a section; that link is now only in `git log` and the issue's `See:`.
