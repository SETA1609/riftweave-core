# PO_S00_52_flush-closed-issues Flush closed issues and document the ten-file limit

Date: 2026-12-24
Modified: 2026-12-24

- **Decision:** Perform a one-time early flush at the owner's request. Keep the [automatic threshold](../../tools/devops/pyproject.toml) at ten files across all stories.
- **Verification:** The IDs, titles, PR numbers and dates for BE_S01_21 (#696) and BE_S08_36 (#695) match the S01 and S08 checklists [V 2026-12-24].
- **Risk:** Deleting an unticked file could lose the closure record and block dependent issues. [Check the story before pruning](../issues/README.md#closed-issue-limit).
