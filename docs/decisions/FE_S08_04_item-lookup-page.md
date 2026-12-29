# FE_S08_04_item-lookup-page Look up items (frontend)

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** one table of every item collection, not a tab per collection: the compendium already shows each collection with its own columns, so this page adds what it cannot, items of every kind side by side on the fields they share (kind, slot, material, phase, tier, price in copper). [V 2026-12-10, `items.spec.ts`, `e2e/items.spec.ts` over both transports]
- **Decision:** the open item is its whole ref in the URL, since a weapon and a crafted item can share a key. [A]
- **Decision:** a web-only menu entry (`apps: ["web"]`): the human CLI is frozen (S23), and agents read the same rows with `catalog list`. [A]
- **Differences from the issue:** no new contract key beside the menu entry; the price filter is the table's range on `price_copper` (BE_S08_27). Material is the crafted item's `material_key`; a base item's `default_materials` are where it is sold, not its material, so they are not a filter. [A]
- **Built with:** the test-first flow: the Vitest and Playwright specs were written and run red first, two Haiku attempts implemented the page against them, and the one reusing `valueAt` and `inTurns` was kept.
- **Open:** `e2e/compendium.spec.ts` fails on `chromium-wasm` (the perk link in an opened entry does not show); this branch does not touch the compendium. [V 2026-12-10, run against this branch] [U whether development fails the same way]
