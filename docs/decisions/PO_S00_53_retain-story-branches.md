# PO_S00_53_retain-story-branches Keep merged story branches as the issue history

Date: 2026-12-24
Modified: 2026-12-24

- **Decision:** Extend [OPS_S00_20](OPS_S00_20_story-branch-flow.md). Squash each issue PR into its story branch. After the final closure update, squash the completed story PR into `main` and keep the remote story branch at its merged tip.
- **Why:** The retained tip preserves issue commits and checklist updates behind the single story commit. Issue status stays in the issue directories and story checklists.
- **Verification:** GitHub reports `allow_squash_merge=true` and `delete_branch_on_merge=false`. The [rebase workflow](../../.github/workflows/rebase-open-branches.yml) uses the pinned devops-tools implementation that selects open PRs only [V 2026-12-24].
- **Risk:** GitHub also permits other merge methods. Select **Squash and merge** at both stages. Leave retained branches out of branch cleanup.
