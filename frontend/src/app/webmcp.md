# webmcp.ts

Modified: 2026-12-29

The page's `search` and `execute` tools for a browser with WebMCP (`FE_S01_24_register-page-tools`, [docs/theory/webmcp.md](../../../docs/theory/webmcp.md)). The definitions are [page-tools.json](../api/page-tools.json), a copy of the server's `GET /v1/tools` that a Go test keeps equal.

## `callSteps`

Walks a plan's `steps` in order and collects each call step as `{ id, call }`, descending into groups (`{ id, steps }`) where they appear. Anything that is not an object, does not have a `steps` array, or has a non-string or empty `id`/`call` is ignored.

## `runTool`

- Before anything else, every own top-level key of `input` must exactly match one of the `properties` of that tool's `inputSchema` in `page-tools.json` (the allowed keys are read from the definitions). Any other key, including a differently cased spelling such as `Steps` or `Dry_run`, returns `{ error }` and runs nothing, so the Go core's case-insensitive key reading cannot act without the person being asked.
- `search` goes straight to `host.command('search', input)`.
- `execute`, unless `dry_run` is exactly `true`, collects the distinct called function names from the plan and asks `host.command('search', { pattern: '^<escaped name>$', detail: 'names' })` for each. A step whose function has `mutates: true` is a changing step.
- When any step changes something, `host.confirm` receives those steps only. A `false` answer returns `{ error }` without running the plan.
- The plan runs through `host.command('execute', input)`; any thrown failure becomes `{ error: message }` so the agent receives a structured answer.

## `provideWebMcpTools`

Maps the definitions of `page-tools.json` to Angular's `provideExperimentalWebMcpTools`; Angular detects `document.modelContext` and cleans up with its `AbortSignal`. Each tool's `execute` injects `API` and `AgentConfirm`, builds `ToolHost` (`api.command`, `confirm.ask`), runs `runTool`, and returns the plain object. It is provided in `main.ts`.
