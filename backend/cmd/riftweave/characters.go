package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/characters"
	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/files"
	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/settings"
)

const charactersUsage = `characters list | show <id> | export <id> [file] | duplicate <id> [--as gm|player] | delete <id>
characters import <file> [--name <name>] [--as gm|player] [--keep saved|incoming] [--enable-modules | --accept-loss]
characters party add <session file> <id> | party export <session file> <directory>
characters select <id> | current | unselect`

// charactersDirectory is where the human CLI keeps the character list (docs/backend/files.md#the-character-list):
// os.UserConfigDir()/riftweave/characters, or RIFTWEAVE_CONFIG_DIR/characters when set.
func charactersDirectory(getenv func(string) string) (string, error) {
	path, err := settingsPath(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "characters"), nil
}

// libraryFor is the character list of this device, checked by the core and these rules.
func libraryFor(checker files.Checker, directory string, file settings.File, getenv func(string) string) (characters.Library, error) {
	folder, err := charactersDirectory(getenv)
	if err != nil {
		return characters.Library{}, fmt.Errorf("no settings directory: %v", err)
	}
	return characters.Library{Directory: folder, Checker: checker, RulesVersion: core.RulesVersion, Modules: moduleVersions(directory, file)}, nil
}

// printJSON writes one JSON value and a newline.
func printJSON(stdout io.Writer, value any) {
	body, _ := json.Marshal(value)
	fmt.Fprintf(stdout, "%s\n", body)
}

// flagValues splits the arguments into the positional ones and the --name value pairs and
// --switches the command allows.
func flagValues(args []string, valued, switches []string) ([]string, map[string]string, error) {
	var positional []string
	var values = map[string]string{}
	for index := 0; index < len(args); index++ {
		var argument string = args[index]
		switch {
		case slices.Contains(valued, argument):
			if index+1 >= len(args) {
				return nil, nil, fmt.Errorf("%s needs a value", argument)
			}
			values[argument], index = args[index+1], index+1
		case slices.Contains(switches, argument):
			values[argument] = "yes"
		case len(argument) > 2 && argument[:2] == flagPrefix:
			return nil, nil, fmt.Errorf("unknown option %s", argument)
		default:
			positional = append(positional, argument)
		}
	}
	return positional, values, nil
}

// charactersEntry is `riftweave characters ...`: the profile (BE_S25_04), else the character list.
func charactersEntry(args []string, dataFlag string, stdout, stderr io.Writer, getenv func(string) string) int {
	if len(args) > 0 && slices.Contains(profileCommands, args[0]) {
		return profileCommand(args, dataFlag, stdout, stderr, getenv)
	}
	return charactersCommand(args, dataFlag, stdout, stderr, getenv)
}

// charactersCommand is `riftweave characters ...` (BE_S07_03, docs/backend/files.md#in-the-cli-1):
// the character list, the sync rule on import, and a session's party.
func charactersCommand(args []string, dataFlag string, stdout, stderr io.Writer, getenv func(string) string) int {
	if len(args) == 0 {
		return fail(stderr, exitInput, "usage: riftweave %s", charactersUsage)
	}
	checker, directory, file, settingsFile, err := fileContext(dataFlag, getenv)
	if err != nil {
		return fail(stderr, exitRuleset, "%v", err)
	}
	library, err := libraryFor(checker, directory, file, getenv)
	if err != nil {
		return fail(stderr, exitInput, "%v", err)
	}
	positional, options, err := flagValues(args[1:], []string{flagName, flagAs, flagKeep}, []string{flagEnableModules, flagAcceptLoss})
	if err != nil {
		return fail(stderr, exitInput, "%v", err)
	}
	if by, given := options[flagAs]; given && !slices.Contains(files.ChangedBy, by) {
		return fail(stderr, exitInput, "--as takes gm or player, not %q", by)
	}
	call := charactersCall{args: args, positional: positional, options: options, directory: directory, file: file, settingsFile: settingsFile, library: library, stdout: stdout, stderr: stderr}
	if action, known := characterActions[args[0]]; known {
		return action(call)
	}
	return call.usage()
}

// charactersCall is one `characters` action with what it reads: its positional words and flags,
// the library, and the directory, file, and settings file of the device.
type charactersCall struct {
	args         []string
	positional   []string
	options      map[string]string
	directory    string
	file         settings.File
	settingsFile string
	library      characters.Library
	stdout       io.Writer
	stderr       io.Writer
}

// characterActions answers each `characters` action with its handler. Adding one is one row.
var characterActions = map[string]func(charactersCall) int{
	characterList:      listCharacters,
	characterShow:      showCharacter,
	characterExport:    exportCharacter,
	characterDuplicate: duplicateCharacter,
	characterDelete:    deleteCharacter,
	characterImport:    importCharacter,
	characterParty:     partyCharacters,
}

