# character-block.ts

Modified: 2026-12-23

The sync fields of a character file, checked before anything is stored (FE_S07_10). `checkCharacter` and `checkModules` return null or one sentence. They do not throw. `Characters.import` throws that sentence, before `checkActor` and before any write. A file with no `character` block is not passed to `checkCharacter`; it still imports as a new character. `checkModules` always runs on `modules`.

The words are the Go CLI's (`backend/cmd/riftweave/files`, `CheckCharacter` and `checkPortrait`). A file one app refuses, the other refuses in the same words. A value whose JSON type Go would reject while unmarshalling is `<field> <value> is not a <type>`: a string is quoted, a number is bare, and a missing module `version` is the word `undefined`.

## The character block

A value that is not a plain object (null, a string, a number, an array, or undefined) is only "the character is not an object". Otherwise every field at fault is named, in this order, joined by `; ` after `CHARACTER_PROBLEM`:

1. `id` matches `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`. Left out, it is `id ""`.
2. `name` is a non-empty string. Left out, it is empty.
3. `revision` is a whole number (an integer, not a string and not a fraction) of at least 1.
4. `changed_by` is `gm` or `player`.
5. `changed_at` parses as RFC 3339 (`time.Parse(time.RFC3339)`: `YYYY-MM-DDTHH:MM:SS` with `Z` or `±HH:MM`, an optional fraction after a dot or a comma, a real calendar day). Left out, it is `changed_at ""`.
6. `portrait` left out, null, or undefined is fine. Otherwise `media_type` is one of `image/webp`, `image/png`, `image/jpeg`, and `data` is standard base64: the alphabet, a length that is a multiple of 4, and padding. Empty or illegal data is "portrait.data is not standard base64". The size is the decoded length, and over 262144 bytes it says how many.

## The module entries

After `MODULE_PROBLEM`, in entry order, skipping a good entry:

1. `modules` is an array, or "modules is not a list".
2. Each entry is a plain object, or `modules[i] is not an object`.
3. `id` matches `^[a-z0-9][a-z0-9_-]*$`. Left out, it is `modules[i].id ""`.
4. `version` is a string. Left out, it is `modules[i].version undefined`.
