### BE_S11_05_shared-locale-catalogs One set of locale catalogs for the Go core and the frontend
- Changed: the frontend's shared locale areas moved from `frontend/src/locales/` to `backend/contract/locales/`, where the frontend and the Go core both read them; the frontend's imports point there.
- Added: `backend/internal/i18n` (`Translate(language, key, values)`: `{{name}}` placeholders, English fallback, CLDR plural forms, no new dependency), the shared `count` area, and the shared cases in `ruleset/tests/i18n/vectors.json`.