// partyActions answers each `characters party` action by its first word.
var partyActions = map[string]func(charactersCall) int{
	partyAdd:    partyAddAction,
	partyExport: partyExportAction,
}

func (call charactersCall) wants(count int) bool { return len(call.positional) == count }

func (call charactersCall) usage() int {
	return fail(call.stderr, exitInput, "usage: riftweave %s", charactersUsage)
}

func listCharacters(call charactersCall) int {
	if !call.wants(0) {
		return call.usage()
	}
	entries, err := call.library.List()
	if err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	printJSON(call.stdout, entries)
	return exitOK
}

func showCharacter(call charactersCall) int {
	if !call.wants(1) {
		return call.usage()
	}
	saved, err := call.library.Open(call.positional[0])
	if err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	printJSON(call.stdout, saved)
	return exitOK
}

// exportCharacter writes the character to stdout, or to the file named second.
func exportCharacter(call charactersCall) int {
	if !call.wants(1) && !call.wants(2) {
		return call.usage()
	}
	encoded, err := call.library.Export(call.positional[0])
	if err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	if call.wants(1) {
		_, _ = call.stdout.Write(encoded)
		return exitOK
	}
	if err := os.WriteFile(call.positional[1], encoded, 0o644); err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	return exitOK
}

func duplicateCharacter(call charactersCall) int {
	if !call.wants(1) {
		return call.usage()
	}
	copied, err := call.library.Duplicate(call.positional[0], call.options[flagAs])
	if err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	printJSON(call.stdout, copied)
	return exitOK
}

func deleteCharacter(call charactersCall) int {
	if !call.wants(1) {
		return call.usage()
	}
	if err := call.library.Delete(call.positional[0]); err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	printJSON(call.stdout, map[string]string{"deleted": call.positional[0]})
	return exitOK
}

func importCharacter(call charactersCall) int {
	if !call.wants(1) {
		return call.usage()
	}
	return charactersImport(call.library, call.positional[0], call.options, call.directory, call.file, call.settingsFile, call.stdout, call.stderr)
}

// partyCharacters runs `characters party add` or `characters party export`.
func partyCharacters(call charactersCall) int {
	if len(call.positional) != 3 {
		return call.usage()
	}
	action, known := partyActions[call.positional[0]]
	if !known {
		return call.usage()
	}
	return action(call)
}

// partyAddAction adds a saved character to the session file, which records the add.
func partyAddAction(call charactersCall) int {
	session, err := os.ReadFile(call.positional[1])
	if err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	updated, err := call.library.PartyAdd(session, call.positional[2])
	if err != nil {
		return fail(call.stderr, exitInput, "%v; nothing changed", err)
	}
	if err := os.WriteFile(call.positional[1], updated, 0o644); err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	printJSON(call.stdout, map[string]string{"added": call.positional[2], "session": call.positional[1]})
	return exitOK
}

// partyExportAction writes the party to the directory named third, and the session records the export.
func partyExportAction(call charactersCall) int {
	session, err := os.ReadFile(call.positional[1])
	if err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	exported, updated, err := call.library.PartyExport(session)
	if err != nil {
		return fail(call.stderr, exitInput, "%v; nothing written", err)
	}
	written, err := writeAll(call.positional[2], exported)
	if err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	// The session records the export, so the next one counts on from it.
	if err := os.WriteFile(call.positional[1], updated, 0o644); err != nil {
		return fail(call.stderr, exitInput, "%v", err)
	}
	printJSON(call.stdout, map[string][]string{"written": written})
	return exitOK
}

// profileCommands are `riftweave characters select | current | unselect` (BE_S25_04).
var profileCommands = []string{"select", "current", "unselect"}

// profileCommand selects, reads, or clears the profile.
func profileCommand(args []string, dataFlag string, stdout, stderr io.Writer, getenv func(string) string) int {
	checker, directory, file, _, err := fileContext(dataFlag, getenv)
	if err != nil {
		return fail(stderr, exitRuleset, "%v", err)
	}
	library, err := libraryFor(checker, directory, file, getenv)
	if err != nil {
		return fail(stderr, exitInput, "%v", err)
	}
	var name, positional = args[0], args[1:]
	switch {
	case name == profileSelect && len(positional) == 1:
		profile, err := library.Select(positional[0])
		if err != nil {
			return fail(stderr, exitInput, "%v", err)
		}
		printJSON(stdout, profileReport{Profile: &profile})
	case name == profileCurrent && len(positional) == 0:
		profile, saved, err := library.Current()
		if err != nil {
			return fail(stderr, exitInput, "%v", err)
		}
		printJSON(stdout, profileReport{Profile: &profile, Character: &saved.Character})
	case name == profileUnselect && len(positional) == 0:
		if err := library.Unselect(); err != nil {
			return fail(stderr, exitInput, "%v", err)
		}
		printJSON(stdout, profileReport{})
	default:
		return fail(stderr, exitInput, "usage: riftweave %s", charactersUsage)
	}
	return exitOK
}

