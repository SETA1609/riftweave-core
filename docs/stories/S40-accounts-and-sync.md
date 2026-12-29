# S40 Accounts, sync, and share links

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S40 Accounts, sync, and share links

**Goal:** An optional account keeps a person's characters, saved games, encounters, campaigns, and homebrew on every device they sign in on, merged by the sync rule, and a read-only link shares a character or a homebrew module. Without an account the app works offline as it does today.

**Type:** core

**Check it:**

1. **Rules:** `cd backend && go test ./...` passes.
2. **Backend:** The sync rule merges two devices' changes as `BE_S31_01` specifies.
3. **Page:** `./scripts/app.sh`, then a character changed on one signed-in device shows on another; a share link opens read-only.
4. **Agent:** n/a (see the Chain).

**Checked:** not yet

**Delivery:** Start with a working local save. Check the same actor and session after a sync. Exercise account permissions through the service and keep secrets out of gameplay commands. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S40_05_accounts-and-sync` | BE | Accounts, sync between devices, and share links (backend) | BE_S39_05_accounts-and-sync, BE_S31_01_accounts-and-sync | BE_S38_09_room-log-supabase |
| `FE_S40_06_sign-in-sync-and-share` | FE | Sign in, sync, and share links in the app (frontend) | FE_S39_06_sign-in-sync-and-share, FE_S31_02_sign-in-sync-and-share | BE_S40_05_accounts-and-sync, FE_S27_04_character-summary-store |

**GitHub:** story [#562](https://github.com/SETA1609/riftweave-core/issues/562); tasks [`BE_S40_05_accounts-and-sync` #560](https://github.com/SETA1609/riftweave-core/issues/560), [`FE_S40_06_sign-in-sync-and-share` #561](https://github.com/SETA1609/riftweave-core/issues/561).

**Done when:** every issue above is done, and a character changed on one signed-in device shows on another.
