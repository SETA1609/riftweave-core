#### GD_S40_07_threat-rating-rules Rate a monster's threat from what it can do
- Priority: medium
- Needs: —
- Modified: 2026-12-29
- Was: GD_S33_11_threat-rating-rules
- Do: Write the simple rule in `docs/core/balance.md` with vectors and rows: a monster rates higher than its level when an effect of it stops or cuts a turn (paralyze) or keeps doing damage (bleed). The rating is computed from the row, never written into it. Say what the weights are and why.
- Done when: the vectors show a level 1 monster with paralyze or bleed rated above a simple level 1 attacker, and pass in Python.
