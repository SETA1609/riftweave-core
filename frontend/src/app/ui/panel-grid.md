# panel-grid

Modified: 2026-12-09

`rw-panel-grid` (FE_S22_10): the one grid the play sheet's cards sit in. Its children are one width and one height: `repeat(auto-fill, minmax(--panel-width, 1fr))` capped at `--panel-columns` columns, rows `--panel-height` tall, and a child with more content scrolls inside its cell. A child marked `data-tall` spans two rows. The child rules (fill the cell, scroll, span) are in `styles.css`, because projected children do not take a component's scoped styles. Under 768px it is one column. The three sizes are tokens in `styles.css`; no page sets a panel size of its own.
