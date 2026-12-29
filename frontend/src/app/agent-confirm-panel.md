# agent-confirm-panel.ts

Modified: 2026-12-29

The confirmation panel (`FE_S01_24_register-page-tools`) for an agent's plan that changes something. It sits in the shell (`app.html`), reads `AgentConfirm.pending`, and answers through `AgentConfirm.answer`.

- Nothing is rendered while `pending()` is `null`.
- A pending plan shows an `alertdialog` named `agent.title`, each step's id and function name, and the `agent.cancel` and `agent.run` buttons. Cancel answers `false`; Run answers `true`.
- When a plan appears (including the next queued plan), an effect reads `pending` and the `viewChild` query for the Cancel button and moves focus to that button, the safe answer. Pressing Escape anywhere on the document answers `false`, which cancels only when a plan waits.
- The words are the `agent` area in `src/locales/agent/{en,de,es}.json`, registered in the constructor.
