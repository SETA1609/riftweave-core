# app.ts

Modified: 2026-12-29

## `App.constructor`

At `() => saves.load().catch(() => undefined).finally(() => this.state.set('ready')),`:

Resume the latest save; a browser without IndexedDB still plays, unsaved.

## `rw-agent-confirm`

`app.html` holds `rw-agent-confirm` (`agent-confirm-panel.ts`) outside the screen switch, so an agent's changing plan can ask the person from any screen. It renders nothing unless `AgentConfirm.pending` has steps.
