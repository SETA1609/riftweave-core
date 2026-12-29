# Contributing to Riftweave

Modified: 2026-12-29

Thanks for your interest in Riftweave! This repository is a **data-oriented,
engine-agnostic cRPG ruleset**. The product *is* the data: a set of JSON files
describing attributes, skills, perks, effects, spells, items, and ancestries,
governed by JSON Schemas.

Because the rules live as plain data rather than code, the same ruleset can drive:

- **Computer games** — game engines that load these definitions at runtime.
- **Tabletop / TTRPG play** — virtual tabletops, character-sheet tools, and
  generators that consume the same JSON, or referees reading it directly.

Keep this dual audience in mind: prefer rules expressed as **declarative data** over
behavior that only makes sense inside one engine, and write descriptions that read
clearly to a human at the table as well as to a program.

## Getting set up

New here? Start with [docs/onboarding/](docs/onboarding/README.md).

```bash
pip install -r ruleset/requirements.txt
python ruleset/scripts/validate.py        # validate every data file against its schema
```

The validator checks **all** data files and exits non-zero on any failure. CI
(`.github/workflows/validate-ruleset.yml`) runs it on every push/PR that touches
`ruleset/`, `docs/core/`, `docs/stories/`, `docs/issues/`, `docs/backend/`, `backend/`, `.github/`, or the
`Dockerfile`. A change is not ready until validation is green.

You can also run it via Docker: `docker build -t riftweave-validate . && docker run --rm riftweave-validate`.

For day-to-day work, the dev toolchain mounts your checkout (uv, plus docker or podman):

```bash
./scripts/container-image.sh
./scripts/validate.sh
./scripts/test.sh
```

See [tools/devops/README.md](tools/devops/README.md) for the shell, the agent container, and logs.

