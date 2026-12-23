# Files

Modified: 2026-12-12

Anything a person makes in one app can be exported as a file and imported into the other
(APP-30). One envelope holds every kind, defined once in
[`backend/contract/file.json`](../../backend/contract/file.json):

```json
{
  "data": { "...": "exactly what the command contract already returns" },
  "modules": [{ "id": "factions", "version": "0.1.0" }],
  "riftweave": "character",
  "rules_version": "0.1.0"
}
```

| `riftweave` | `data` is | Made by |
| --- | --- | --- |
| `character` | a stored actor (`common.json#/definitions/stored_actor`), with its sync fields in `character` | character creation; the [character list](#the-character-list) |
| `session` | a session (`common.json#/definitions/session`), the save of APP-16 | a saved game |
| `spell` | a spell row as `spells/core.json` holds it, which the `author` command accepts (APP-10) | spell creation (APP-22) |
| `monster` | a monster row as the files of `monsters/` hold it, which `print` composes and checks ([print.md](print.md#custom-monsters-and-npcs), BE_S09_07) | a GM, by hand until the editor (BE_S20_03) |
| `build` | a build row as `builds/core.json` holds it (`build.schema.json#/definitions/build`), which `build list` checks and `build apply` makes a character from with `custom` ([builds.md](builds.md), BE_S07_05) | a GM or a player, by hand until the build page (FE_S07_06) |

The **settings** file keeps its own format, which already names its kind (`"riftweave":
"settings"`, [settings.md](settings.md)); an import that finds it hands it to the settings
import. No format is new: `data` is what a command already returns, so a file can be fed to the
next command as it is. [A]

## The ruleset's own files

The Go loader (`backend/internal/data/load.go`) reads a collection from every file of its directory when the array is named like the directory (`skills/` holds `skills`), in file-name order, so `skills/a.json` and `skills/b.json` fill one table whose indexes follow that order. A file that holds another array, a name that starts with a dot, and `bases/` are left out. A key in two files is one error naming both; a collection with no file is an error naming `core.json`. A collection named unlike its directory (`combat/damage_types.json`) is still one file. `MergeCollection` (`collection.go`) runs the cases of `ruleset/tests/fixtures/collections/cases.json`, the same as Python. [V 2026-12-13, `collection_test.go`, `load_test.go`]

`data.CollectionRows` is that read, once, for every Go reader that names a collection's file (BE_S02_11): the loader's tables, the monster levels and loot, the monster composition's base lookup, and the catalog's lists. A collection whose array is not named like its directory, and the equipment files (one directory, six arrays), read the one file named. Monsters can be split by family without a Go reader breaking. [V 2026-12-15, `go test ./internal/data ./internal/monster ./internal/catalog`] Steps with a reader of their own (effect refs, conditions, spells, hazards, items, loot tables) still name one file.

## Rules both apps keep

- **One layout.** Keys sorted, a two-space indent, and a final newline, as the settings file, so
  a file exported by either app is byte for byte the same.
- **Checked before it applies.** The envelope must name a kind, `rules_version`, `modules`, and
  `data`; the data must validate against the contract (a character and a session against
  `common.json`, a spell through the `author` command's check). A file that fails is refused
  with the schema's messages, and nothing changes.
- **Another rules version warns.** A file made with other rules still opens when its data
  validates, with a warning that names both versions. [A]
- **A missing module stops the import.** `modules` lists the modules enabled where the file was
  made. A module this device does not load would lose the rows that need it, so the import stops
  with an alert naming the module and every `module:<id>/…` ref in the data, and goes on only
  when the person enables the module or confirms the loss (owner, 2026-11-16). A module loaded
  here at another version warns.

## In the CLI

```
riftweave export <character|session|spell|monster> [file]  the data from the file or stdin, in the envelope, on stdout
riftweave import <file>                                       check it, then print {"kind", "data", "warnings"}
riftweave import <file> --enable-modules                      enable the missing modules in the settings file, then import
riftweave import <file> --accept-loss                         import without the missing modules
```

`export` stamps the file with these rules and the settings file's enabled modules, at the
versions their manifests name. The main menu of `riftweave play` has **Import**: a path, and the
same check; a character becomes the character a dev session starts from, and a session the dev
panel's session. Adding ` --accept-loss` to the path goes on past a missing module. [V
2026-11-18, `files_test.go` and `play_test.go`, run in CI]

## In the frontend

- **Import** on the home page (`/import`, `frontend/src/app/file-import.ts`) opens one file of any kind. The envelope is read by `frontend/src/app/files.ts`, with the CLI's rules and messages, and the data is checked by the core: a character by the `stored_actor` command, a session by a replay, a spell by the `author` command. A character starts a save; a session becomes a save; a spell is checked and waits for spell creation (APP-22); a settings file goes to the settings import.
- **A missing module** shows the CLI's alert, word for word, with **Enable and import** (only for a module this app has) and **Import anyway**. Another rules version shows a warning and still imports.
- **Export**: **Export character** on character creation, and **Export file** for each saved game, both stamped with the rules the session runs and the enabled modules at their manifests' versions. The backup download stays the session JSON itself (APP-16).

[V 2026-11-18, `files.spec.ts` and the end-to-end specs, run in CI]

The web app does not import a `monster` file yet; it refuses it as an unknown kind until the
custom monster page (`FE_S09_08`). [A]

## Fixtures

`ruleset/tests/fixtures/files/` holds a file of each kind, one that names the factions module,
and one whose character breaks the contract twice (level 0, which the schema refuses, and a slot that holds no item, which the `stored_actor` command refuses). `test_contract.py` validates them against
`file.json` and checks their layout; the Go tests import each kind and export it back byte for
byte, and `files.spec.ts` reads and writes each back the same way. `character-synced.riftweave.json` is a player's character with its sync fields; `characters_test.go` carries it from a player's list to a GM's party and back. [V 2026-11-20, `go test ./cmd/riftweave`, `test_contract.py`]

## The character list

The apps work with no connection, so a GM and four players can play offline and pass characters
by hand (BE_S07_03, owner 2026-11-16). Each app keeps a **character list**: the CLI in
`os.UserConfigDir()/riftweave/characters/` (or `RIFTWEAVE_CONFIG_DIR/characters/`), one
character file per character, named `<id>.riftweave.json`; the frontend in IndexedDB
(database `riftweave-characters`, store `characters`, keyed by `character.id`; FE_S07_04). The list shows each character's name, level, last change, and
who made it, and opens, exports, imports, duplicates, and deletes them.

The stored actor names the `race` and the `background` it was made with (BE_S25_14); creation and `build` write them, and a character made before has neither, so its summary leaves them out. A summary reads them from the actor, so a roster can show and filter on them.

**The roster (FE_S25_06).** The web app's list is a roster: each card shows the race and the background beside the name and level, with a mark on the current character (the profile). A text filter on the name, filters on race, background, and level (both bounds inclusive), and a sort by name, level (highest first), or last change (latest first) narrow it; the page says how many of how many show. A card can be selected as the profile; deleting asks first, and deleting the profile's character clears the profile. `frontend/src/app/roster.ts` holds the filter and the sort as pure functions. [V 2026-12-13, `roster.spec.ts`, `character-list.spec.ts`, `e2e/characters.spec.ts`]

A character file carries its **sync fields** in `character`, beside `data`
(`common.json#/definitions/character`):

```json
"character": { "changed_at": "2026-11-19T18:30:00Z", "changed_by": "player", "id": "5f0c7a52-…", "name": "Mira Vell", "revision": 3 }
```

- `id` is a UUID made when the character is created; it never changes. [A]
- `revision` is raised by one on every change; `changed_by` (`gm` or `player`) and `changed_at`
  (RFC 3339, UTC) say who made the last one and when. [A]
- Only a character file has them. A character file without them (APP-30's) imports as a new
  character: a new id, revision 1, the name given (else "Unnamed character"), changed by the
  importing side (`player` unless told `gm`). [A]
- A duplicate is a new character: a new id, revision 1, the name plus " (copy)". Exporting
  changes nothing, so the revision stays.

### Held templates

A character file keeps its held templates in the stored actor's `templates`, each a ref
`core:template/<key>` and how it came (`granted` or `outside_rules`). A file saved before
GD_S20_13 holds them as `core:character_template/<key>`; it is read as the new ref and written as
the new one, so an old file keeps working and is rewritten on its next save
([templates.md](../core/templates.md#the-names)). [V 2026-12-12, `template_ref_test.go`]

### The portrait

A character may carry a **portrait** in its sync fields (BE_S08_19), so its picture travels with
the file between a GM and a player:

```json
"portrait": { "data": "iVBORw0KGgo…", "media_type": "image/webp" }
```

- `media_type` is `image/webp`, `image/png`, or `image/jpeg`; `data` is the image in standard
  base64, at most 256 KiB once decoded (`MaxPortraitBytes`), so a file stays small to pass by hand
  [A]. A file with one of another type, too large, or not base64 is refused with the field named
  (`portrait.media_type`, `portrait.data`), and nothing changes.
- It is optional: a file without one imports as before, and no rule reads it. `derived`, the
  sheet, and `print` leave it out.
- A new, changed, or removed portrait is a change, so the side that makes it raises the
  revision; at the same revision, a different portrait is `diverged`, as a different name or
  actor is. A duplicate keeps it. [V 2026-11-29, `go test ./cmd/riftweave`]
- Monsters have none in core: the ruleset ships no art, so a monster shows an icon for its
  creature type (FE_S22_08).
- In the browser a player picks any image on the character's card; it is cropped to its centre
  and scaled to 256×256 WebP before it is stored (`frontend/src/app/portrait.ts`, FE_S08_20).

### The sync rule

An imported character file is compared with the saved character of the same `id`
[A, owner 2026-11-16]:

| The file's revision | Outcome | What changes |
| --- | --- | --- |
| no saved character has the id | `added` | the file is saved |
| higher than the saved one | `replaced` | the file replaces the saved one |
| lower than the saved one | `refused` | nothing; the note names both revisions |
| the same, with the same name and actor | `unchanged` | nothing |
| the same, with another name or actor (both sides changed it) | `diverged` | nothing: both sides are shown, and the person keeps one (`kept` for the saved side, `replaced` for the incoming one) |

It never merges field by field. Who changed it and when are not compared. A module the file
names that this device does not load stops the import as for any file
([above](#rules-both-apps-keep)).

### The hand-off

Before a session each player exports their character and sends the file any way they like (a
chat, a USB stick, a shared folder). The GM imports each one and adds it to the session's
**party** ([sessions.md](sessions.md#the-party)). The session plays offline on the GM's device.
Afterwards the GM exports the party, one file per player: a character the session changed goes
out one revision higher, changed by `gm`, now; one it did not change goes out as it was loaded.
The session records the export, so a GM who exports mid-session and again at the end sends
revision 4 and then 5, never 4 twice with other content.
Each player imports theirs, a higher revision, so it replaces the saved one. [V 2026-11-20,
`characters_test.go`]

### In the frontend

`Characters` (`frontend/src/app/characters.ts`) applies the same rule with the same outcomes and
notes, so a file passes from a player's browser to a GM's CLI and back: the export of a saved
character is its file byte for byte (`character-synced.riftweave.json` round-trips), named as the
CLI names it (`mira-vell-5f0c7a52.riftweave.json`). The data is checked by the core
(`stored_actor`) and a module this browser does not load stops the import, as on the Import page.
Before either, the `character` block and the `modules` entries are checked in the CLI's own words
(`CheckCharacter`: a lowercase UUID id, a name, a whole revision of at least 1, `changed_by`, an RFC
3339 `changed_at`, and a portrait's type, base64, and 256 KiB), so a bad file is refused with the
field named and nothing is written (FE_S07_10). [V 2026-11-21, `characters.spec.ts`]

The list is read from summaries, not actors (FE_S27_04, [characters.md](../../frontend/src/app/characters.md)):
database `riftweave-characters` version 2 adds `character_summaries` (id, name, lowercased name,
sex, race, background, level, revision, `changed_at`, with indexes on `name_lower`, `race`,
`level`, `changed_at`, and `[race, level]`), the one-record `profile`, and `drafts`. Saving,
importing, or deleting a character writes `characters` and `character_summaries` in one
transaction, and deleting the profile's character clears `profile` in it; a filter or a sort is an
index query with a count, and a full actor is read only when one is opened. [V 2026-12-02,
`characters.spec.ts` on `fake-indexeddb`]

### In the CLI

```
riftweave characters list                                    every saved character: id, name, level, revision, changed_by, changed_at
riftweave characters show <id>                               its sync fields and its stored actor
riftweave characters export <id> [file]                      its character file, stamped with these rules and the enabled modules
riftweave characters import <file> [--name <name>] [--as gm|player] [--keep saved|incoming] [--enable-modules | --accept-loss]
riftweave characters duplicate <id> [--as gm|player]
riftweave characters delete <id>
riftweave characters party add <session file> <id>           load a saved character into the session file's party
riftweave characters party export <session file> <directory> one character file per party member
```

An import prints its report (`outcome`, `character`, `note`, `warnings`). A `refused` or
`diverged` import exits 1 with the report on stderr and changes nothing; a diverged report holds
both sides (`saved`, `incoming`), and `--keep` picks one. The human CLI's **Characters** screen
does the same ([app-layout.md](app-layout.md#characters)).

## The profile

A single player selects one saved character as the **profile**, the current character, and play
starts from it (BE_S25_04). [V 2026-11-29, `go test ./cmd/riftweave ./mcp`]

- **What it holds:** `common.json#/definitions/profile`, `{character_id, selected_at}`: the id of a
  character in this device's list, not a copy, so a change to the character shows in the profile.
- **Where:** on this device, beside the character list (`<config>/riftweave/profile.json`, or
  `RIFTWEAVE_CONFIG_DIR/profile.json`), not in the settings file, which travels between devices
  where the id means nothing [A].
- **It never names a missing character:** deleting the profile's character clears the profile, and
  a profile whose character is gone by other means is cleared when it is read.
- **Play starts from it:** `session` with `operation: start` and no `start` starts from the
  profile's character, and fails with "no profile" when none is selected; a `start` given wins.

```
riftweave characters select <id>                             make it the profile: {profile}
riftweave characters current                                 {profile, character}: the profile and its character's sync fields
riftweave characters unselect                                clear it: {profile: null}
```

`characters current` with no profile, and `select` with an id the list lacks, exit 2 with the
reason. Over MCP the same are `profile_get`, `profile_select`, and `profile_clear`
([mcp.md](mcp.md#tools)).

## The monster list

A GM's own monsters (BE_S20_03), one written row per key, in `monsters/` beside the settings
file. A row is a monster as the files of `monsters/` write one: a `key`, a `base` (a creature type or
a core monster), and `overrides` ([actor-sheet.md](../core/actor-sheet.md#a-custom-monster)).

- **Checked before it is kept:** the core composes the row through its base and templates and
  checks it as `print` and `bestiary` do (`core.CustomMonster`): every reference, the schema, the
  maximum level, and the skill cap. A row with problems is refused with all of them and nothing is
  saved. No player limit applies: no point-buy, no attribute cap, perks at any rank.
- **Every save shows the stat block:** the row as written, `composed`, and `sheet`, the
  `monster_sheet` result with evasion and each attack's skill read, as the printed block shows them.
- **Starting one:** from a creature type (a blank humanoid by default) or a core monster, with
  its label from the key; one from a core monster starts at that monster's level.
- **Files:** a monster exports as a `monster` file (the envelope above) and imports on another
  device; a file that names a module this device does not load is refused. [A] A balance note for
  a monster outside its role's band waits for `GD_S20_11_monster-balance-guideline`.

```
riftweave monster new <key> [--from core:creature_type/<key> | core:monster/<key> | custom:monster/<key>]
                    [--template slot=key,slot=key] [--override '{"field": value}']
riftweave monster options <from>       the open slots with their templates, the filled slots, and the fields an override may change
riftweave monster edit [file]          a row from the file or stdin, checked and saved: {monster, composed, sheet}
riftweave monster show <key>           the saved row checked again
riftweave monster list                 [{key, label, level, role}], or a key's problem
riftweave monster export <key> [file]  the monster file
riftweave monster import <file>        save the file's monster
```

A refused row exits 1 with `{error, problems}` on stderr. Over MCP the same are `monster_new`,
`monster_options`, `monster_save`, `monster_list`, `monster_export`, and `monster_import`
([mcp.md](mcp.md#tools)).

**Templates, a base, and overrides** (BE_S20_12): a monster is composed as a base, then its templates, then its own
overrides ([composition.md](../core/composition.md)), and a new one chooses each.

- **Templates** are written `slot=key` (`element=fire`, `power=elder`), one per slot; a core
  `core:template/<key>` ref names a key too. A template that does not fit its slot, two in one slot, and a slot the
  base already fills are refused. They are saved as the row's `templates`, and the overrides land last.
- **A custom monster is a base:** `--from custom:monster/<key>` starts from a saved one, with its
  templates and overrides, and its level (a derived monster states its own). The base must be saved; a
  monster that is its own base, however far round, is refused with the chain. A file that names a custom base
  imports only where that base is saved.
- **Where a field came from:** every save answers `sources`, each field of the composed row as
  `overridden` (the row's overrides), `templated` (a template, its base's too), or `inherited`.
- **Options:** `monster options <from>` is the answer an editor picks from: `slots` (open slots, each with
  the templates that fit: key, label, slot), `filled` (the slots the base fills, with their template), and
  `overrides` (the fields an override may change). [V 2026-12-12, `monsters_test.go`, `mcp_test.go`]

