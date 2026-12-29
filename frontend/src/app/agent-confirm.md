# agent-confirm.ts

Modified: 2026-12-29

Holds what an agent's plan is waiting on, so the confirmation panel and the page tools share it (`FE_S01_24_register-page-tools`).

## `AgentConfirm`

- `pending` is the steps of the first waiting plan, or `null` when no plan waits.
- `ask(steps)` adds a plan to the back of the queue and returns a promise for the person's answer. The first plan shows at once in `pending`.
- `answer(run)` settles the first waiting plan with the person's answer, then shows the next plan's steps in `pending` (or `null` when the queue is empty).
- Only one plan is shown at a time; later asks wait in arrival order.
