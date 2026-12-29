# PO_S00_13_issue-and-story-bookkeeping Close the issues the closer missed, and bring the story tables in line

Date: 2026-12-16
Modified: 2026-12-16

- **Found:** `close-merged-issue.yml` finds an issue from the branch name. #628 (`PO_S20_15`) also carried `GD_S20_13`, `BE_S20_14`, and `BE_S20_12`, and #618 (`BE_S08_15`) carried `GD_S08_14`, so those four stayed in `open/` at `Status: review` though their decisions and fragments merged. [V 2026-12-16, `git log` of their decision files]
- **Decision:** move the four to `done/` with `Merged: #628, 2026-12-12` and `Merged: #618, 2026-12-11`. A PR that finishes several issues should say so in its title or body; the closer still reads only the branch. [A]
- **Story tables:** a row's title and, for an open issue, its `Needs` follow the issue file, which is the source (the S32 titles were cut short when filed, three template-naming `Needs` were added to issues but not to the story). `PO_S02_12` and `PO_S02_14` (my filings) were missing from S02. [V]
- **Not touched:** `docs/issues/order.md` (generated), the `dropped` issues, the legacy ids, and story prose such as the S06 status line.
- **A check worth keeping:** the script that found these (open issues with a merged PR, rows that differ from their issue, issues absent from their story) could be a test in `ruleset/scripts/`; filing it is the next step if you want it. [U]
