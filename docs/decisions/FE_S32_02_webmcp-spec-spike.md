# FE_S32_02 Read the WebMCP spec and settle the shape of the adapter

Date: 2026-12-10
Modified: 2026-12-13

Sources, fetched with `devops-tools fetch-docs url` into `cache/docs/` on 2026-12-10 and read as text, not run:

- **Spec:** WebMCP, Draft Community Group Report, 10 December 2026, Web Machine Learning Community Group. It is not a W3C Standard or on the Standards Track.
- **Chrome, Imperative API:** last updated 2026-11-26.
- **Chrome, Agentic JavaScript Tools:** Modern Web Guidance, which says it covers "an active Origin Trial".

Background, with the sources' URLs: [docs/theory/webmcp.md](../theory/webmcp.md).

**Checked against:** the documentation only, up to the features it dates to Chrome 160. No browser was run. Whether a Chrome in CI exposes the API (origin trial token or flag) is [U].

- **Decision: the entry point is `document.modelContext`**, not `navigator.modelContext`. Every example and the spec's API summary call `document.modelContext.registerTool(tool, options)`. The guidance types it as optional: "guard it with `if (document.modelContext)` before use". [V 2026-12-10, spec and both Chrome pages]
- **Decision: the tool shape** is `name`, `description`, `inputSchema` (JSON Schema), and `execute(input, { signal })`, plus two optional fields:
  - `outputSchema`, "From Chrome 159". The guide says to add it to "consolidated read or search tools with multiple fields", which fits most of our results.
  - `annotations`: `readOnlyHint`, `untrustedContentHint`, `consequentialHint`, and `debugging`.

  [V 2026-12-10, Imperative API]
- **Decision: `execute` validates its arguments.** The guidance says "The browser does not validate arguments against inputSchema or apply default values, so do both in execute". It also says not to throw on bad input: "return a structured error payload", because a thrown error reaches the agent only as a generic failure. Our commands already answer `{ "error": ... }`, so `execute` checks the input against the contract's `input_schema` and returns the core's answer or that error as JSON. [V 2026-12-10, Agentic JavaScript Tools]
- **Decision: the tools are removed with an `AbortSignal`**: `registerTool(tool, { signal })`, then `abort()`. Since Chrome 153 this "unregister[s] a tool without cancelling and breaking in-flight executions". `toolchange` is an event for consumers that list tools; a page that only produces tools does not need it. [V 2026-12-10, Imperative API; Agentic JavaScript Tools, "Web pages are tool producers"]
- **Decision: register through Angular, not by hand.** The guidance is "MANDATORY: If the app uses React, Angular, or Vue, register tools through that framework's official WebMCP integration". For Angular those are `provideExperimentalWebMcpTools([...])` and `declareExperimentalWebMcpTool(...)`, and the integration "handles feature detection, AbortSignal cleanup, and scoping". Both are declared in the `@angular/core` 22.2.4 the app uses (`types/core.d.ts`). So FE_S32_05 has no hand-written `document.modelContext` adapter. Its service declares the tools, and with no WebMCP it does nothing because the integration detects that. [V 2026-12-10, guidance and node_modules]
- **Decision: cross-origin iframes are off, and stay off.** Registration in a cross-origin iframe needs the `tools` permissions policy (`allow="tools"`). A tool is visible to another origin only through `exposedTo` and that origin's `getTools({ fromOrigins })`. The app embeds no other origin and exposes nothing to one. [V 2026-12-10, spec 6.3.4.1, Imperative API]
- **Decision: no declarative HTML form tools.** Our tools are the contract's commands, with JSON input, and no page form maps to one command. The Declarative API page was not fetched or read. [A]
- **Decision: which commands become tools.** Every contract command is a pure function of its input, so each becomes a tool with `readOnlyHint: true` and runs at once. The `session` operations that change a saved game (`start`, `step`) are the exception: they get `consequentialHint: true`, and the page asks the person to confirm each call in its own panel before it runs. A hint "does not block execution on its own, and browsers that predate the hint will not prompt at all", so the hint alone is not enough. [V 2026-12-10, quote from Agentic JavaScript Tools] [A: the split]
- **Decision: names and schemas come from the contract (BE_S32_03).**
  - `name` is the contract's command name, as on the stdio MCP server.
  - `description` is its `summary`.
  - `inputSchema` is its `input_schema` and `outputSchema` its `result_schema`, with `$ref`s resolved, since a page tool has no file to resolve them against. [A]
  - The read-only or consequential flag goes in the definition, so the stdio server and the page agree.
- **Decision: what an agent may do without asking.**
  - It may run any read-only tool: these compute and change nothing saved.
  - It may never start, step, or change a saved game without the person confirming that call in the page. An agent cannot confirm for them.
  - A tool whose answer carries text a person wrote (a character's name, a homebrew row) sets `untrustedContentHint: true`. [A]
- **Why:** the spec warns that "There is no guarantee that a WebMCP tool's declared intent matches its actual behavior", and that agents "cannot verify the tool's actual effects before execution". A page that registers tools hands an agent the person's session. So what changes their game has to stop at the person, in our own UI. [V 2026-12-10, spec 6.3.2]
- **Later issues:**
  - **FE_S32_05** changes. It registers through Angular's `provideExperimentalWebMcpTools` or `declareExperimentalWebMcpTool` instead of a hand-written `webmcp.ts` on `document.modelContext`, and it sets the annotations above.
  - **QA_S32_04** changes. Its stand-in installs `document.modelContext` (not `navigator`) before the page loads, with `registerTool`, `getTools`, and `executeTool` as the spec names them. Its Chrome project depends on an origin trial token or flag [U].
  - **BE_S32_03** keeps its plan and adds the annotations and `outputSchema` to the shared definition.
  - None is dropped.
- **Open:** whether the WebAssembly transport or the API serves the tool list (BE_S32_03); whether the origin trial can run in CI [U].
- **Risk:** the API is an origin trial and "subject to change", and the spec is a community draft. The Angular helpers are named "Experimental". A Chrome update can break FE_S32_05 without a change on our side. [V 2026-12-10]
