# Campaigns module

Modified: 2026-12-23

**Status:** Format (GD_S29_02). A campaign is a module: it loads, layers, validates, and travels as a file the way [factions](factions.md) does. The command that runs it is BE_S29_03 and the page FE_S29_04; this document is the format they read.

A campaign is a module with a `campaigns` collection, validated by `ruleset/schemas/campaign.schema.json`. It is referenced as `module:<module id>/campaign/<key>`. Its own monsters, items, and NPCs are rows of the same module, namespaced by it, and load only while the module is enabled. A campaign holds no rule: it points at rules and rows that exist.

## Shape

A campaign holds **acts**, an act holds **chapters** in play order, and a chapter may hold **scenes**. The first chapter of the first act is where the campaign starts.

A chapter has:

| Field | Meaning |
| --- | --- |
| `summary`, `read_aloud` | What the GM knows, and the text the GM reads to the players |
| `scenes` | Optional parts of the chapter, each with its own `summary` and `read_aloud` |
| `cues` | `hook`, `secret`, `clue`, or `knowledge` (what the players may learn), each with an optional `check`: a skill and a modifier, rolled d100 roll-under, that reveals it |
| `npcs` | `name`, an optional monster `ref` when it fights, and a `note` |
| `encounters` | Fights the encounter tracker starts: a `key`, a `label`, and `foes`, each a monster ref with a `count` |
| `loot`, `hazards` | The key of a table in `loot/core.json`, and `core:hazard/<key>` refs |
| `handouts`, `maps` | Files of the module under `assets/` |
| `exits` | The chapters that can follow: `to` (a chapter key of the same campaign), an optional `label`, and an optional `if` on a campaign flag |
| `milestone` | A `level` or `xp` the party should have reached |

An exit with no `if` is always open. An `if` names a `flag` and, optionally, a value it `equals`; without one the flag must be true. A chapter with several exits is a branch, and the campaign state records which flags are set (BE_S29_03).

## What the validator refuses

`validate.py` runs every campaign through `campaign_problems` and the reference walk of [integrity.md](../core/integrity.md):

- a chapter key that is used twice in one campaign;
- an exit whose `to` is not a chapter of the campaign: `campaign <key>: chapter <chapter> exit to <to>: no such chapter`;
- a chapter that cannot be reached from the first by following exits: `campaign <key>: chapter <chapter> is not reachable from <first>`;
- a `loot` entry that is not a table of `loot/core.json`: `campaign <key>: chapter <chapter>: loot table <table> is not defined`;
- any `core:` reference (monster, skill, hazard) that does not resolve.

A cycle is allowed: a campaign may return to an earlier chapter. Whether the `assets/` files exist is not checked yet. [A]

## Example

`ruleset/modules/example-campaign/` is a campaign of five chapters with one branch, so the format, the command, and the page have data to run.
