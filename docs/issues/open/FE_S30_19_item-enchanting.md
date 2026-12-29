#### FE_S30_19_item-enchanting Show item enchanting on the item page
- Priority: medium
- Needs: BE_S30_18_item-enchanting
- Modified: 2026-12-29
- Was: FE_S23_16_item-enchanting, FE_S34_11_item-enchanting
- Do: Preview slot cost and remaining charges. Explain why a forbidden spell cannot be selected. Hide module choices when disabled.
- Keys: craft and catalog results
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover the action and refusal over HTTP and WASM. The slot count, spell reference, remaining uses and refusal agree.
