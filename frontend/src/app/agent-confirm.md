# agent-confirm.ts

Modified: 2027-01-01

`AgentConfirm.ask(steps, signal?)` queues one question and returns a promise for the person's answer. Each step names its id and function. Steps that advance the browser's game also carry the save name and game command.

`pending()` exposes only the first question's steps, or `null` when the queue is empty. `answer(run)` resolves that question and advances the queue. Aborting a request resolves it with `false` and removes just that question, even when it is still waiting behind another plan.
