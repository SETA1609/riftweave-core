### BE_S08_19_character-portrait A portrait on the character file (backend)
- Added: an optional `portrait` on a character file's sync fields (`common.json#/definitions/character`): a WebP, PNG, or JPEG image of at most 256 KiB in base64. A larger one, another type, or bad base64 is refused with the field named; a changed portrait is a change to the sync rule, and a duplicate keeps it.
