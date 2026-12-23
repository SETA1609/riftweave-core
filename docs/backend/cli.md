# Agent CLI

Modified: 2026-11-29

`riftweave` is one static Go binary for agents and scripts (APP-03). It only parses, calls `core.Run`, and formats ([README.md](README.md)): no rule lives here. No prompts, no colour, and one small start, so an agent can call it thousands of times in a loop. The human CLI (APP-05) is a separate mode and the agent path imports none of it.

Build it from `backend/`: `go build ./cmd/riftweave`.

## Commands

```
riftweave list                      every command, with its summary
riftweave describe <command>        the command's contract file (backend/contract/<command>.json)
riftweave <command> [file]          run a command on JSON from the file, or from stdin
riftweave help                      usage, on stdout
riftweave --dev dev <operation> [file]   change a session's actor for testing ([dev-mode.md](dev-mode.md))
riftweave [--dev] mcp               serve `search` and `execute` over the commands on stdio ([mcp.md](mcp.md))
```

- **Input** is one JSON object, the command's `input_schema`: a vector without `name`, `function`, and `expect`. `-` as the file means stdin.
- **Output** is the result, one line of JSON on stdout, then a newline. Nothing else is written to stdout.
- `--dev` turns on dev mode for this call; without it the `dev` command is refused. `--dev` and `--data` come before the command, in any order.
- `list` prints `[{"name": ..., "summary": ...}]`, sorted by name; `describe` prints the contract file as it is. Both read the contract built into the binary, so they need no ruleset.

## The ruleset

A command reads `ruleset/data/` once per call. The directory is, in order: the `--data <dir>` flag (before the command), the `RIFTWEAVE_DATA` environment variable, or the first `ruleset/data` found from the current directory upward. [A]

## Errors and exit codes

An error is one line of JSON on stderr, `{"error": "..."}`, the sentence the core gives; stdout stays empty.

| Exit | Meaning |
| --- | --- |
| 0 | the result is on stdout |
| 1 | a rule error: the command ran and refused (the wrong number of rolls, an unknown key). The `error` is the one a vector pins. |
| 2 | bad input or usage: not JSON, an unknown field, more than one value, an unknown command, a missing argument |
| 3 | the ruleset could not be read or did not load |

[V 2026-11-08, `go test ./cmd/riftweave`]

## Rolls

Rolls are inputs, as everywhere in the core. The CLI does not draw rolls, and there is no seed: a logged input holds every roll. In dev mode the human CLI can queue its next roll prompts ([dev-mode.md](dev-mode.md#rolls-and-the-seed)).

## Checks

`go test ./cmd/riftweave` runs every vector in `ruleset/tests/vectors/` through the CLI, as a process would see it (arguments, stdin, stdout, stderr, exit code), and compares the JSON with `core.Run`; it checks `list` against the contract, `describe`, and that bad input exits 2 with a JSON error. [V 2026-11-08]

## Settings

`riftweave settings export [file]` and `riftweave settings import <file>` write and read the
settings file the frontend trades ([settings.md](settings.md), APP-25).

## Files

`riftweave export <character|session|spell> [file]` wraps the data from the file or stdin in the
envelope both apps trade, and `riftweave import <file> [--enable-modules | --accept-loss]`
checks one before it applies and prints `{kind, data, warnings}` ([files.md](files.md), APP-30).

`riftweave characters <list | show | export | import | duplicate | delete | party>` is the
character list and a session's party ([files.md](files.md#the-character-list), BE_S07_03).
`riftweave characters <select | current | unselect>` is the profile, the current character a
`session` start with no actor begins from ([files.md](files.md#the-profile), BE_S25_04).
`riftweave monster <new | edit | show | list | export | import>` is the GM's own monsters, each
saved with its stat block ([files.md](files.md#the-monster-list), BE_S20_03).

## Human mode

`riftweave play` is the interactive mode of the same binary (APP-05): a terminal UI built with Bubble Tea, Bubbles, and Lip Gloss. It holds no rule. It prompts for inputs, builds the same JSON the agent CLI reads, calls `core.Run`, and shows the result as a table with a short log of the rolls.

It opens on the main menu of [app-layout.md](app-layout.md), the same tree the Angular app shows
(`backend/contract/menu.json`). **Start** opens the tools:

- **Character creation:** one row per step (name, race, background, the eight attributes, creation perks, tag skills), checked by the `creation` command after every change and finished into a stored actor ([creation.md](creation.md#the-human-cli)).
- **GM tools, Resolve an attack:** the rolls and the two sides, run through `combat`. The LCK defaults to the character's.
- **Skill resolution:** one check through `resolution`; a blank roll is rolled for you, and the input names it.

**Settings**, **Modules**, and **Network** edit the settings file (`riftweave settings`), and each
change is saved at once. In `server` mode the commands go to the HTTP API at `server_url`
instead of the core in process. Esc goes back one menu.

Rolls stay inputs: you type each one, so a result matches the agent CLI for the same inputs and rolls. With `--dev`, a dev panel and short commands change a session's actor ([dev-mode.md](dev-mode.md#the-human-cli)). It needs a terminal. Charm is imported only by `backend/cmd/riftweave/play`, and `backend/core` and `backend/internal/` stay free of it.

## Authoring

`author` (APP-10) checks draft spells and exports a data file ([authoring.md](authoring.md)). It needs `ruleset/schemas` beside the data directory, which `core.Open` finds; a draft that fails is a result with `problems`, not an error.