To look at the traces, metrics, and logs of a local run, start `./scripts/observe.sh` and run `./scripts/app.sh --observe` ([observability.md](docs/backend/observability.md#local-stack)). Development only.

## How the data is organized

- `ruleset/schemas/*.schema.json` — JSON Schema (draft-07) definitions.
- `ruleset/data/<collection>/*.json` — the game data, each wrapped in a single named
  array (`{ "skills": [...] }`, `{ "effects": [...] }`, …).
- `ruleset/schemas/schema.json` — **shared vocabulary**: the `ability` enum, the
  `color` magic-school enum, the `appliedEffect` shape, `diceExpression`,
  `percentile`, and `sourceRef`. Reference these via `schema.json#/definitions/...`
  rather than redefining them.

See [`docs/modules/progression.md`](docs/modules/progression.md) for the full system
overview (classless, d100 roll-under, 8 attributes, point-buy + tagged skills, perks,
9 color magic schools, and the shared effect pool).

## Which document wins

`docs/core/` wins over `docs/modules/` when they disagree; fix the loser. An
implementation that disagrees with the golden vectors in `ruleset/tests/vectors/` is
wrong. [ROADMAP.md](ROADMAP.md) owns scope and `docs/stories/` owns the work.
`docs/archive/` is history and decides nothing.

## Rules for changes

1. **Schema first.** Every schema sets `additionalProperties: false`. To add a new
   field to any data entry, add it to the schema *before* the data, or validation
   fails.
2. **Declare `$schema`.** Each data file must have a `$schema` field with the
   relative path to its schema (files without it are skipped, not validated).
3. **Keys are `snake_case`** matching `^[a-z_][a-z0-9_]*$` and should be stable.
   Cross-references are namespaced strings (`core:<category>/<key>`). JSON Schema cannot
   check them, so `validate.py` fails on one that does not resolve
   ([integrity.md](docs/core/integrity.md)). A rename still breaks consumers outside
   this repo.
4. **Use the shared effect pool.** Spells, consumables, and ingredients reference
   effects by key from `data/effects/core.json`; respect each effect's `channels`.
   Don't define effects locally in another system.
5. **Keep the established conventions.** Magic uses color-named schools
   (`red_magic`…`black_magic`), never Elder Scrolls school names; skills are
   point-buy (not use-leveled); tag skills are a +2/point discount. See
   [`docs/modules/progression.md`](docs/modules/progression.md) before reworking
   magic/skills/perks.
6. **Match surrounding style.** Mirror the existing JSON formatting (e.g. compact
   one-line entries where a collection already uses them) and comment/description
   density.
7. **A description says only its row's numbers.** A feature's description may restate
   its own values ("+10 to deception", "20% less mana"), but a number from another
   table is named instead ("at the first extra strike's penalty"), and a number the row
   does not hold fails `validate.py`
   ([gate 9](docs/core/integrity.md#9-a-description-says-only-its-rows-numbers)).
8. **Translations** ([who reviews](docs/backend/frontend.md#languages)): the owner reviews German and Spanish; anyone may add a language, or change another, in a PR with only its file in every locale folder (one folder per area, [frontend.md](docs/backend/frontend.md#languages)) and its `LANGUAGES` entry.

## Workflow

Every issue that adds or changes a rule follows five steps, in this order. Each step is
its own commit in the issue's PR, so a reviewer can see that the spec and the failing
vector existed before the rows.

1. **Spec.** Write the rule in `docs/core/` (kernel) or `docs/modules/` (module) in your
   own words, with [verification tags](#verification-tags). Name the inspiration it
   mirrors, if any, and how it differs.
2. **Schema.** Add or extend the schema and the shared vocabulary in `schema.json`.
   Existing data still validates.
3. **Vector.** Write the golden vector(s) in `ruleset/tests/vectors/`
   ([vectors.md](docs/core/vectors.md)): input actor, modifiers, seeded roll, expected
   result. They fail against the Python reference; the commit message records the
   failing run.
4. **Data.** Add rows and the reference code (`ruleset/scripts/*_reference.py`) until
   `validate.py` and the vectors pass, without changing the vectors. A rule that adds or
   changes a function also updates its command in `backend/contract/` and its Go code in
   `backend/` (`cd backend && go test ./...`), in the same pull request. If a vector turns
   out wrong, fix it in its own commit before this one and say why.
5. **Review.** Read the result against the spec and list every difference in the PR
   description, as a bug (fix it) or intended (say why).

Content-only issues (new rows under an existing schema and kernel, such as more perks or
monsters) skip steps 1 to 3. Tooling issues use the same steps with tests in place of
vectors.

### Pull request rules

1. **One issue, one PR.** The PR does what the issue says and nothing else. No branch
   without an issue; if work has none, add its file first ([docs/issues/](docs/issues/README.md)).
2. **At most 20 changed files** per PR, as `git diff --stat` counts them. A file with 5 or
   fewer changed lines does not count. If the counted files grow past 20, split the issue,
   by role first (a `BE` and an `FE` issue in the same story, [ids](docs/stories/README.md#ids)).
   Content-floor issues (perks, spells, monsters) split by color, level band, or skill.
   A merged PR always closes its issue, so work that needs two PRs is two issues: a rule issue
   that also changes the backend is a `GD` issue and a `BE` issue that needs it, not one issue
   in two PRs. (The old `<issue-id>-ruleset-<slug>` and `<issue-id>-backend-<slug>` branches
   are gone: a suffix after a role id reads as part of the id.)
3. **Each PR leaves its story branch green.** `validate.py` and `./scripts/test.sh` pass at the PR's
   last commit.
4. **Docs in the same PR.** A change to a rule, a decision, or a tag updates the matching
   doc. Record decisions in `docs/decisions/<issue-id>.md`, one file per issue
   ([format](docs/decisions/README.md)); `docs/decisions.md` is the frozen log before 2026-11-04.
5. **Issue tracking and changelog.** Only `docs/issues/open/`, `docs/issues/closed/` and the story’s
   **Closed issues** checklist track status. Omit manual status fields. The issue’s PR adds a changelog
   fragment, `changes/<issue-id>.md` ([rules](changes/README.md)), and does not edit
   [CHANGELOG.md](CHANGELOG.md); CI checks that the branch's issue has one. The owner moves the
   fragments into the changelog at a release. After the merge into the story branch, a workflow
   closes the issue and ticks it in its story ([how](docs/issues/README.md#how-an-issue-closes)).
6. **Names.** An issue id is `<ROLE>_<STORY>_<ISSUE>_<short-description>`, e.g.
   `BE_S07_03_character-list-cli`, with one role from [ROLES.md](docs/issues/ROLES.md)
   ([ids and splitting](docs/stories/README.md#ids)). The branch is the full issue id and
   nothing else, because the changelog check and the closing workflow read the id from it. A story branch
   is the story file's name without `.md` (`S01-release-gates`). People and agents use the same names; there is no `agent/<name>/` prefix.
   PR title `<issue-id> <title>`. Pick work from
   `roadmap-order show`
   ([order](docs/stories/README.md#order)).
7. **Describe it for both audiences.** Say *what rule or content* changed and why, so
   programmers and game designers reviewing the PR can follow it.
8. **AI is a tool, and a human reviews.** A person reads every change before it is
   committed ([AI rules](docs/onboarding/ai.md)).

### Branches and retained history

`main ← story PR (squash) ← issue PR (squash)`

Create the story branch once from the latest `main`, using its story filename without
`.md`. Branch each issue from the current story tip. Give each issue its own PR targeting
that story branch and choose **Squash and merge**. Check the base before opening the PR,
since GitHub defaults to `main`.

| PR head | PR base | Merge method |
| --- | --- | --- |
| `BE_S14_07_casting-makes-summon-records` | `S06-bound-weapons-summoners` | Squash and merge |
| `S06-bound-weapons-summoners` | `main` | Squash and merge |

Each issue merge runs the [closing workflow](docs/issues/README.md#how-an-issue-closes)
on the story branch. Wait for the final checklist and order update. When the story is
complete, open its PR against `main` and choose **Squash and merge**. Only story branches
target `main`. The story carries its issues' changelog fragments.

**Keep the remote story branch after the PR merges.** Leave it at the merged tip. Do
not delete it, reset it to `main`, recreate it or rebase it during cleanup. The single
commit on `main` records the story. The retained branch preserves each issue's squash
commit and the workflow commits between them. To inspect that history after fetching,
use `git log --first-parent --oneline origin/<story-branch>` with the story branch name.

For issue status, consult the [issue directories and story checklist](docs/issues/README.md).
The rebase workflow follows open PRs only.

Open issue pull requests are rebased onto their story branch after every push to it, and open
story pull requests onto `main` after every push to `main`
(`.github/workflows/rebase-open-branches.yml`). Conflicts where both sides only added
lines to a story file, `docs/decisions.md`, `docs/core/vectors.md`, or `CHANGELOG.md` keep
both, the branch's lines first. Pull requests do not touch the generated `docs/issues/order.md`;
`close-merged-issue.yml` regenerates it after each merge. Any other
conflict leaves the branch for a person. Because of it, an open branch can move under you: run `git pull --rebase` before committing on it.

### Document dates

Every doc shows when it last changed. Run `./scripts/stamp-modified.sh` before staging changed documents. It compares with `origin/main` by default; on an issue branch use `./scripts/stamp-modified.sh --base origin/<story-branch>`. Check with `python ruleset/scripts/check_modified.py --base origin/<story-branch>`, which CI runs on every pull request that touches Markdown. A changed document's date is no earlier than the merge base's commit date and no later than today. A rename without content changes keeps its date.

Put `Modified: YYYY-MM-DD` in the paragraph after the title, or first in a document without a title. Decision records put it directly under `Date:`. Issues use a bullet after `Needs`. Changelog fragments, the generated issue order and the frozen decision log are exempt.

### Verification tags

Design docs mix checked facts with intentions. Tag claims that a reader might rely on:

- **[V]** verified: checked against the data, a vector, or a cited source in this change,
  with the date (`[V 2026-10-31]`).
- **[A]** assumption: a design intent or a default not yet backed by a vector or decision.
- **[U]** unverified: taken from memory or an outside source not yet checked.

Check **[A]** and **[U]** before building on them. A PR that confirms one changes it to
**[V]**. `devops-tools fetch-docs` fetches a cited source, pinned to a commit, for checking
([AGENTS.md](AGENTS.md#workflow-and-pull-requests)).

### Naming

A name says what the thing is or does without opening it. One concept, one word, the same
in every layer: the schema property, the JSON key, the doc term, and the reference code use
one name.

- **Entry keys** are `snake_case`, spelled out, with the established prefixes
  (`damage_fire`, `fortify_strength`, `potion_minor_healing`). No invented abbreviations or
  dropped vowels (`dmg`, `pot`, `mgr`).
- **Allowed abbreviations** are the game's own terms: the ability enum (`str`, `per`, `end`,
  `int`, `wil`, `agi`, `cha`, `lck`), `hp`, `mp`, `sp` (stamina), `ap`, `dr`, `xp`, `crit`, `id`,
  `min`, `max`. Anything else is spelled out, coins included (`copper`, `silver`, `gold`,
  `platinum`), so no abbreviation names two things.
- **Property names are `snake_case`** in every schema and data file (`base_key`,
  `duration_type`, `dr_base`), the same as entry keys. `validate.py` and `test_integrity.py`
  fail a `camelCase` property (DE_S02_01). JSON Schema's own keywords (`additionalProperties`,
  `oneOf`) are not properties and keep their spelling.
- **Units in the name** only when a number is not in the neutral unit for its kind. The
  neutral units are units (distance, one square), seconds (time), and weight units
  ([contract.md](docs/core/contract.md#distance)), so `range`, `duration`, and `weight` carry
  no suffix; a number in another unit says so, as `duration_turns`.
- **Original names for perks, maneuvers, and traits.** Core is a public SRD, so a name is
  our own, never a feat, perk, or ability name from another game. Plain words and
  real-world terms stay (berserker, riposte, backstab, sniper). Do not use (M5-67):
  `toughness`, `alert`, `iron_will`, `lucky`, `quick_draw`, `spell_penetration`,
  `second_wind`, `light_foot`, `gunslinger`, `deadeye`, `power_attack`, `cleave`, `duelist`,
  or any other name you know from a published game. When in doubt, pick another name.
- **Booleans read as questions:** `is_ranged`, `has_reach`, `requires_concentration`.
- **No vague names:** not `data`, `info`, `misc`, `common`, `other`, `extra`, `stuff`.
- **Python** (scripts, tools) follows PEP 8 casing and the same rules: verb + object
  function names (`resolve_equipment_bases`, `compute_derived_hit_points`), tests named as
  sentences (`test_crit_on_roll_under_five_is_tagged`).
- **Renaming a key is breaking.** It goes in its own issue and is marked **(breaking)** in
  the changelog.

### JSON format

Every JSON file is plain JSON (no comments, no trailing commas), so any reader parses it. One
formatter lays it out, `ruleset/scripts/format_json.py`, so a diff shows a change and not a
restyle:

- **Indent** 2 spaces.
- **One line when it fits.** An object or array whose one-line form fits in 100 columns, at
  its indent and with its key and comma, stays on one line: `{ "target": "hp", "op": "add",
  "value": 15 }`, `["fire", "cold"]`. Otherwise each member goes on its own line, and the rule
  applies again inside.
- **Spaces inside an object's braces** on one line; none inside an array's brackets.
- **Nothing is reordered or rewritten.** Keys stay in the order written, numbers keep their
  spelling (`1.0` stays `1.0`), strings are never wrapped, so a long `description` may pass
  100 columns, and UTF-8 stays UTF-8 (no `\u` escapes).
- **One trailing newline.**

`./scripts/format-json.sh` formats the paths in `ruleset/scripts/format_paths.txt`, or the
paths it is given; `--check` only lists the files it would change and fails if there are any.
CI runs the check on the listed paths, so a listed file cannot drift. Formatting a formatted
file changes nothing. The list holds all of `ruleset/`. A line that starts with `!` leaves a
path out: the fixtures that hold a program's own output, byte for byte (`author/`, `files/`,
`settings/` under `ruleset/tests/fixtures/`), whose tests own their layout.

## Releasing

The owner releases; a release is its own pull request, for its own issue (M5-62). Before 1.0 a
release moves the MINOR (`0.1.0` to `0.2.0`), or the PATCH for a fix
([ROADMAP.md](ROADMAP.md#versions-and-releases)).

1. **Branch** the release issue from its story branch, made from the latest `main`.
2. **Fragments:** `$DT changelog-fragments $S release --section-title "v<version>"` moves them
   into `CHANGELOG.md` ([changes/README.md](changes/README.md#releasing)), then add the release
   issue's own fragment.
3. **Version:** write `<version>` to `VERSION`, run `cd backend && go generate ./core`, set
   `version` in `frontend/package.json` (and its two lines in `package-lock.json`), and run
   `go test ./core -run TestTheExportsMatchTheirFixtures -update` for the author fixture.
   `go test ./core` fails until all of them agree.
4. **Keys:** `python ruleset/scripts/key_diff.py v<last version> WORKTREE` lists the removed
   keys; each needs a **(breaking)** bullet in the new section that names it.
   `python ruleset/scripts/release_check.py v<version> --previous v<last version>` runs the
   same check the workflow runs.
5. **Squash and merge** the release issue PR into its story branch, then the story PR into `main`. Keep the story branch for its history.
6. **Tag** the merge commit on `main`: `git tag v<version> && git push origin v<version>`.
   `release.yml` checks the tag against `VERSION`, the changelog section, and the key diff, and
   creates the GitHub release with that section as its notes; `pages.yml` publishes the app.

## Submitting

- Work on an issue branch from its story branch and open a pull request against the story branch.
- Make sure `python ruleset/scripts/validate.py` passes and that any new
  cross-references (effects, skills) resolve.

## Licensing of contributions

Riftweave is dual-licensed (see [LICENSING.md](LICENSING.md)): **Apache-2.0** for
software/tooling and **CC BY 4.0** for content/documentation. Unless you state
otherwise, contributions you submit are provided under these same licenses —
inbound matches outbound.

## Code of Conduct

By participating, you agree to abide by our [Code of Conduct](CODE_OF_CONDUCT.md).
