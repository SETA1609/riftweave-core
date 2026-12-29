# BE_S32_09_plan-executor `execute` runs a plan: waves in parallel, results in plan order (backend)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** `plan.Run` (`backend/internal/plan/run.go`) validates a plan, runs it wave by wave with a `Caller` it is given, and answers an `Outcome` that marshals in plan order; the core's `execute` command (`backend/contract/execute.json`, `backend/core/execute.go`) runs it over the core's own commands. [V 2026-12-16, `go test ./... -race`, hidden tests]
  - **The Caller is injected.** The package knows no command and no session; the core passes a caller for its commands and an adapter passes its own, so the MCP table can add its stateful functions without the package changing.
  - **`execute` joins the command map in `init`.** The map literal reads `commands`, which `execute` needs to read too, so a literal entry is an initialization cycle.
  - **Limits are in `Limits`** (8 workers, 30 s, 1 MiB) and a test sets them small; the wording of each refusal is the doc's.
- **Differences from the issue:** the held-session log and the MCP table are not wired here: they need the MCP server's state, and `BE_S32_10` (the two tools) is where `execute` meets it. A plan the core runs holds no session functions, because the core has none that mutate a held session. [A]
- **Open:** a step cannot be cancelled except through its context, so a function that ignores the context holds the plan past 30 s until it returns; the core's commands are fast and the MCP functions should honor the context. [U]
- **Test changes:** two mistakes of mine in `execute_test.go`, fixed in their own commit before the worker's: `monster_sheet` takes a monster row, not a key, and the refusal's quotes are escaped in the command's output, so the test decodes it first. No assertion was loosened.
- **Worker's choices, kept:** a step that is not done is left out of `returned`; a step already running when another fails still finishes under `stop`; the stop skip does not name the failing step (several can fail in one wave); a call that returns after the time limit is `failed` with the limit. [A]
