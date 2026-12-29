#### FE_S35_26_persistent-companion Show persistent companion on the party page
- Priority: medium
- Needs: BE_S35_25_persistent-companion
- Modified: 2026-12-29
- Was: FE_S28_19_persistent-companion, FE_S35_03_persistent-companion
- Do: Recruit or dismiss the follower and show who may issue an order. Open the next encounter from the saved party. Hide module choices when disabled.
- Keys: command_summons and arena results
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover the action and refusal over HTTP and WASM. One follower returns with the same owner. Dismissal removes it from the next fight.
