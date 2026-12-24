#### PO_S00_53_retain-story-branches Keep merged story branches as the issue history
- Merged: #707, 2026-12-24
- Priority: high
- Needs: OPS_S00_20_story-branch-flow
- Modified: 2026-12-24
- Do: Document one squash per issue into its story, then one squash per finished story into main. Retain the remote story branch and remove the instruction to recreate it.
- Files: AGENTS.md, CONTRIBUTING.md, docs/onboarding/README.md, docs/stories/, docs/issues/, docs/decisions/, changes/
- See: docs/decisions/OPS_S00_20_story-branch-flow.md, .github/workflows/close-merged-issue.yml, .github/workflows/rebase-open-branches.yml
- Done when: Contributor and agent instructions agree on both PR targets, both squash merges and keeping the story branch after its PR merges. Verify repository settings and workflow behavior.
