# The plan: what `execute` takes

Modified: 2026-12-15

`execute` runs a **plan**: calls to functions that `search` found, some of them at once, in the order their data needs. This page is the format and its checks. The executor that runs a plan is `BE_S32_09`; the `execute` tool and the two-tool `tools/list` are `BE_S32_10`. The design is in [the MCP page](mcp.md), the decision in `docs/decisions/BE_S32_08_execute-plan-spec.md`. The validator is `backend/internal/plan`; the schema is `backend/contract/plan.schema.json`. [V 2026-12-15, `go test ./internal/plan`, `test_plans.py`]

## One format: JSON

A plan is the tool's own argument, which is JSON already, and a plan file for the CLI is the same JSON. YAML is not read: it would need a second parser, and a Go dependency, for the same data, and an agent writes JSON as well as YAML. [A]

## Shape

```json
{ "steps": [ ... ], "return": ["id", ...], "on_error": "continue", "dry_run": false }
```

| Field | Meaning |
| --- | --- |
| `steps` | the plan's nodes, at least one |
| `return` | ids of calls whose result goes in `returned`; none by default (every step's result is in `steps` anyway) |
| `on_error` | `continue` (default): a failed step skips only what needs it; `stop`: it skips every step not yet started |
| `dry_run` | `true` checks the plan and answers `waves` without calling anything |

A **node** is a step or a group. An `id` is lowercase letters, digits, and `_`, starting with a letter, and unique in the whole plan, nested nodes included.

- **A step** calls one function: `{ "id": "hero", "call": "creation", "input": { ... }, "needs": ["other"] }`. `input` is an object (default `{}`) and `needs` is optional.
- **A group** holds nodes: `{ "id": "sheets", "mode": "parallel" | "sequence", "steps": [ ... ], "needs": [...] }`. A step sits inside at most **4** groups. A group has no result; it is done when every step inside it is. A group's `needs` apply to every step inside; `sequence` makes each inner node need the one before it, `parallel` adds no edge.

## The graph

A step runs when every step it needs is done. Two things add an edge:

- **`needs`**, explicit: `"needs": ["hero"]`. A node may name a group, which means every step in it.
- **A reference** anywhere in `input`: an object `{"$ref": "hero.result.actor"}` is "the `actor` of step `hero`'s result" and forces `hero` first, so `needs` is not repeated. The form is `<id>.result` then `.name` or `.0` (an array index) as deep as the result goes. A reference to a group, or to the step itself, is refused.

Steps with no unmet need run together, in **waves**: wave 1 is every step with no need, wave 2 every step whose needs are all in wave 1, and so on. A wave lists call steps only, in plan order. More than 8 steps in one wave run 8 at a time; that is the executor's limit, not a different plan.

**Order that matters.** A function that mutates (a session step, `arena_act`: `search` says `mutates`) never runs beside another that mutates. When more than one is ready in the same wave, the earliest in plan order stays in it and the rest move to later waves, so a replay of the held session is the same every time. The order inside a plan is the order of the `steps` array, depth first. [A]

## Checks before any call

`Parse` and `Check` refuse a plan before the first call, with these words (a name in quotes is the plan's own):

| A plan with | Is refused with |
| --- | --- |
| a field that is not in the shape, a missing `id`, `call`, `mode`, or `steps` | `step "x": unknown field "f"`, `step "x": has no call or mode`, `step "x" is both a call and a group` |
| a bad `id` | `id "X" is not lowercase letters, digits, and _` |
| a repeated id | `id "x" is used twice` |
| a `call` that is not a function | `step "x" calls "nope", which is not a function` |
| a `needs` that names nothing | `step "x" needs "y", which is not a step` |
| a `$ref` that names nothing, names a group, itself, or is badly formed | `step "x" refers to "y", which is not a step`, `... refers to group "g", which has no result`, `... refers to itself`, `step "x": $ref "r" is not <id>.result[.path]` |
| a cycle | `cycle: a -> b -> a` (the ids on it) |
| an input the function does not accept | `step "x": input: <the function's words>` |
| more than 64 nodes | `65 steps; at most 64` |
| a step inside more than 4 groups | `step "x" is 5 groups deep; at most 4` |
| a bad `return` or `on_error` | `return names "y", which is not a step`, `return names group "g", which has no result`, `on_error "x" is continue or stop` |

The words the table leaves out: an empty or missing `steps` is `plan: steps holds no step; at least one is needed`; a bad `mode`, an empty group, and a node that is not an object each name the node; a top-level field that is not in the shape is `plan: json: unknown field "f"`. Groups count in the 64 nodes, and a `$ref` is an object that holds nothing but `$ref`. [V 2026-12-15, `go test ./internal/plan`]

A step whose `input` holds a `$ref` is checked as an object only; its input is checked against the function when it resolves, by the executor. [A]

## The result

Built in `BE_S32_09`, in plan order and never in the order steps finished:

```json
{ "steps": { "id": { "status": "done" | "failed" | "skipped", "result": {}, "error": "words" } },
  "waves": [["id"]], "returned": { "id": {} } }
```

A failed step is `failed` with its `error`; a step that needed it, or that `stop` left unstarted, is `skipped`.

## Three worked plans

**Make a character and read its sheet.** One wave per step: `made` finishes the draft, `sheet` reads `derived` from the actor it made. The reference is the edge, so there is no `needs`. [A: `finish` answers `actor` (docs/backend/creation.md), and `derived` reads that actor]

```json
{ "steps": [
    { "id": "made", "call": "creation", "input": { "operation": "finish", "draft": { "name": "Mara" } } },
    { "id": "sheet", "call": "derived", "input": { "actor": { "$ref": "made.result.actor" } } } ],
  "return": ["made", "sheet"] }
```

Waves: `[["made"], ["sheet"]]`.

**Two monsters' sheets in one wave.** Nothing needs anything, so both run together; a group makes the intent plain.

```json
{ "steps": [ { "id": "sheets", "mode": "parallel", "steps": [
    { "id": "wolf", "call": "monster_sheet", "input": { "monster": { "key": "wolf" } } },
    { "id": "skeleton", "call": "monster_sheet", "input": { "monster": { "key": "skeleton" } } } ] } ],
  "return": ["wolf", "skeleton"] }
```

Waves: `[["wolf", "skeleton"]]`.

**Start an arena and act.** `arena_start` and `arena_act` mutate the held session, so they stay in plan order: the second waits a wave even though nothing it reads comes from the first, and a sheet read runs beside the first.

```json
{ "steps": [
    { "id": "begin", "call": "arena_start", "input": { "seed": 7, "combatants": [] } },
    { "id": "strike", "call": "arena_act", "input": { "entry": "attack" } },
    { "id": "sheet", "call": "monster_sheet", "input": { "monster": { "key": "wolf" } } } ],
  "return": ["strike"] }
```

Waves: `[["begin", "sheet"], ["strike"]]`.

## Running a plan

`execute` (`backend/contract/execute.json`, `internal/plan/run.go`) validates the plan with the checks above, then runs it wave by wave. It adds no rule: it calls the functions the table gives it.

- **A wave** starts together on at most 8 goroutines; the next wave starts when every step of it is done. More than 8 steps in a wave run 8 at a time, in plan order.
- **A `$ref`** is replaced before the call by the value at its path in the finished step's result. A path segment is an object key or, in an array, an index (`items.1.n`). A path that finds nothing fails the step with the whole ref in its error, and the function is not called.
- **A failed step** is `failed` with the function's words. A step that needs it, by `needs`, a group, a sequence, or a `$ref`, is `skipped` with `needs "a", which failed` (or `which was skipped`, when the one it needs was skipped). `on_error: "stop"` skips every step not yet started with `stopped: a step failed earlier, and on_error is stop`. A step already running finishes. A step that is not done has no entry in `returned`.
- **Limits.** The whole plan has 30 seconds: a step still running when it ends is `failed` with `plan time limit of 30s reached`, and what needs it is skipped. All results together may hold 1 MiB: results are counted in plan order after each wave, and the step that passes it is `failed` with `result is past the plan size limit of 1048576 bytes`, with no result. [A]
- **The same bytes.** `steps` and `returned` are written in plan order, `returned` in the order `return` names them; the steps hold no clock or random value, so two runs of one plan on one input are byte for byte equal.
- **The table.** The core's `execute` calls the core's commands, `execute` itself left out. An adapter that holds state (the MCP server's session, arena, profile, and monster functions) passes its own table and caller to `plan.Run`; `BE_S32_10` wires that, with the held session's log (a session step a plan runs is written to the log as its own call). [A]

## Fixtures

`ruleset/tests/fixtures/plans/good/*.json` each hold `{"plan": ..., "waves": [...]}`; `bad/*.json` hold `{"plan": ..., "error": "words"}`, and `"shape": true` when the schema, not the checks, refuses it. A Go test (`backend/internal/plan`) runs them with the contract's commands plus `arena_start`, `arena_act`, `session_start` as mutating functions; `ruleset/scripts/test_plans.py` holds the same plans to `plan.schema.json`.
