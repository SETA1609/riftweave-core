# S01 Agent tools: two tools, `search` and `execute`, for the MCP server and the web page

Modified: 2027-01-01

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S01 Agent tools: two tools, `search` and `execute`, for the MCP server and the web page

**Goal:** An AI agent in the browser can call the web app's commands as tools the page registers (WebMCP, a proposed browser API), over the same contract the MCP server already serves, with no rule in the page. Owner request, 2026-12-09. Where the browser has no WebMCP the app works as before. [U] The API is early and may change ([Chrome's WebMCP docs](https://developer.chrome.com/docs/ai/webmcp/imperative-api), [the community draft](https://webmachinelearning.github.io/webmcp/)), so the first issue reads the spec before the rest is built.

**Type:** foundation

**Check it:**

1. `riftweave mcp`: `tools/list` shows `search` and `execute` only.
2. In a Chrome with WebMCP on, an agent finds a function with `search` and runs a plan that changes a saved game after the person confirms; without WebMCP nothing changes.
3. `QA_S27_16_agent-with-two-tools`: an agent plays a fight with only the two tools, and its session replays.

**Checked:** not yet

**Reworked 2026-12-14** (owner, PO_S32_06): the MCP server no longer lists one tool per command. It exposes two, as Cloudflare's does: `search` (a regular expression over the functions, answered with the matches and their schemas) and `execute` (a plan of calls, some at once, as a DAG with nested steps). The web page offers the same two through WebMCP.

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S32_01_file-webmcp-story` | PO | File the WebMCP story | — | — |
| `FE_S32_02_webmcp-spec-spike` | FE | Read the WebMCP spec and settle the shape of the adapter | — | — |
| `BE_S32_03_contract-tools-for-the-page` | BE | The registry and its two tools, for the page as well as the MCP server | — | FE_S32_02_webmcp-spec-spike, BE_S32_07_function-registry-and-search, BE_S32_09_plan-executor, BE_S32_10_mcp-two-tools |
| `QA_S01_23_webmcp-e2e-spec` | QA | The Playwright spec for page tools, written first | QA_S32_04_webmcp-e2e-spec | FE_S32_02_webmcp-spec-spike, BE_S32_09_plan-executor |
| `FE_S01_24_register-page-tools` | FE | Register `search` and `execute` as WebMCP tools in the web app (frontend) | FE_S32_05_register-page-tools | BE_S32_03_contract-tools-for-the-page, BE_S32_09_plan-executor, QA_S01_23_webmcp-e2e-spec |
| `PO_S32_06_file-search-and-execute-issues` | PO | File the two-tool MCP: search the functions, execute a plan | — | — |
| `BE_S32_07_function-registry-and-search` | BE | One registry of functions, and `search` over it (backend) | — | — |
| `BE_S32_08_execute-plan-spec` | BE | The plan format: steps, nested steps, and a DAG (spec and schema) | — | BE_S32_07_function-registry-and-search |
| `BE_S32_09_plan-executor` | BE | `execute` runs a plan: waves in parallel, results in plan order (backend) | — | BE_S32_08_execute-plan-spec |
| `BE_S32_10_mcp-two-tools` | BE | `tools/list` shows `search` and `execute`, and nothing else (backend) | — | BE_S32_07_function-registry-and-search, BE_S32_09_plan-executor |
| `FE_S01_25_confirm-webmcp-save-steps` | FE | Confirm WebMCP steps on the current save | — | FE_S01_24_register-page-tools |

**Done when:** every issue above is done; an agent connected to the MCP server sees two tools and plays a fight with them; in a Chrome with WebMCP on, an agent finds a function with `search` and runs a plan that changes a saved game after the person confirms; a browser without WebMCP shows no difference; no rule lives in the adapter; the e2e spec passes over both transports.

**Closed issues:**

- [x] `PO_S32_01_file-webmcp-story` File the WebMCP story (#581, 2026-12-09)
- [x] `FE_S32_02_webmcp-spec-spike` Read the WebMCP spec and settle the shape of the adapter (#613, 2026-12-10)
- [x] `PO_S32_06_file-search-and-execute-issues` File the two-tool MCP: search the functions, execute a plan (#653, 2026-12-14)
- [x] `BE_S32_07_function-registry-and-search` One registry of functions, and `search` over it (backend) (#654, 2026-12-15)
- [x] `BE_S32_08_execute-plan-spec` The plan format: steps, nested steps, and a DAG (spec and schema) (#660, 2026-12-16)
- [x] `BE_S32_09_plan-executor` `execute` runs a plan: waves in parallel, results in plan order (backend) (#671, 2026-12-16)
- [x] `BE_S32_10_mcp-two-tools` `tools/list` shows `search` and `execute`, and nothing else (backend) (#679, 2026-12-16)
- [x] `BE_S32_03_contract-tools-for-the-page` The registry and its two tools, for the page as well as the MCP server (#700, 2026-12-21)
- [x] `QA_S01_23_webmcp-e2e-spec` The Playwright spec for page tools, written first (#739, 2026-12-30)
- [x] `FE_S01_24_register-page-tools` Register `search` and `execute` as WebMCP tools in the web app (frontend) (#740, 2026-12-30)
- [x] `FE_S01_25_confirm-webmcp-save-steps` Confirm WebMCP steps on the current save (#773, 2027-01-01)
