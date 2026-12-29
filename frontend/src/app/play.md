# Play pages

Modified: 2026-12-29

The play pages start from the player's current character, the profile ([sessions.md](../../../docs/backend/sessions.md#playing-as-the-profile)). `play.ts` is the shared service that decides which game a play page opens; the pages themselves hold no rule.

## Opening a game

`Play.open()` reads the current profile and:

- if the player chose a game by hand (`Saves.chosen`) under the same profile, makes that save current and opens it;
- otherwise with no saved profile character, sets `PLAY.NoProfile` and starts nothing;
- with no linked game for the profile character, starts a session from the character's stored actor and saves it linked at the character's revision (`choose: false`);
- with a linked game at the character's revision, makes the latest one current;
- with a linked game at another revision, sets `PLAY.Ask` and the `question` (the profile character and the old game) without starting anything.

Calls to `open()`, `newGame()`, `resumeGame()`, and `save()` run one at a time, so overlapping opens never start two games. `newGame()` starts a linked game from the profile character. `resumeGame()` moves the asked game's link to the character's revision, makes it current, and resolves the question. `Saves.chosen` records a game the player began or resumed by hand; `Saves.makeCurrent` makes a save current and latest played without choosing it, and `Saves.setLink` changes a save's link.

## Saving to the character

`Play.save()` takes the current save; with no save or no link on it (`record.character`), it does nothing. Otherwise it writes the save's actor back to the linked character at the link's revision through `Characters.writeBack`. When the outcome is `written` or `unchanged`, it moves the save's link to the returned revision with `Saves.setLink` and refreshes `Play.character` from the reloaded list. `Play.written` holds the result for the page to word; it is cleared when a different save is opened or a new game starts.

## The guard and picker

`profileGuard` lets a player through when the profile names a saved character, or when the chosen game belongs to the current profile. Otherwise it remembers the page in `Play.returnTo` and sends the player to `/play/pick_character`.

`rw-pick-character` lists the saved characters with a `Play as` button each, plus a link to character creation. Picking selects the character as the profile and returns to `returnTo` (or the play sheet), clearing `returnTo`.

## The play banner

`rw-play-game` sits at the top of the play sheet, the spellbook page, and the attack page. It calls `Play.open()` when created and again when the profile changes. When ready with a profile character it shows `Playing as {name}` and a `Save to character` button only while the current save is linked to that character, and always keeps the `New game` button. When the game asks, it shows the changed message with `Start a new game` and `Resume the game`. An element with `role="status"` words `Play.written` as saved, unchanged, changed elsewhere (with the character's `changed_by` and `changed_at`), or gone. Errors are shown in `rw-alert`.

The play sheet and spellbook page show their actions only while a game is open; while the question is showing, only the question is shown, and with no profile they keep the `No game in play` text. `PlaySheet.ready` resolves after `Play.open()`.

## Starting from other pages

The character page's **Play as** selects the character and navigates to `/play/character`; it starts no session there. Character creation's play button does the same, returning to `Play.returnTo` when the player came from a guarded page. The attack form, once a game is open, fills `attackerSkill` from the equipped weapon's skill (first equipped weapon by slot name, else `unarmed`) through `api.readSkill` and `api.catalog`, and `luck` from the actor's LCK; failures leave the defaults. The playthrough runner does not start from the profile: it replays fixed vectors with their own actor, and another actor's perks would make it report a difference. It saves with `choose: false`, so the play sheet still opens the profile's game.

## Words

The `play` area registers `locales/play/{en,de,es}.json` with `I18n` in the picker and the play banner.

## Notes moved from the code

### `Play.openNow`

At `if (this.state() !== PLAY.Ready || this.character()?.character.id !== profile) this.state.set(PLAY.Opening);`:

Opening the same character again keeps the page on screen.
