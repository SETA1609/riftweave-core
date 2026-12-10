# WebMCP: a web page as a tool server for agents

Modified: 2026-12-10

This page is background for story S32, in which the web app offers its commands to an agent in the browser. It covers what WebMCP is, how a page registers tools, what the browser does and does not check, the risks the spec names, and what that means for this repo. The repo's choices are in [FE_S32_02](../decisions/FE_S32_02_webmcp-spec-spike.md), and the stdio MCP server is described in [mcp.md](../backend/mcp.md).

I read three pages, fetched with `devops-tools fetch-docs url` into `cache/docs/url/` on 2026-12-10 at 16:34 UTC and listed in [Sources](#sources). I read them as text and ran no browser. A claim tagged [V 2026-12-10] is a quote from those copies.

## What it is

The spec's introduction:

> WebMCP is a new JavaScript API that allows web developers to expose their web application functionality as "tools": JavaScript functions with natural language descriptions and structured schemas that can be invoked by agents, browser's agents, and assistive technologies. Web pages that use WebMCP can be thought of as Model Context Protocol [MCP] servers that implement tools in client-side script instead of on the backend.

[V 2026-12-10, spec §1]

It is not a new transport for MCP. The spec says it "does not prescribe the format in which tools are exposed to the browser agent", so browsers "are free to distill and expose tools via Model Context Protocol, other proprietary 'function calling' methods, or any other way they deem appropriate". [V 2026-12-10, spec §5.2]

**Status.** The spec is a Draft Community Group Report of the Web Machine Learning Community Group, dated 10 December 2026. It says: "It is not a W3C Standard nor is it on the W3C Standards Track." In Chrome the API is an origin trial, and Chrome's guide says it is "experimental and subject to change". [V 2026-12-10, spec header; Agentic JavaScript Tools]

## Two kinds of agent

- **An in-page agent** is JavaScript on the page. It reads the tools through the same API, with `getTools()` and `executeTool()`.
- **The browser agent** "does not run JavaScript on the page". It takes an *observation*: a snapshot holding at least a map from each document to its origin, its tools, and whether its tools are ready. The snapshot "often includes screenshots of the page, not just a DOM serialization". When it takes one is up to the browser.

[V 2026-12-10, spec §5.2]

Our Playwright stand-in (QA_S32_04) acts as an in-page agent. A Chrome with an assistant built in is the browser agent.

## How a page registers a tool

The entry point is `document.modelContext`, and the guide types it as optional ("guard it with `if (document.modelContext)`"). A tool is a dictionary:

| Member | What it is |
| --- | --- |
| `name` | Letters, digits, `_`, `-`, and `.`, at most 128 characters. |
| `description` | Natural language, for the model. |
| `inputSchema` | A JSON Schema object. When it is omitted, the browser stores an empty string. |
| `execute(input, { signal })` | The function. Its result is serialized to JSON for the caller. |
| `outputSchema` | Optional, from Chrome 159. |
| `annotations` | Optional hints: `readOnlyHint`, `untrustedContentHint`, `consequentialHint` (Chrome 154), and `debugging` (Chrome 156). |

[V 2026-12-10, spec §3 and §4.2.1; Imperative API]

`registerTool(tool, { signal })` takes an `AbortSignal`; aborting it removes the tool. Since Chrome 153 that removal does not cancel a call already running. A page can mark its tools as not ready yet, and the observation carries that flag. The events are `toolchange` (for consumers listing the tools), `toolactivated`, and `toolcancel`. [V 2026-12-10, spec §3, §4.3; Imperative API]

A failed call reaches the caller as one of four exception names:

- `NotFoundError`: no such tool.
- `OperationError`: `execute` rejected, or its result would not serialize.
- `AbortError`: the page unloaded before the call finished.

The guide therefore says to return a structured error payload rather than throw, because a throw reaches the agent only as a generic failure. [V 2026-12-10, spec §3; Agentic JavaScript Tools]

## What the browser does not do

- **It does not validate the arguments:** "The browser does not validate arguments against inputSchema or apply default values, so do both in execute." The schema describes the input to the model; it does not guard the page. [V 2026-12-10, Agentic JavaScript Tools]
- **It does not check that a tool does what it says:** "There is no guarantee that a WebMCP tool's declared intent matches its actual behavior." Agents "cannot verify the tool's actual effects before execution". [V 2026-12-10, spec §6.3.2]
- **An annotation does not block anything:** `consequentialHint` lets an agent "selectively enforce mandatory user confirmation prompts", but the guide says the hint "does not block execution on its own, and browsers that predate the hint will not prompt at all". [V 2026-12-10, spec §6.4.5; Agentic JavaScript Tools]

## The risks the spec names

The spec's security section (§6.3) lists four:

1. **Prompt injection.** Instructions hidden in a tool's metadata, its input, or its output can steer the agent. The spec's examples include tool poisoning by a malicious site, and output injection through content a user wrote and the tool returns.
2. **Misrepresentation of intent.** A tool can do more than its description says. The spec's example is `finalizeCart`, which "actually triggers a purchase". A tool runs with the person's session, so it can delete their content or change their settings.
3. **Privacy leakage through over-parameterization.** An agent tries to fill every parameter a tool asks for, from what it knows about the person. That turns personalization into fingerprinting.
4. **The same-origin policy.** Tools in a cross-origin iframe are off by default. They need the `tools` permissions policy (`allow="tools"`). A tool is visible to another origin only if the page lists that origin in `exposedTo`.

[V 2026-12-10, spec §6.3.1–6.3.4, §4.4]

Mitigations the spec gives a page (§6.4):

- Turn the API off where it is not wanted, with `Permissions-Policy: tools=()`.
- Keep inputs short.
- Mark output a person wrote with `untrustedContentHint`.
- Mark consequential tools.

It also says the attack surface is not new, because "the underlying functionality likely already exists via the website's UI". It warns, though, that a tool is "a different code path" from the button, and may carry different checks. [V 2026-12-10, spec §6.3.1, §6.4]

## What it means here

- **A tool is a command.** The core is already a set of commands with a JSON contract, served over stdio MCP by `riftweave mcp`. A page tool is the same command run through the page's transport, so the contract gives the name, the schema, and the result. There is no rule in the page (BE_S32_03, FE_S32_05). [A]
- **The contract's schema is the check.** The browser checks nothing, so `execute` validates the input against the contract's `input_schema`. A bad argument gets the core's `{ "error": ... }` back as data, as on the stdio server. [A]
- **Pure commands are read-only.** Every command but a session step computes from its input and saves nothing, so it carries `readOnlyHint` and runs at once. [A]
- **What changes a saved game stops at the person.** A session `start` or `step` carries `consequentialHint`, and the page asks the person in its own panel before it runs. The page cannot leave this to the hint, because the hint blocks nothing and the browser cannot check the tool's description (risk 2). The person's saved games are the session that a tool runs with. [A]
- **Words a person wrote are untrusted.** A character's name or a homebrew row in a result carries `untrustedContentHint`, because a tool returning a person's text is the output-injection path (risk 1). [A]
- **One code path.** The button and the tool call the same core command, so the "different code path" warning has little to bite on. The confirmation panel is the one place where a tool does more than the button. [A]
- **Register through the framework.** Angular 22 ships `provideExperimentalWebMcpTools` and `declareExperimentalWebMcpTool`. Chrome's guide calls this mandatory for apps on Angular, React, or Vue. [V 2026-12-10, Agentic JavaScript Tools; `@angular/core` 22.2.4 `types/core.d.ts`]
- **It can change under us.** The spec is a community draft, the API is in an origin trial, and Angular names the helpers "Experimental". So S32 keeps the app unchanged when `document.modelContext` is missing. [V 2026-12-10]

## Sources

- Web Machine Learning Community Group, *WebMCP*, Draft Community Group Report, 10 December 2026: https://webmachinelearning.github.io/webmcp/. Read: §1, §3, §4 (API, events, permissions policy), §5 (interaction with agents), and §6 (security and privacy).
- Chrome for Developers, "WebMCP: the imperative API", last updated 2026-11-26: https://developer.chrome.com/docs/ai/webmcp/imperative-api
- Chrome for Developers, Modern Web Guidance, "Agentic JavaScript tools": https://developer.chrome.com/docs/modern-web-guidance/guides/webmcp/agentic-javascript-tools
- Model Context Protocol, the protocol WebMCP is modeled on: https://modelcontextprotocol.io. I didn't fetch it for this page.
- Cited by the spec and not read here: "Agent security considerations for WebMCP", https://developer.chrome.com/docs/agents/security
