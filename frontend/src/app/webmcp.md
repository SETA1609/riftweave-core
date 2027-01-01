# webmcp.ts

Modified: 2027-01-01

The page offers [two tools](../api/page-tools.json) through Angular's `provideExperimentalWebMcpTools`. A registry test compares these definitions to the server's. Angular scopes registration to the application and passes each call's cancellation signal to the adapter.

## Discover a command

`search` uses the selected transport. On the page the `session` match describes the current save and advertises `mutates: true` because one form of the call can write to it. An explicit `input.session` always runs independently of the page's save. For example, an agent can replay a supplied session without confirming or replacing anything.

## Run a plan

The adapter accepts only the top-level keys listed in the tool's input schema, with the exact spelling. The core decodes some field names without regard to case. Ambiguous keys could make the plan differ from what the person approved.

For a real run, the adapter walks calls in plan order, including nested groups. It uses registry metadata to identify changing functions. It also recognizes a `session` call with `operation: "step"`, a concrete step command and no supplied session. This requests a change to the current save. The [example plan](../../../docs/backend/frontend.md#page-tools-for-agents) shows how to ask for a short rest.

The person sees each changing call before dispatch. For current-save steps, the dialog also names the save and the command. The first approved step receives the current session. Each subsequent saved step uses a reference to the previous step's `result.session`. The core checks the plan, schedules the waves and applies the rules. The page records the last successful saved result once through `Saves.record`. It waits for the write before reporting success.

While a confirmed plan is running, a second change to the same save is refused. Replacing the current save record invalidates an outstanding request, even if the new record has the same id. A dry run checks the supplied plan without binding or recording a session. Cancellation, refusal and stale results leave the save alone. An error from the transport or save service becomes an `error` answer. An operation already handed to storage can finish after cancellation.
