# Issues

Modified: 2026-12-24

One file per issue, named after its id, so two pull requests never edit the same issue list.
An issue's story (its goal and its issue table) is in [docs/stories/](../stories/README.md), and its
role in [ROLES.md](ROLES.md). Ids and how to split an issue: [docs/stories/README.md#ids](../stories/README.md#ids).

Track issue status **only by directory and the story’s Closed issues checklist**. After a flush the checklist alone records closure. Omit status fields and progress summaries.

| Directory | Holds |
| --- | --- |
| [open/](open/) | Issues not merged yet |
| `closed/` | Issues merged (with their `Merged: #<PR>, <date>` line) or dropped (with their `Dropped:` line), until the next flush |

Every closed issue is also ticked in the **Closed issues** checklist at the end of its story file,
with its title and pull request, so it stays visible after its file is flushed.

For [feature delivery](../../ROADMAP.md#feature-delivery), put verification evidence in the test or playtest report. Use `Needs` to link a later override to the verification issue.

## How an issue closes

An issue's pull request targets its story branch and is squash-merged into it
([branches](../../CONTRIBUTING.md#pull-request-rules)). It does not move the issue file, tick the
story, or touch the generated [order.md](order.md).

After the merge, [close-merged-issue.yml](../../.github/workflows/close-merged-issue.yml) finds the
issue from the branch name and:

1. moves it from `open/` to `closed/`, with its `Merged:` line under the heading;
2. ticks it in its story's **Closed issues** checklist: ``- [x] `<issue-id>` <title> (#<PR>, <date>)``;
3. [flushes the batch](#closed-issue-limit) when the tenth file arrives, keeping the story checklist;
4. regenerates the table in [order.md](order.md), and commits all of it to the story branch.

The story PR puts one squash commit on `main`. [Keep the story branch](../../CONTRIBUTING.md#branches-and-retained-history)
to preserve each issue's squash and closure commits. Only the issue PR triggers closure.
Work that needs two issue PRs is two issues. `roadmap-order`
counts a ticked issue as merged, so a flushed issue never blocks the issues that need it.

**Dropping** an issue: move its file to `closed/` with a `Dropped: <reason> (<who>, <date>)` line
and tick it in its story as ``- [x] `<issue-id>` <title> (dropped, <date>)``, in the pull request
that decides it.

## Closed issue limit

**At most 10 issue files may accumulate in `closed/` across all stories.** The tenth
closure triggers a flush of the entire batch. The workflow removes every file whose ID
is ticked in a story’s **Closed issues** checklist. A complete batch leaves zero files.
Git may omit the empty directory until the next closure.

The [workflow settings](../../tools/devops/pyproject.toml) set `flush-closed-issues-at = 10`.
Leave files without a matching tick in place and reconcile them with the merge or drop
record before pruning. For an explicitly requested early flush, verify each issue’s ID,
title and merge or drop details against its own story first. Preserve every checklist entry.

After a flush, read the checklist for closure and run `roadmap-order show` to check
dependencies. To find the last committed file, replace `<issue-id>` with the full ID in
`git log --all -- docs/issues/closed/<issue-id>.md docs/issues/open/<issue-id>.md`.
Use `git show <commit>:<path>` at a revision containing the file.

## Older issues

M0 issues (`SET-NN`) were tracked in Linear before this repo had a tracker and were recovered from
git history; their merge date is the landing commit's. SET-1 to SET-5, SET-23, and SET-24 were not
found in the repo and have no file. Issues with old ids (`M1` to `M6`, `POST`, `APP`, `SET`, `RW`)
are ticked in the milestone files `01-kernel.md` to `08-content.md` (`SET` in `01-kernel.md`, `RW`
in `05-release.md`). Every closed issue up to OPS_S00_20 was flushed by it; read one with
`git log --all -- docs/issues/done/<issue-id>.md`.
