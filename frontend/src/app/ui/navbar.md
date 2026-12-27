# navbar.ts

Modified: 2026-12-27

`rw-navbar` (FE_S08_17, redrawn by FE_S08_23): the app's header, pinned to the top of the window, laid out after the navbar mockups (docs/design/README.md#the-navbar). The shell shows it above every screen.

- **Pinned:** the host is `position: sticky; top: 0`, so it stays in view while a long screen scrolls and takes its own room. It reaches the page's edges by a negative margin the size of the page margin, and pads a phone's notch with `env(safe-area-inset-*)`.
- **One 56px row, no inline links at any width:** the brand (an icon tile and the name as the link home, the page's `h1`), the game in play as a pill, the language select, the theme toggle, GitHub, and one menu button.
  - **Under 400px** the tile gives its room to the name; under 360px the language shows only its flag.
  - **Under 768px** the pill is not in the bar; the game in play shows in the open panel. The current-character switcher (`rw-profile-switcher`, FE_S25_07) is in the open panel too, so the bar stays one row; from 768px it sits in the bar. It renders nothing while no character is saved ([profile-switcher.md](profile-switcher.md)).
  - **From 1024px** a divider before the pill, a chevron on the language, the theme's name beside its icon, the word on the menu button, and 36px controls instead of 44px.
- **The pill** is the game in play by its save's name (`Saves.current`), absent before a game starts. It is the mockup's shape, not a session status or a switch (owner, 2026-12-04).
- **The panel** (`NAV_MENU_ID`) is a drawer as wide as the page under 1024px and a 24rem popover from there:
  - **Views:** the entries `menu.json` flags `"nav": true` (`navViews`), two columns in the popover. Each has an icon and a second line from `VIEW_ICONS` and `nav.view_<key>`; a newly flagged entry shows with a plain dot and no line until it gets them. The character sheet's line is the game in play.
  - **The rest of the main menu**, but Import.
  - **Session and rules:** the rules version, the game in play, Import, and Print, which prints the game's character as it is now (`print` kind `sheet`, FE_S09_04) and is disabled with none.
- **Closing:** a followed link, a click outside, and Escape; while the panel was open Escape stops there, so it does not also go back a screen (FE_S08_12). The button carries `aria-expanded` and `aria-controls`.
- **GitHub** (`REPOSITORY_URL`) is an icon pinned in the bar at every width, and opens in a new tab with `rel="noopener"`.
- **Not from the mockups:** the UI codex, the engine version, the room, and French and Japanese: nothing stands behind them.
- **Words** are `nav.*` locale keys in en, de, and es.

References: [frontend.md#conventions](../../../../docs/backend/frontend.md#conventions), [language-select.md](language-select.md), [theme-toggle.md](theme-toggle.md). [U]
