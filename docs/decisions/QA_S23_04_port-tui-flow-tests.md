# QA_S23_04_port-tui-flow-tests Keep the terminal app's flow tests as core vectors and web end-to-end tests

Date: 2026-12-02
Modified: 2026-12-07

- **Decision:** each of the 25 tests that drive the terminal app (`play_test.go`, `compendium_test.go`, `print_test.go`, `bestiary_test.go` in `backend/cmd/riftweave/`) has a replacement that does not import `play/`: a core vector or core test when it checks a rule, an agent-CLI test when it checks the CLI, a web end-to-end test when it checks a person's flow. A test of the terminal itself (its key handling, its text fields, its need for a TTY) goes with the app in BE_S23_05.
- **Where each went** [V 2026-12-02: every Go replacement passes under `go test ./...`; every web one passes in `playwright test`, project `chromium`, against `riftweave-server`, 41 passed and the new one 3 times]:

| Terminal-app test | Kind | Replacement |
| --- | --- | --- |
| `TestPlayCreatesACharacterOverCheckAndFinish` | rule | `creation.json`: "finish: a complete draft becomes a stored actor" (Brunna, 83 HP), run through the CLI by `TestEveryVectorThroughTheCLI` |
| `TestPlayCreationShowsThePointsLeftAndTheProblems` | rule | `creation.json`: "check: an empty draft names every step it needs" (10 points left), "check: an attribute over its maximum before race", "check: a draft with 2 points left" |
| `TestPlayUsesTheCreatedCharactersLuckForAnAttack` | UI state, goes | the app's created character was the attack form's default; the web picks the character in play through the profile (FE_S25_07). The rule it leaned on: `combat.json` "crit: LCK 4 widens the window to 7; damage doubles before DR" |
| `TestPlayRefusesANumberThatIsNotOne` | input, goes | a text field's parsing; the web's fields are number inputs |
| `TestPlayNeedsATerminal` | the app, goes | `play` itself |
| `TestCharmStaysOutOfTheCore` | core | moved unchanged to `core_imports_test.go` |
| `TestTelemetryStaysOutOfTheCore` | core | moved unchanged to `core_imports_test.go` |
| `TestPlayDevCommandsMatchTheAgentCLI` | CLI and rule | new `TestDevStepsChainThroughTheAgentCLI` (`flows_test.go`): its agent half, four dev steps on one session; `core/dev_test.go`: `TestAnItemIsAddedAndRemoved`, `TestAConditionIsInflictedAndCleared`, `TestAnInflictedEffectStacksByItsOrigin`, `TestXPAndLevel` |
| `TestPlayRollQueueFillsTheNextRollPrompts` | input, goes | rolls are inputs the client rolls (BE_S23_03); the queue was the panel's |
| `TestPlayDevRefusesABadCommandAndHasNoPanelWithoutDev` | rule and CLI | `core/dev_test.go`: `TestABadOperationChangesNothing`, `TestWithoutDevEveryOperationIsRefused`; `TestDevNeedsTheDevFlag`; `TestDevIsNotServedInTheBrowser`; `TestDevToolsOnlyWithDev` (MCP) |
| `TestPlayOpensOnTheMainMenu` | flow | e2e `menus.spec.ts`: "the app opens on the home page, and Start opens the tools" |
| `TestPlayMenusShowEveryEntryAndPendingIssues` | flow | the same e2e test and "every screen shows its title and Back, …"; APP-22 and APP-34 are pending only in the CLI (`issue_apps: [cli]`), so their pending rows go with it; a disabled web entry is checked by "settings, modules, and network are kept in the settings file" (Room, APP-17) |
| `TestPlayEscGoesBackOneMenu` | flow | e2e "Esc goes back one menu, but not from a field (FE_S08_12)" |
| `TestPlaySettingsAreSavedInTheSettingsFile` | flow | e2e "settings, modules, and network are kept in the settings file", "the language select switches every string without a reload and keeps the choice (FE_S11_01)", "the mode toggle switches light and dark, keeps the choice, and goes back to the system"; a bad file: `TestABadSettingsFileIsRefusedAndChangesNothing` (the web's language is a select, with no free text to refuse) |
| `TestPlaySettingsExportAndImport` | CLI | `TestSettingsImportThenExportGivesTheFileBack`, `TestASettingsFileImportsThroughImport`; the web's export in "settings, modules, and network …" |
| `TestPlayModulesAreCheckBoxesWithCoreLocked` | flow | e2e "settings, modules, and network are kept in the settings file" (core disabled, factions kept over a reload) |
| `TestPlayServerModeSendsCommandsToTheServer` | flow | e2e "settings, modules, and network …" (Use this server); every e2e test of project `chromium` runs over the API |
| `TestPlaySkillResolutionMatchesTheAgentCLI` | rule and flow | `resolution.json` and `resolution_examples.json` through the CLI; e2e "skill resolution resolves a check" |
| `TestPlaySkillResolutionRollsABlankRoll` | flow | new e2e "roll for me rolls a d100 for the check, sent as its input (QA_S23_04)" |
| `TestPlayImportsAFileFromTheMainMenu` | flow and CLI | e2e "Import opens a character file, and stops on a module this browser does not load (APP-30)"; `TestAFileWithAModuleThisDeviceDoesNotLoadStopsWithTheRowsAtStake` |
| `TestPlayListsImportsAndAddsCharactersToTheParty` | CLI and flow | `TestACharacterTravelsFromAPlayerToTheGMsPartyAndBack`, `TestTheCharacterListOpensDuplicatesAndDeletes`; e2e "the character list imports, exports, and follows the sync rule (FE_S07_04)" |
| `TestTheCompendiumListsFiltersAndOpensARow` | flow | e2e "the compendium works offline: weapons filter by skill, a row opens, and a prerequisite links to its perk (FE_S08_11)"; `catalog_test.go` |
| `TestPlayPrintsASavedCharacter` | rule and flow | `core/print_test.go`: `TestACurrentSheetPrintsTheSessionsNumbers`, `TestAFreshSheetPrintsFullResourcesAndNoConditions`; e2e "the character list prints a wounded character as the session holds it, and fresh (FE_S09_04)" |
| `TestTheBestiaryListsFiltersAndMarks` | rule and flow | `bestiary.json`: "reveal: the GM marks the skeleton seen for the whole table"; e2e "the bestiary lists every monster, filters by creature type, and opens a full entry with its sheet" |
| `TestThePlayersViewFollowsTheBox` | rule and flow | `bestiary.json`: "view: with the box off a player sees every entry in full, marks or not", "view: with the box on a player sees seen entries in short, known in full, and no unknown ones"; e2e "with the box on, a player sees only what the GM marked, and a seen monster hides its stats" |

- **Kept when the app goes:** `core_imports_test.go` and `flows_test.go` import no `play/`, so BE_S23_05 deletes `play_test.go`, `compendium_test.go`, `print_test.go`, and `bestiary_test.go` whole, with the helpers only they use (`press`, `started`, `matchesTheAgentCLI`, `withSettings`) [A]. `TestCharmStaysOutOfTheCore` can go with Charm's last import.
- **Open:** the web end-to-end tests ran here on Chromium against the API only; CI runs them on the WebAssembly build too [U until CI].
- **Review (differences):** the issue expected new core vectors; none was needed, since every rule a terminal-app test checked already has a vector or a core test, named above. Two tests are new and three of the app's tests have no replacement, by design (input parsing, the roll queue, the TTY check). `go test ./...` on this branch fails only the string-literal gate, as `development` does (BE_S25_04's profile command) [V 2026-12-02].
