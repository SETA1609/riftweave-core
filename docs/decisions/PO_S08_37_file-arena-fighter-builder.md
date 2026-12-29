# PO_S08_37_file-arena-fighter-builder File the arena's missing step

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** one backend issue comes before the arena page and the prose playtests: `arena start` builds its fighters from a stored actor and a monster key (`BE_S08_36`). [V 2026-12-13: `arena_combatant` has no builder; `docs/backend/sessions.md#the-arena` calls it "a later step"; the BE_S08_32 and BE_S08_33 decisions record it]
- **Why the page cannot do it:** a fighter's `attacker`, `damage`, `dice`, and `defender` are rule numbers. Working them out in the browser would hold a rule there, which the issue forbids ("holds no rule").
- **QA_S08_35** can run with hand-built fighters, but a script that says "a level 1 melee character against two bandits" needs the builder to be a script and not a calculation. [A]
- **Not decided:** the shape of `loadout` and of a monster's damage; the issue leaves them to its spec step. [U]
