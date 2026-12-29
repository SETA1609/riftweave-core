# context.ts

Modified: 2026-12-29

## `save`

At `}`:

Storage is blocked (a private window, a sandbox): the choice lasts until the page closes.

## `AppContext.constructor`

At `effect(() => {`:

`data-theme` on &lt;html> picks the tokens in styles.css; `system` leaves it off, so the prefers-color-scheme block decides.
