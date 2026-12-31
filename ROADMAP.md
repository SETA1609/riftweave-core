# Roadmap

Modified: 2026-12-31

The core SRD is **finished** when it is tagged `v1.0.0` and every item under
[Definition of finished](#definition-of-finished) is true. This file is the source of truth for
scope. [Stories](docs/stories/README.md) define the work. Only the [issue directories](docs/issues/README.md)
and each story’s **Closed issues** checklist track issue status.

## What "core SRD" means

Riftweave is data plus schemas plus docs, served by a reference backend that adds no rules
(story APP). There is no game engine here. The core is finished when a
programmer who has never seen this repo could build a game, or a referee could run a table,
from `ruleset/data/`, `ruleset/schemas/`, `docs/core/`, and the golden vectors alone, and a
second implementation that disagrees with the vectors is wrong.

**In core (1.0):** the kernel contract, d100 resolution, derived stats, the AP action budget,
modifiers and conditions, creation and level 1 to 30 progression, combat, casting, equipment,
economy and loot, a bestiary, hazards, and the guides to use them.

**Optional extensions** include split armor, crafting stations and quality, alchemy,
enchanting, breakthroughs, factions, companions, vehicles, survival, psionics and alignment.
Core runs without any of them. A basic action can ship in core after 1.0. Its placement in
core says what it requires, independently of its release date.

**Release scope.** The checks below decide when a feature is usable. The existing
[SRD release criteria](#definition-of-finished) still decide the tag. The alpha playtest
depends on sessions and dev mode. New human workflows use the web app. The terminal UI is
frozen. Optional expansions and hosted services do not block the core SRD.

**Out of scope for this repo:** game engines and virtual tabletop code. A Zig or other second
implementation is the long-term conformance proof, but it lives elsewhere. The 1.0 gate is that
the vectors fully specify the kernel, not that a second implementation exists.

## Feature delivery

Start with one action a player or GM can finish using core alone. Follow **rules → backend →
frontend → MCP and servers** in the [story and issue tracker](docs/stories/README.md#story-and-issue-format).
Carry one starting save, fixed inputs and rolls, expected result and refusal through all four stages.

| Stage | What to verify before handing off |
| --- | --- |
| Rules (GD, DE) | Write the spec, schema, failing vector and keyed rows. Validate the data and run success and boundary cases in Python. |
| Backend (BE) | Run the same vector through the Go command contract and agent CLI. Compare results, errors and state changes. Expose the operation to HTTP, WebAssembly and the command registry. |
| Frontend (FE) | Complete the action on the Angular page over HTTP and WebAssembly. Display the command result, handle refusal, then reload the saved state. |
| MCP and servers (QA) | Repeat from the original save through [HTTP](docs/backend/api.md) and [stdio MCP](docs/backend/mcp.md). Use `search` to discover the function and `execute` to run a plan. Repeat through [WebMCP](docs/stories/S01-webmcp-page-tools.md) where supported. |

Compare the HTTP `POST /v1/commands/{command}` result with the corresponding plan step and
the page. A refusal must leave state intact. Replay logged steps and compare the resulting
actor. Record the fixture, module selection, command, page, plan and observed results in
the final issue's test or playtest report. A discrepancy keeps the feature open. Reuse an
existing command and page when they already cover the action. The same checks still apply.

### Optional complexity

Plan extra choices in a separate story that starts after the core scenario passes. Its first
issue depends on the core verification issue. Identify the core keys it replaces in the
manifest's [`overrides`](docs/core/overrides.md). Reject undeclared duplicates and resolve
declared replacements in load order. Run the same four stages again. Run the original
fixture with the module absent, installed but disabled, enabled, and disabled again. Only
the enabled run may differ from core. If a save needs a missing module, preserve it and
explain what the player needs to load it.

### Feature sequence

A story's number is its place here: finish the lowest open story first. A story is done when
you have run its **Check it** steps
([story types](docs/stories/README.md#story-types-and-when-a-story-is-done)).
[S00](docs/stories/S00-process-and-conventions.md) records what is done and how the plan changed.

| Phase | Stories | What you get |
| --- | --- | --- |
| 1. Tooling | [S01](docs/stories/S01-webmcp-page-tools.md), [S02](docs/stories/S02-check-tools.md), [S03](docs/stories/S03-retire-the-terminal-app.md), [S04](docs/stories/S04-app-environments.md), [S05](docs/stories/S05-observability.md), [S06](docs/stories/S06-localization.md), [S07](docs/stories/S07-visual-design-system.md) | The tools to check every rule in the web app and through an agent. |
| 2. Audit and modules | [S08](docs/stories/S08-rule-parity-audit.md), [S09](docs/stories/S09-modules-and-presets.md), [S10](docs/stories/S10-melee-tactics-module.md), [S11](docs/stories/S11-tactical-ap-module.md) | Every rule is listed, a player picks the full or the beginner game, and the finished rules are split. |
| 3. Parity with the existing rules | [S12](docs/stories/S12-buy-carry-equip.md), [S13](docs/stories/S13-files-between-apps.md), [S14](docs/stories/S14-perk-model-and-builds.md), [S15](docs/stories/S15-play-sessions.md), [S16](docs/stories/S16-ranged-combat.md), [S17](docs/stories/S17-bound-weapons-summoners.md), [S18](docs/stories/S18-frontend-parity.md), [S19](docs/stories/S19-custom-monsters-and-templates.md), [S20](docs/stories/S20-custom-content-printing.md), [S21](docs/stories/S21-homebrew-and-overrides.md), [S22](docs/stories/S22-campaigns-as-modules.md) | Every rule that exists can be used in the backend, on a page, and by an agent. |
| 4. The rest of the beginner game | [S23](docs/stories/S23-materials-module.md), [S24](docs/stories/S24-spell-building-module.md), [S25](docs/stories/S25-wilderness-module.md), [S26](docs/stories/S26-full-skills-module.md) | Materials, spell building, hazards and the full skill list become modules. |
| 5. SRD 1.0 | [S27](docs/stories/S27-play-level-1-to-30.md), [S28](docs/stories/S28-release-gates.md) | A character plays well from level 1 to 30, and `v1.0.0` is tagged. |
| 6. New rules, after 1.0 | [S29](docs/stories/S29-basic-crafting.md), [S30](docs/stories/S30-crafting-workshops.md), [S31](docs/stories/S31-whole-set-armor.md), [S32](docs/stories/S32-split-armor-module.md), [S33](docs/stories/S33-physical-matchups.md), [S34](docs/stories/S34-weapon-advantage-module.md), [S35](docs/stories/S35-persistent-companion.md), [S36](docs/stories/S36-mounted-movement.md), [S37](docs/stories/S37-survival-needs.md), [S38](docs/stories/S38-optional-modules.md), [S39](docs/stories/S39-table-module.md), [S40](docs/stories/S40-threat-rating.md) | One story per rule. A module follows the core story it overrides. |
| 7. Content | [S41](docs/stories/S41-content-perks-spells.md), [S42](docs/stories/S42-content-bestiary-table.md) | More perks, spells, monsters, and items. |
| 8. The SRD book | [S43](docs/stories/S43-generated-srd.md) | The rules as a PDF and an in-app reader. |
| 9. Redesign and fixes | [S44](docs/stories/S44-redesign-and-frontend-fixes.md) | The web app redesigned where it needs it, and its bugs fixed. |
| 10. Online, always last | [S45](docs/stories/S45-online-rooms.md), [S46](docs/stories/S46-game-log-and-maps.md), [S47](docs/stories/S47-accounts-and-sync.md) | Rooms, the shared log and maps, accounts, and sync. |
| 12. A second implementation | [S49](docs/stories/S49-rules-from-docs-alone.md) | Everything a second implementation needs, in the docs, schemas and vectors. |

Story issues' `Needs` lines still decide what can start. The arena and combat rules currently
sum worn armor pieces [V 2026-12-24]. S31 must carry saved characters and replays over before
it changes that default.

## Definition of finished

All of these are checked by a person or by CI. None is a feeling.

1. **Closed kernel.** Every core rule is rows plus a formula or modifier, and has at least one
   golden vector. No rule exists only as prose. (M1)
2. **One authority.** `docs/core/` wins over `docs/modules/`. No doc contradicts it. (M1, M5)
3. **Playable end to end.** One actor can be created, equipped, led from level 1 to 30, fight,
   cast, take and clear conditions, rest, loot, buy, and sell using only core rows. The
   reference playthrough chain passes. (M2 to M5)
4. **Content floors met.** Proposed targets, to be adjusted by decision, not by drift:
   60 perks, 45 spells (5 per color), 40 monsters across levels 1 to 30 and all five phases,
   at least 3 weapons per weapon skill, 12 accessories, 20 consumables, 10 hazards.
5. **Gates green.** CI runs validate, unit tests, and every vector on each PR. All
   cross-reference categories are checked. No schema accepts a bare string where a key belongs.
6. **Stable keys.** A versioning policy exists. Renaming or removing a key is a breaking change,
   marked in the changelog and detectable by a key diff between tags. (M5)
7. **Documented for use.** A quick start for players and a GM section exist. README, AGENTS, and
   CONTRIBUTING match the repo. (M5)
8. **Legally clean.** Licence, attribution, and `source` audit is done. (M5)

## Where we are

Use the [story index](docs/stories/README.md#files) for active work. The milestones below
retain release scope and historical issue references.

Content today, for scale: 171 features, 75 spells, 59 monsters, 3 recipes, 13 accessories,
24 consumables, 44 skills, 12 races, 8 backgrounds.

## M1 Kernel closed

**Exit:** items 1 and 2 of the definition hold. Every kernel function has a vector, combat and
progression are data, and CI enforces it. This is the highest-leverage milestone: content
written before it must be rechecked after.

See the [kernel milestone](docs/stories/01-kernel.md).

## M2 Characters

**Exit:** a character can be built and advanced from level 1 to 30 with real choices. Perk,
skill, race, background, and equipment floors are met, and two multi-level characters are
vectors.

See the [character milestone](docs/stories/02-characters.md).

## M3 Combat and magic playable

**Exit:** a combat and a casting round can be run at any level using only core rows.
Optional mechanics (cover, called shots, counterspell, and the like) are each either core with
vectors or a named module.

See the [combat and magic milestone](docs/stories/03-combat-magic.md).

## M4 World

**Exit:** buy, sell, loot, and fight monsters across levels 1 to 30, with hazards. Prices,
treasure, and monster stats are consistent under checkable balance bands.

See the [world milestone](docs/stories/04-world.md).

## M5 Release 1.0

**Exit:** The release criteria hold, the [S27](docs/stories/S27-play-level-1-to-30.md) level-one fight passes in the app and through MCP, and `v1.0.0` is tagged.

See the [release milestone](docs/stories/05-release.md).

## M6 Content parity

**Exit:** after `v1.0.0`, core content reaches the size of the D&D SRD 5.2, counted the way Riftweave builds content from parts, and the rules run well at a table: about 220 perks, about 200 spells over about 150 effects, about 150 base monsters, about 100 named items, encounter budgets, travel, pre-built characters, and a logged tabletop playtest. Not a 1.0 gate.

See the [content milestone](docs/stories/08-content.md).

## APP Reference backend

The Go core serves the same command contract to the agent CLI, Angular over HTTP or
WebAssembly, and the two MCP tools. The Python reference and Go share the vectors.
Each feature story owns delivery across these interfaces. [S01](docs/stories/S01-webmcp-page-tools.md)
provides the shared tools.

See the [backend milestone](docs/stories/07-backend.md).

## Post-1.0 modules

Each module follows the [verified core action](#optional-complexity) it extends. Pick modules by demand.

See the [module milestone](docs/stories/06-modules.md).

Also parked with no issue yet: psionics, alignment and morality, birthsigns. Open one when it
is picked up.

## Versions and releases

One version names the whole project: the ruleset, the Go core, the CLIs, the API, and the
published app, because the app ships the core and the data of the same commit. The version is
[semantic](docs/core/versioning.md), kept in one file, `VERSION`, and released as a `v`-tag on
`main` (M5-62).

Before 1.0 the minor number is the story number: `v0.N.0` is tagged when story `SN` is done,
which means a person has run its **Check it** steps. So the version says how far the order of
work has come.

| Tag | When | What it means |
| --- | --- | --- |
| `v0.0.1` | The first release | The baseline: what was built when the stories were numbered ([S00](docs/stories/S00-process-and-conventions.md)). Its checks have not all been run |
| `v0.N.0` | Story `SN` is checked, `S01` to `S27` | A stable rules version for players: the Pages app (APP-15) publishes it, and saves record it (APP-16). Any minor may break before 1.0, marked **(breaking)** in the changelog |
| `v0.N.PATCH` | A fix between stories: a data correction, a doc, a bug | Nothing a save or a module depends on changes |
| `v1.0.0` | `S28`: the definition of finished holds (M5 exit) | The SRD is stable; from here a breaking change is a MAJOR |

A release is its own pull request: the changelog fragments move into `CHANGELOG.md`
([changes/README.md](changes/README.md#releasing)), `VERSION` moves, the key diff from the last
tag is checked, and the tag on the merge commit runs the release and Pages workflows
([CONTRIBUTING.md](CONTRIBUTING.md#releasing)). M5-62 is done, and the first release is `v0.0.1`.

## Assumptions (change any of these)

- Content floors in item 4 are proposals. They are sized for a first playable SRD, not a
  complete game.
- Casting extras (components, concentration, counterspell, ritual, spell failure) are left to
  M3-01 to decide.
- Basic crafting is a standalone action outside the 1.0 gate [A]. Core level-up stays independent
  of crafting, alchemy and breakthroughs (SET-14, SET-17).
- A second implementation is not a 1.0 gate; complete vectors are.
- Issue ids are story-scoped (`GD_S31_07_whole-set-armor`), so they cannot collide with Linear's `SET-` numbers.
  Archived `SET-` and `RW-` ids are unchanged.

## Updating this file

Move work between stories by giving the issue its new story ID and recording the old ID in `Was`. Issues close by themselves ([docs/issues/README.md](docs/issues/README.md#how-an-issue-closes)),
so this file does not change when an issue closes. Change the definition of finished only in
a PR that says why.
