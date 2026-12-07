### FE_S27_02_versioned-storage-upgrades Versioned IndexedDB upgrades, tabs, failures, and persistent storage (frontend)
- Added: both browser databases open at a named version with a step-per-version upgrade; a tab closes its connection when another tab upgrades and says to reload, and says to close other tabs when an open is blocked.
- Added: a write that fails (full storage, a private window, an aborted write) is kept in memory with a message to export now, so the page keeps working.
- Added: the first saved game or character asks the browser for persistent storage once; Settings shows whether storage is persistent and how much is used.
