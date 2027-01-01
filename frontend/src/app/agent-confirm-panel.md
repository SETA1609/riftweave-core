# agent-confirm-panel.ts

Modified: 2027-01-01

The shell renders the confirmation dialog while [AgentConfirm](agent-confirm.md) has a question. It lists each changing step, including the save and command for a step that affects the current game. The panel registers the `agent` translations for English, German and Spanish.

Cancel receives focus for every question, including the next queued request. Tab and Shift+Tab cycle through the two buttons. Escape declines the current request and stops before the screen header can navigate away. When the queue empties the panel restores focus to the previous control if it is still available.
