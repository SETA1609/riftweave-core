# FE_S22_04_roll-target-and-meters The roll target, the resource meter, and the stepper

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** three components in `frontend/src/app/ui/`, each with a sibling `.md`, and the skill resolution screen rolls through `rw-roll-target`. [V 2026-12-11, `ng test`: 467 passed; Playwright, all projects, with `e2e/menus.spec.ts` in the API and the WebAssembly app]
  - **The roll target computes nothing.** The target is read from `resolution` with a probe roll (50) whenever the request changes, so the number on screen is the core's before any roll; the base and the modifiers listed are read from the request. A roll's margin and tag are the core's `margin`, `tags`, and `success`: `CRIT` and `FUMBLE` outrank `PASS` and `FAIL`. [V 2026-12-11, `roll-target.spec.ts` compares the page with the command for the same roll]
  - **A physical roll** is part of the block (the mockup has it): the number is used as typed. [A]
  - **The screen's own roll field is gone.** The resolution screen kept its skill, value, LCK, and free target modifier; its roll number field, "roll for me", and "Resolve" buttons are the block's roll button and physical roll. `menus.spec.ts` and `app.spec.ts` follow. The screen offers no situational buttons; the block takes them for the screens that do (the attack screen, the play sheet). [A]
  - **The stepper is not `rw-point-stepper`.** That one asks its page to add or remove a point (creation). This one holds a value, with limits, larger steps, and the keyboard.
- **Differences from the issue:** `rw-pool-bar` already draws a bar with its fraction, so `rw-resource-meter` is the same bar with a model and the play sheet still uses the pool bar. The play sheet moves to the meter when it gets a stepper beside it (the issue's file count did not leave room for the move); the design guide says so. The locale keys are in `src/locales/roll-target/` and the existing `resolution` area, not `en.json`, `de.json`, and `es.json`, which no longer exist as one file.
- **Risk:** two bars until the play sheet moves.
