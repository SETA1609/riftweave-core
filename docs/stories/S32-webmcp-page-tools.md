# S32 WebMCP: the web app's commands as page tools

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S32 WebMCP: the web app's commands as page tools

**Goal:** An AI agent in the browser can call the web app's commands as tools the page registers (WebMCP, a proposed browser API), over the same contract the MCP server already serves, with no rule in the page. Owner request, 2026-12-09. Where the browser has no WebMCP the app works as before. [U] The API is early and may change ([Chrome's WebMCP docs](https://developer.chrome.com/docs/ai/webmcp/imperative-api), [the community draft](https://webmachinelearning.github.io/webmcp/)), so the first issue reads the spec before the rest is built.

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S32_01_file-webmcp-story` | PO | File the WebMCP story | — | — |
| `FE_S32_02_webmcp-spec-spike` | FE | Read the WebMCP spec and settle the shape of the adapter | — | — |
| `BE_S32_03_contract-tools-for-the-page` | BE | The contract's tool definitions, for the page as well as the MCP server | — | FE_S32_02_webmcp-spec-spike |
| `QA_S32_04_webmcp-e2e-spec` | QA | The Playwright spec for page tools, written first | — | FE_S32_02_webmcp-spec-spike |
| `FE_S32_05_register-page-tools` | FE | Register the commands as WebMCP tools in the web app (frontend) | — | BE_S32_03_contract-tools-for-the-page, QA_S32_04_webmcp-e2e-spec |

**Done when:** every issue above is done; in a Chrome with WebMCP on, an agent lists the app's tools and calls one that changes a saved game after the person confirms; a browser without WebMCP shows no difference; no rule lives in the adapter; the e2e spec passes over both transports.
