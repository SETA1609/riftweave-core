# PO_S28_01_file-frontend-parity-issues File the frontend parity issues

Date: 2026-12-04
Modified: 2026-12-07

- **Decision:** a new story, S28, with six frontend issues for the commands the web app does not call: `rest`, `consume`, `conditions`, `casting`, `spellcraft`, `attack_sequence`, `ammunition`, `actions`, `stance`, `overwatch`, `command_summons`, `share`, `wuxing`, `hazard`, `loot`, `economy`, and the condition card of `print` (owner, 2026-12-04).
- **The audit:** the app's code outside its specs calls `author`, `bestiary`, `catalog`, `combat`, `derived`, `encounter`, `monster_sheet`, `print`, `resolution`, `stored_actor`, and `session`; the playthrough screen only replays a fixed vector file [V 2026-12-04, a search of frontend/src/app]. `rest`, `consume`, `conditions`, `casting`, and `spellcraft` run as session steps [V 2026-12-04, backend/core/session.go].
- **Covered elsewhere:** `creation` (FE_S25_05), `progression` (FE_S08_02, which waits for BE_S08_01).
- **No page of their own** [A]: `formula` and `modifiers` (the calculators under other commands), `dev` (the browser console), and `file`, `settings`, and `menu` (formats and data).
- **Design:** no mockup shows these screens, so each borrows the layout of the nearest one (owner, 2026-12-04).
- **Open:** `play/character` is also the route BE_S08_01 names for the player's session; FE_S28_02 makes the screen and FE_S08_02 adds to it [A].
