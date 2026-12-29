#### FE_S23_08_station-crafting Show station crafting on the recipe page
- Priority: medium
- Needs: BE_S23_07_station-crafting
- Modified: 2026-12-28
- Was: FE_S34_03_station-crafting
- Do: Show the required station and elapsed time before confirmation and the returned grade afterwards. Hide module choices when disabled.
- Keys: craft_preview and craft results
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover the action and refusal over HTTP and WASM. The grade, time spent, steel count and refusal match the vectors.
