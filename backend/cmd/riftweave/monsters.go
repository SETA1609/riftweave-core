package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/monsters"
	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/adapter"
)

// The words after `monster`, and its flag (BE_S20_03, docs/backend/cli.md#monsters).
const (
	monsterNew     = "new"
	monsterEdit    = "edit"
	monsterShow    = "show"
	monsterList    = "list"
	monsterExport  = "export"
	monsterImport  = "import"
	monsterOptions = "options"
	flagFrom       = "--from"
	flagTemplate   = "--template"
	flagOverride   = "--override"
	listSeparator  = ","
	// defaultMonsterStart is where `monster new` starts without --from: a blank humanoid. [A]
	defaultMonsterStart = "core:creature_type/humanoid"
)

const monstersUsage = `monster new <key> [--from core:creature_type/<key> | core:monster/<key> | custom:monster/<key>] [--template slot=key,slot=key] [--override '{"field": value}'] | edit [file] | show <key>
monster options <from> | list | export <key> [file] | import <file>`

// monstersDirectory is the GM's monster list, beside the settings file.
func monstersDirectory(getenv func(string) string) (string, error) {
	path, err := settingsPath(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "monsters"), nil
}

// monsterLibraryFor is this device's monster list over an opened core.
func monsterLibraryFor(opened *core.Core, directory string, getenv func(string) string) (monsters.Library, error) {
	folder, err := monstersDirectory(getenv)
	if err != nil {
		return monsters.Library{}, fmt.Errorf("no settings directory: %v", err)
	}
	path, _ := settingsPath(getenv)
	file, err := savedSettings(path)
	if err != nil {
		return monsters.Library{}, fmt.Errorf("%s: %v", path, err)
	}
	return monsters.Library{Directory: folder, Core: opened, Checker: checkerFor(opened.Run, directory),
		RulesVersion: core.RulesVersion, Modules: moduleVersions(directory, file)}, nil
}

// monsterCommand is `riftweave monster ...`: a GM builds, edits, lists, exports, and imports their
// own monsters. Every save shows the stat block; a monster the rules refuse exits 1 with its problems.
func monsterCommand(args []string, dataFlag string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	if len(args) == 0 {
		return fail(stderr, exitInput, "usage: riftweave %s", monstersUsage)
	}
	directory, err := adapter.RulesetDirectory(dataFlag, getenv)
	if err != nil {
		return fail(stderr, exitRuleset, "%v", err)
	}
	opened, err := core.Open(directory)
	if err != nil {
		return fail(stderr, exitRuleset, "loading %s: %v", directory, err)
	}
	library, err := monsterLibraryFor(opened, directory, getenv)
	if err != nil {
		return fail(stderr, exitInput, "%v", err)
	}
	positional, options, err := flagValues(args[1:], []string{flagFrom, flagTemplate, flagOverride}, nil)
	if err != nil {
		return fail(stderr, exitInput, "%v", err)
	}
	var wants = func(least, most int) bool { return len(positional) >= least && len(positional) <= most }
	var report = func(value any, err error) int {
		var refused *monsters.ProblemsError
		switch {
		case errors.As(err, &refused):
			printJSON(stderr, map[string]any{"error": refused.Error(), "problems": refused.Problems})
			return exitRule
		case err != nil:
			return fail(stderr, exitInput, "%v", err)
		}
		printJSON(stdout, value)
		return exitOK
	}
	switch {
	case args[0] == monsterNew && wants(1, 1):
		var from string = defaultMonsterStart
		if given, ok := options[flagFrom]; ok {
			from = given
		}
		var start monsters.Start = monsters.Start{Key: positional[0], From: from}
		if given, ok := options[flagTemplate]; ok {
			start.Templates = strings.Split(given, listSeparator)
		}
		if given, ok := options[flagOverride]; ok {
			if err := json.Unmarshal([]byte(given), &start.Overrides); err != nil {
				return fail(stderr, exitInput, "%s is not a JSON object of fields: %v", flagOverride, err)
			}
		}
		return report(library.NewWith(start))
	case args[0] == monsterOptions && wants(1, 1):
		return report(library.Options(positional[0]))
	case args[0] == monsterEdit && wants(0, 1):
		var written []byte
		if len(positional) == 1 && positional[0] != stdinArgument {
			written, err = os.ReadFile(positional[0])
		} else {
			written, err = io.ReadAll(stdin)
		}
		if err != nil {
			return fail(stderr, exitInput, "%v", err)
		}
		return report(library.Save(written))
	case args[0] == monsterShow && wants(1, 1):
		return report(library.Show(positional[0]))
	case args[0] == monsterList && wants(0, 0):
		return report(library.List())
	case args[0] == monsterExport && wants(1, 2):
		exported, err := library.Export(positional[0])
		if err != nil {
			return fail(stderr, exitInput, "%v", err)
		}
		if len(positional) == 2 {
			if err := os.WriteFile(positional[1], exported, 0o600); err != nil {
				return fail(stderr, exitInput, "%v", err)
			}
			return exitOK
		}
		_, _ = stdout.Write(exported)
		return exitOK
	case args[0] == monsterImport && wants(1, 1):
		content, err := os.ReadFile(positional[0])
		if err != nil {
			return fail(stderr, exitInput, "%v", err)
		}
		return report(library.Import(content))
	}
	return fail(stderr, exitInput, "usage: riftweave %s", monstersUsage)
}
