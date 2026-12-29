# OPS_S00_03_doc-last-changed-stamp Every doc shows when it last changed

Date: 2026-12-29
Modified: 2026-12-29

- **Decision:** every tracked `.md` but `changes/`, `docs/issues/order.md` and `docs/decisions.md` carries a `Modified:` date ([document dates](../../CONTRIBUTING.md#document-dates)). Existing docs are backfilled with the date of the last commit that changed them.
- **Why:** a reader can tell how old a page is without the git log.
- **Decision:** generated pages keep their date when they are rewritten, so the generator tests stay stable.
- **Risk:** two open pull requests that bump the same doc conflict, and the rebase workflow leaves such a branch for a person; take the later date.
- **Risk:** `close-merged-issue.yml` ticks a story file without bumping its date [A], so a story pull request can fail the check until someone runs the stamp script on the story branch.
