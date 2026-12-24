#### FE_S31_02_sign-in-sync-and-share Sign in, sync, and share links in the app (frontend)
- Priority: medium
- Needs: BE_S31_01_accounts-and-sync, FE_S27_04_character-summary-store
- Modified: 2026-12-06
- Delivery: Sync a saved actor and replay it on a second device. Keep credentials outside command inputs and test offline play. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: An optional sign-in on the settings page; signed in, the IndexedDB stores sync in the background and show each record's state (synced, waiting, diverged with a choice of side); a "share" action on a character and a homebrew module copies a read-only link, which opens in the app with no account.
- Keys: the account card; sync state; the share action
- Files: ~12 (frontend/src/app/account.* and spec, storage.ts, characters.ts, saves.ts, the settings page, the roster, locales, frontend/e2e/sync.spec.ts, docs/backend/frontend.md)
- See: docs/theory/indexeddb.md
- Done when: a Playwright spec signs in in two browser contexts, changes a character in one and sees it in the other, resolves a diverged change, and opens a share link signed out.
