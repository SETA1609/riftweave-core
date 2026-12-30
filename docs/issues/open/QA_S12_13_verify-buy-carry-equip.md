#### QA_S12_13_verify-buy-carry-equip Verify buy, carry, and equip across the page and servers
- Priority: high
- Needs: FE_S12_10_inventory-and-coins
- Modified: 2026-12-29
- Was: QA_S09_13_verify-buy-carry-equip
- Do: Run one fixture (buy a sword, equip it, sell a potion, go over capacity, one refusal) on the page, over HTTP, and through `execute`.
- Done when: the results match and the log replays.
