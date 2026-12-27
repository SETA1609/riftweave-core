# S00 Process and conventions

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S00 Process and conventions

**Goal:** Issues are easy to file, split, and find: one role per issue, a story for each goal, and tools that read the ids.

**Type:** foundation

**Check it:**

1. `uv run --project tools/devops --locked --no-dev devops-tools roadmap-order --settings-file tools/devops/pyproject.toml show` prints the graph, and no `Needs` names an id no issue has (the tool counts an unknown id as open, so it blocks quietly).
2. Every story file has a Type and Check it ([format](README.md#story-format)).
3. `devops-tools changelog-fragments ... check --branch <issue branch>` passes on an issue branch.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S00_01_issue-splitting-by-role` | PO | Better documentation on how issues should be split, with a table reference | — | M5-76 |
| `PO_S00_54_plan-basic-crafting-story` | PO | Give the basic craft its own story | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_55_plan-workshop-story` | PO | Put the workshop upgrades behind the basic craft | — | PO_S00_51_incremental-feature-delivery |
| `OPS_S00_02_format-data-files` | OPS | Format the data files | M5-52 | M5-51 |
| `PO_S00_56_plan-companion-mount-stories` | PO | Give companions and riding their own stories | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_57_plan-survival-matchup-stories` | PO | Give survival and damage matchups their own stories | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_58_plan-breakthrough-story` | PO | Plan the breakthrough path in S15 | — | PO_S00_51_incremental-feature-delivery |
| `OPS_S00_03_doc-last-changed-stamp` | OPS | Every doc shows when it last changed | M5-53 | — |
| `OPS_S00_04_refresh-stale-story-docs` | OPS | Refresh the story and issue docs after S05 and S06 landed | — | — |
| `OPS_S00_06_faster-python-checks` | OPS | Faster Python checks: reuse validators, cache loot values, run test files side by side | — | — |
| `OPS_S00_07_dispatch-and-string-constants` | OPS | Dispatch by switch or table, and named constants for meaningful strings | — | — |
| `FE_S00_09_frontend-unit-test-gaps` | FE | Unit specs for the frontend code that has none | — | — |
| `PO_S00_10_close-stuck-po-issues` | PO | Close the four PO issues that merged as todo | — | — |
| `PO_S00_52_flush-closed-issues` | PO | Flush closed issues and document the ten-file limit | — | OPS_S00_20_story-branch-flow |
| `PO_S00_11_json-schema-theory` | PO | A theory page on JSON Schema: how it works, why, and for what | — | — |
| `PO_S00_12_file-collection-split-issues` | PO | File the split of a collection into many files | — | — |

| `FE_S00_08_sibling-docs-for-code` | FE | Move the frontend's code comments into sibling Markdown files | — | FE_S11_01_frontend-i18next |

| `FE_S00_05_regenerate-openapi-types` | FE | Regenerate the frontend's API types from the current contract | — | — |
| `OPS_S00_12_code-check-findings` | OPS | Clear the findings of an external code check | — | — |
| `QA_S00_13_unit-specs-start-with-clean-storage` | QA | Every unit spec starts with empty storage, so a saved setting cannot leak between spec files | — | — |
| `PO_S00_13_issue-and-story-bookkeeping` | PO | Close the issues the closer missed, and bring the story tables in line with the issues | — | — |
| `PO_S00_14_file-deferred-issue-splits` | PO | File the splits of the three issues the 2026-12-16 run deferred | — | — |
| `PO_S00_53_retain-story-branches` | PO | Keep merged story branches as the issue history | — | OPS_S00_20_story-branch-flow |
| `PO_S00_18_file-review-high-findings` | PO | File the high findings of the three reviews, and tie the ones an issue already covers | — | — |

| `PO_S00_17_design-review-session-1` | PO | Game design review, session 1: the findings | — | — |

| `PO_S00_16_frontend-review-session-1` | PO | Frontend code review, session 1: the findings | — | — |

| `PO_S00_15_backend-review-session-1` | PO | Backend code review, session 1: the findings | — | — |
| `OPS_S00_20_story-branch-flow` | OPS | One branch per story, issues without a status line, and flushed closed issues | — | — |
| `PO_S00_51_incremental-feature-delivery` | PO | Plan playable core features and their optional overrides | — | OPS_S00_20_story-branch-flow |
| `PO_S00_59_story-types-and-checks` | PO | Give every story a type, and a check a person runs | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_60_checks-for-core-stories` | PO | Say how each core story is checked | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_61_move-issues-to-their-feature` | PO | Move issues to the feature they serve | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_62_modules-over-core-stories` | PO | Name the core story each module overrides | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_63_roadmap-in-check-order` | PO | Order the roadmap by what a person can check | — | PO_S00_51_incremental-feature-delivery |
| `PO_S00_64_focus-in-check-order` | PO | Point the focus line at the check order | — | PO_S00_51_incremental-feature-delivery |

**GitHub:** story [#258](https://github.com/SETA1609/riftweave-core/issues/258); tasks [`OPS_S00_02_format-data-files` #276](https://github.com/SETA1609/riftweave-core/issues/276), [`OPS_S00_03_doc-last-changed-stamp` #277](https://github.com/SETA1609/riftweave-core/issues/277).

**Done when:** every issue above is done, and every open issue has a role id and a story; the tooling reads the new ids; the data files and docs carry their format and modified date.

**Closed issues:**

- [x] `PO_S00_01_issue-splitting-by-role` Better documentation on how issues should be split, with a table reference (#243, 2026-11-18)
- [x] `OPS_S00_04_refresh-stale-story-docs` Refresh the story and issue docs after S05 and S06 landed (#392, 2026-11-20)
- [x] `FE_S00_05_regenerate-openapi-types` Regenerate the frontend's API types from the current contract (#399, 2026-11-20)
- [x] `OPS_S00_06_faster-python-checks` Faster Python checks: reuse validators, cache loot values, run test files side by side (#401, 2026-11-20)
- [x] `OPS_S00_07_dispatch-and-string-constants` Dispatch by switch or table, and named constants for meaningful strings (#432, 2026-11-21)
- [x] `PO_S00_10_close-stuck-po-issues` Close the four PO issues that merged as todo (#476, 2026-11-24)
- [x] `PO_S00_11_json-schema-theory` A theory page on JSON Schema: how it works, why, and for what (#502, 2026-11-27)
- [x] `OPS_S00_12_code-check-findings` Clear the findings of an external code check (#565, 2026-12-09)
- [x] `QA_S00_13_unit-specs-start-with-clean-storage` Every unit spec starts with empty storage, so a saved setting cannot leak between spec files (#604, 2026-12-10)
- [x] `PO_S00_12_file-collection-split-issues` File the split of a collection into many files (#642, 2026-12-13)
- [x] `FE_S00_09_frontend-unit-test-gaps` Unit specs for the frontend code that has none (#652, 2026-12-14)
- [x] `PO_S00_13_issue-and-story-bookkeeping` Close the issues the closer missed, and bring the story tables in line with the issues (#668, 2026-12-16)
- [x] `PO_S00_14_file-deferred-issue-splits` File the splits of the three issues the 2026-12-16 run deferred (#674, 2026-12-16)
- [x] `PO_S00_15_backend-review-session-1` Backend code review, session 1: the findings (#675, 2026-12-16)
- [x] `PO_S00_16_frontend-review-session-1` Frontend code review, session 1: the findings (#676, 2026-12-16)
- [x] `PO_S00_17_design-review-session-1` Game design review, session 1: the findings (#677, 2026-12-16)
- [x] `PO_S00_18_file-review-high-findings` File the high findings of the three reviews, and tie the ones an issue already covers (#678, 2026-12-16)
- [x] `PO_S00_19_docs-without-owner-provenance` The rules documents state rules, not who asked for them (#694, 2026-12-18)
- [x] `OPS_S00_20_story-branch-flow` One branch per story, issues without a status line, and flushed closed issues (#701; ticked by hand, the last pull request into `development`)
- [x] `PO_S00_53_retain-story-branches` Keep merged story branches as the issue history (#707, 2026-12-24)
- [x] `PO_S00_51_incremental-feature-delivery` Plan playable core features and their optional overrides (#705, 2026-12-24)
- [x] `PO_S00_52_flush-closed-issues` Flush closed issues and document the ten-file limit (#706, 2026-12-24)
- [x] `PO_S00_54_plan-basic-crafting-story` Give the basic craft its own story (#709, 2026-12-24)
- [x] `PO_S00_55_plan-workshop-story` Put the workshop upgrades behind the basic craft (#710, 2026-12-24)
- [x] `PO_S00_56_plan-companion-mount-stories` Give companions and riding their own stories (#711, 2026-12-24)
- [x] `PO_S00_57_plan-survival-matchup-stories` Give survival and damage matchups their own stories (#712, 2026-12-24)
- [x] `PO_S00_58_plan-breakthrough-story` Plan the breakthrough path in S15 (#713, 2026-12-24)
- [x] `PO_S00_59_story-types-and-checks` Give every story a type, and a check a person runs (#714, 2026-12-26)
- [x] `PO_S00_60_checks-for-core-stories` Say how each core story is checked (#715, 2026-12-26)
- [x] `PO_S00_61_move-issues-to-their-feature` Move issues to the feature they serve (#716, 2026-12-26)
- [x] `PO_S00_62_modules-over-core-stories` Name the core story each module overrides (#717, 2026-12-26)
- [x] `PO_S00_63_roadmap-in-check-order` Order the roadmap by what a person can check (#718, 2026-12-26)
- [x] `PO_S00_64_focus-in-check-order` Point the focus line at the check order (#720, 2026-12-27)
