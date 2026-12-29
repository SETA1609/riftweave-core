# S06 Localization

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S06 Localization

**Goal:** The frontend and the printouts speak English, German, and Spanish, from one set of catalogs the Go core and the frontend both read (owner, 2026-11-27). Sharing the locale files with the terminal app was dropped with that app (BE_S11_02 and FE_S11_03, PO_S23_02).

**Type:** foundation

**Check it:**

1. `cd backend && go test ./...` passes; the shared locale vectors give the same answers in Go and TypeScript.
2. `riftweave print` with `locale` `de` and `es` prints every word from the catalogs.
3. `./scripts/app.sh`, then switch the language in `/settings`; the pages and the print page follow.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `FE_S11_01_frontend-i18next` | FE | Localize the frontend with i18next | APP-24 | APP-23 |
| `BE_S11_02_cli-shared-locales` | BE | One set of i18next locale files for the frontend and the human CLI (backend) | APP-28 | FE_S11_01_frontend-i18next, APP-26 |
| `FE_S11_03_frontend-shared-locales` | FE | One set of i18next locale files for the frontend and the human CLI (frontend) | APP-28 | BE_S11_02_cli-shared-locales, FE_S11_01_frontend-i18next, APP-26 |
| `FE_S11_04_frontend-screen-strings` | FE | Localize the play and character screens | FE_S11_01 | FE_S11_01_frontend-i18next |
| `BE_S11_05_shared-locale-catalogs` | BE | One set of locale catalogs for the Go core and the frontend, with a Go reader (backend) | — | FE_S11_04_frontend-screen-strings, FE_S11_08_split-locale-files |
| `FE_S06_13_frontend-own-i18n-reader` | FE | The frontend's own catalog reader in place of i18next, with plurals | FE_S11_06_frontend-own-i18n-reader | BE_S11_05_shared-locale-catalogs |
| `BE_S06_14_localized-printouts` | BE | Printouts in the reader's language: a locale for the print command | BE_S11_07_localized-printouts | BE_S11_05_shared-locale-catalogs |
| `FE_S11_08_split-locale-files` | FE | One locale folder per area, so a new page adds its own words without touching shared files | — | FE_S11_04_frontend-screen-strings |

**GitHub:** story [#268](https://github.com/SETA1609/riftweave-core/issues/268); tasks [`FE_S11_01_frontend-i18next` #328](https://github.com/SETA1609/riftweave-core/issues/328), [`BE_S11_02_cli-shared-locales` #329](https://github.com/SETA1609/riftweave-core/issues/329), [`FE_S11_03_frontend-shared-locales` #330](https://github.com/SETA1609/riftweave-core/issues/330).

**Done when:** every issue above is done; the frontend and the `print` pages render their keys in en, de, and es from `backend/contract/locales/`, read by one Go reader and one TypeScript reader that give the same answers for the shared vectors.

**Closed issues:**

- [x] `FE_S11_01_frontend-i18next` Localize the frontend with i18next (#434, 2026-11-22)
- [x] `BE_S11_02_cli-shared-locales` One set of i18next locale files for the frontend and the human CLI (backend) (dropped, 2026-11-23)
- [x] `FE_S11_03_frontend-shared-locales` One set of i18next locale files for the frontend and the human CLI (frontend) (dropped, 2026-11-23)
- [x] `FE_S11_04_frontend-screen-strings` Localize the play and character screens (#508, 2026-11-27)
- [x] `FE_S11_08_split-locale-files` One locale folder per area, so a new page adds its own words without touching shared files (#512, 2026-11-29)
- [x] `BE_S11_05_shared-locale-catalogs` One set of locale catalogs for the Go core and the frontend, with a Go reader (backend) (#699, 2026-12-21)
