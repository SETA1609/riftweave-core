# PO_S00_69_easy-core-stories File the easy core stories and renumber

Date: 2026-12-29
Modified: 2026-12-29

- **Decision (owner):** the core is the easy game. Each richer rule is a module that can be left out, and the web app, the backend and the agent tools use only the chosen modules. The easy and the full SRD are one rule set built with no modules or with all of them.
- **Decision (owner):** one story per split, before 1.0, and the later stories renumbered.
- **Splits:** melee tactics, tactical action points, spell building, materials, the full skill list, wilderness (`S21` to `S26`). Which rows each one moves is a proposal [A].
- **Loader first:** `S20` makes the rules commands and the Python merge apply overrides and turns no module on by default. An unspecified list enables every module today.
- **Open:** how a skill group answers for single skills (`S25`); a key for the action pool block (`S22`); the content floor of 10 hazards (`S26`); whether crafting requires the materials module (`S24`).
- **Risk:** 1.0 moves later, and saved characters and vectors that use the moved rows need a migration.
