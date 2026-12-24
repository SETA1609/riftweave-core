#### PO_S00_52_flush-closed-issues Flush closed issues and document the ten-file limit
- Merged: #706, 2026-12-24
- Priority: medium
- Needs: OPS_S00_20_story-branch-flow
- Modified: 2026-12-24
- Do: Flush the current closed files after verifying their story checklists. Document the automatic ten-file threshold, how to verify an early flush and how to recover a file from Git.
- Files: docs/issues/README.md, docs/issues/closed/, docs/stories/S00-process-and-conventions.md, docs/decisions/, changes/
- See: tools/devops/pyproject.toml, .github/workflows/close-merged-issue.yml
- Done when: Both existing closures remain discoverable from their stories, issue ordering is unchanged, and a temporary run verifies that the tenth closure clears the batch.
