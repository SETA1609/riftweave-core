# FE_S25_11_turns-only-in-the-web-app The web app shows turns, never seconds (frontend)

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** one helper, `inTurns` (`frontend/src/app/turns.ts`), shows a time as turns on every page: a numeric `duration` becomes `turns` (`ceil(seconds / seconds_per_turn)`, 5 per turn), an instant effect (1 second) reads `duration: instant`, and `seconds_left` becomes `turns_left`. The play sheet's own copy moved there. [V 2026-12-09, `turns.spec.ts`, `ng test` 367 passed]
  - **Where it is applied:** the compendium's listed rows, the bestiary's opened row and sheet, and `rw-key-value-list`, which every page that shows a command answer whole uses (the attack result, the resolution check, the combat-support blocks, the sheet, the spell check). The spell editor's duration field is typed in turns and kept in the row as seconds (`setEffectTurns`; 0 is instant), so what the editor exports is what the core counts.
  - **Which pages showed seconds today** (the issue's [U]): the compendium (an applied effect's `duration` in spells, consumables, ingredients, maneuvers, and crafted items), the bestiary's monster row, and the spell editor's "duration" field. The attack page's own steps and the resolution page show no time. The combat-support blocks show answers whole, so they go through the key-value list.
  - **Sent turns:** `consume` already sends `turns`; no page sends `advance` seconds. [V 2026-12-09, `play-sheet.ts`]
- **Differences from the issue:** the attack and resolution pages need no change of their own: the key-value list covers them. The red spec for the instant case expected `turns: instant`; the helper keeps the field `duration: instant`, so a person reads "duration instant", and the spec was corrected with the implementation.
- **Open:** a `duration` that is a number but not seconds would be shown wrongly; none exists in the data today. [U]
- **Risk:** the frontend tests need `NODE_OPTIONS=--no-experimental-webstorage` on Node 26, the wasm build (`scripts/build-wasm.sh`), and the server on port 8080.
