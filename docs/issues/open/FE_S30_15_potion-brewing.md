#### FE_S30_15_potion-brewing Show potion brewing on the recipe page
- Priority: medium
- Needs: BE_S30_14_potion-brewing
- Modified: 2026-12-29
- Was: FE_S23_12_potion-brewing, FE_S34_07_potion-brewing
- Do: Choose ingredients and inspect known effects before brewing. Show new discoveries and the dose after use. Hide module choices when disabled.
- Keys: craft and consume results
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover the action and refusal over HTTP and WASM. The discovered effects, duration, toxicity and remaining doses agree.
