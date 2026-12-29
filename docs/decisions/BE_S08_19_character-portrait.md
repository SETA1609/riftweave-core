# BE_S08_19_character-portrait A portrait on the character file (backend)

Date: 2026-11-29
Modified: 2026-12-07

- **Decision (the spec step):** an optional `portrait` `{media_type, data}` on `common.json#/definitions/character`, the sync fields, as the issue says; `media_type` one of `image/webp`, `image/png`, `image/jpeg`, `data` standard base64 of at most 256 KiB decoded [V 2026-11-29, `TestACharacterFileCarriesAPortrait`].
- **Two checks, one limit:** the contract caps `data` at 349528 characters (the base64 length of 256 KiB) so a schema reader refuses a large one without decoding; the Go check (`checkPortrait` in `files.go`) decodes it and refuses more than `MaxPortraitBytes`, and an empty or non-base64 string, each problem naming its field.
- **The sync rule counts it:** `sameContent` compares portraits too, so the same revision with another portrait is `diverged`, not `unchanged` [V 2026-11-29]. A duplicate keeps the portrait.
- **Field order:** `Portrait` sits between `Name` and `Revision` in `files.Character`, so a file is still written with its keys sorted.
- **Regenerated:** `docs/backend/contract-diagram.md` (`contract_diagram.py --write`) and `frontend/src/api/openapi.d.ts` (`npm run generate` against a server built from this branch), which CI checks against the contract.
- **Not here:** picking, scaling, and showing the portrait in the app are FE_S08_20; monsters have none in core [U: a module image field, later].