// profileReport is what the profile commands and tools return: the profile, null when none is
// selected, and the sync fields of its character.
type profileReport struct {
	Profile   *characters.Profile `json:"profile"`
	Character *files.Character    `json:"character,omitempty"`
}

// profileStore is the character list's profile for the MCP server (mcp.Profiles).
type profileStore struct{ library characters.Library }

func (store profileStore) Get() (json.RawMessage, error) {
	profile, saved, err := store.library.Current()
	if errors.Is(err, characters.ErrNoProfile) {
		return json.Marshal(profileReport{})
	} else if err != nil {
		return nil, err
	}
	return json.Marshal(profileReport{Profile: &profile, Character: &saved.Character})
}

func (store profileStore) Select(id string) (json.RawMessage, error) {
	profile, err := store.library.Select(id)
	if err != nil {
		return nil, err
	}
	return json.Marshal(profileReport{Profile: &profile})
}

func (store profileStore) Clear() (json.RawMessage, error) {
	if err := store.library.Unselect(); err != nil {
		return nil, err
	}
	return json.Marshal(profileReport{})
}

// Actor is the stored actor of the profile's character, which a session with no start starts from.
func (store profileStore) Actor() (json.RawMessage, error) {
	_, saved, err := store.library.Current()
	if err != nil {
		return nil, err
	}
	return saved.Data, nil
}

// withProfileStart fills a session start that names no actor with the profile's character
// (BE_S25_04); any other input is returned as it is.
func withProfileStart(input []byte, dataFlag string, getenv func(string) string) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return input, nil // the core reports bad input
	}
	var operation string
	_ = json.Unmarshal(fields["operation"], &operation)
	if _, given := fields["start"]; operation != sessionStart || given {
		return input, nil
	}
	checker, directory, file, _, err := fileContext(dataFlag, getenv)
	if err != nil {
		return nil, err
	}
	library, err := libraryFor(checker, directory, file, getenv)
	if err != nil {
		return nil, err
	}
	actor, err := profileStore{library}.Actor()
	if err != nil {
		return nil, err
	}
	fields["start"] = actor
	return json.Marshal(fields)
}

// sessionStart is the session operation that may start from the profile.
const sessionStart = "start"

// writeAll writes each file into the directory and returns the paths, sorted.
func writeAll(directory string, contents map[string][]byte) ([]string, error) {
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, err
	}
	var written []string = []string{}
	for name, content := range contents {
		var path string = filepath.Join(directory, name)
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return nil, err
		}
		written = append(written, path)
	}
	sort.Strings(written)
	return written, nil
}

// charactersImport is `riftweave characters import`: the file's check, then the sync rule. A
// refused or diverged import exits 1 with the report on stderr and changes nothing; a missing
// module stops it as `riftweave import` does.
func charactersImport(library characters.Library, path string, options map[string]string, directory string, file settings.File, settingsFile string, stdout, stderr io.Writer) int {
	content, err := os.ReadFile(path)
	if err != nil {
		return fail(stderr, exitInput, "%v", err)
	}
	var choices = characters.ImportOptions{Name: options["--name"], ChangedBy: options["--as"], Keep: options["--keep"], AcceptLoss: options["--accept-loss"] != ""}
	report, err := library.Import(content, choices)
	var missing *characters.MissingModulesError
	if errors.As(err, &missing) && options["--enable-modules"] != "" {
		if err := enableModules(missing.Missing, directory, file, settingsFile); err != nil {
			return fail(stderr, exitInput, "%s: %v; nothing changed", path, err)
		}
		library.Modules = moduleVersions(directory, file) // enableModules turned them on in file
		var enabled string = "enabled in the settings file: " + files.Alert(missing.Missing)
		if report, err = library.Import(content, choices); err == nil {
			report.Warnings = append(report.Warnings, enabled)
		}
	}
	switch {
	case errors.As(err, &missing):
		printJSON(stderr, map[string]any{"error": fmt.Sprintf("%s: %s; nothing changed", path, missing.Error()), "missing": missing.Missing})
		return exitInput
	case err != nil:
		return fail(stderr, exitInput, "%s: %v; nothing changed", path, err)
	case report.Outcome == characters.Refused || report.Outcome == characters.Diverged:
		printJSON(stderr, report)
		return exitRule
	}
	printJSON(stdout, report)
	return exitOK
}
